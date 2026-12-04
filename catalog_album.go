package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CatalogAlbumSeason is one publicly listed season in a multi-season album.
type CatalogAlbumSeason struct {
	SeriesID     string    `json:"series_id"`
	Title        string    `json:"title,omitempty"`
	Index        int       `json:"index,omitempty"`
	CoverURL     string    `json:"cover_url,omitempty"`
	EpisodeCount int       `json:"episode_count,omitempty"`
	Status       int       `json:"status,omitempty"`
}

// CatalogAlbum contains public album metadata and its ordered season rows.
type CatalogAlbum struct {
	ID             string               `json:"id"`
	Title          string               `json:"title,omitempty"`
	Description    string               `json:"description,omitempty"`
	CoverURL       string               `json:"cover_url,omitempty"`
	CoverExpiresAt time.Time            `json:"cover_expires_at,omitempty"`
	SeasonCount    int                  `json:"season_count,omitempty"`
	Seasons        []CatalogAlbumSeason `json:"seasons"`
}

// catalogAlbumProtocol is optional to preserve compatibility with existing
// application-owned CatalogExtrasProtocol implementations.
type catalogAlbumProtocol interface {
	BuildCatalogAlbumRequest(profile DeviceProfile, albumID string, now time.Time) (*http.Request, error)
	ParseCatalogAlbumResponse(statusCode int, body []byte, requestedID string) (CatalogAlbum, error)
}

// GetCatalogAlbum loads public album details through Core's bounded lifecycle.
func (c *Client) GetCatalogAlbum(ctx context.Context, albumID string) (CatalogAlbum, error) {
	if c == nil || ctx == nil {
		return CatalogAlbum{}, newCoreError(CodeInvalidArgument, "catalog.album", errors.New("client and context are required"))
	}
	if !validV103SeriesID(albumID) {
		return CatalogAlbum{}, newCoreError(CodeInvalidArgument, "catalog.album", errors.New("album ID is invalid"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogAlbum{}, newCoreError(CodeProtocolUnavailable, "catalog.album", nil)
	}
	protocol, ok := c.catalogExtrasProtocol.(catalogAlbumProtocol)
	if !ok {
		return CatalogAlbum{}, newCoreError(CodeProtocolUnavailable, "catalog.album", errors.New("album protocol is not implemented"))
	}
	var album CatalogAlbum
	err := c.withOperationBudget(ctx, func(operation context.Context) error {
		profile, err := c.ensureActiveDevice(operation)
		if err != nil {
			return err
		}
		request, buildErr := protocol.BuildCatalogAlbumRequest(profile, albumID, c.clock())
		guardRequestBodyClose(request)
		defer closeRequestBody(request)
		if buildErr != nil {
			return newCoreError(CodeProtocol, "catalog.album.build", buildErr)
		}
		if err := validateBuiltRequest(request, http.MethodPost); err != nil {
			return newCoreError(CodeProtocol, "catalog.album.build", err)
		}
		signed, err := c.signRequest(operation, request, profile)
		if err != nil {
			return err
		}
		response, err := c.doWithPolicy(operation, signed, requestPolicy{signed: true})
		if err != nil {
			return err
		}
		body, err := readAndCloseResponse(response)
		if err != nil {
			return err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newCoreError(CodeHTTPStatus, "catalog.album", fmt.Errorf("album detail returned HTTP %d", response.StatusCode))
		}
		album, err = protocol.ParseCatalogAlbumResponse(response.StatusCode, body, albumID)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.album.parse", err)
		}
		if err := validateCatalogAlbum(albumID, &album); err != nil {
			return newCoreError(CodeProtocol, "catalog.album.validate", err)
		}
		return nil
	})
	return album, err
}

func validateCatalogAlbum(requestedID string, album *CatalogAlbum) error {
	if album == nil || album.ID != requestedID || !validV103SeriesID(album.ID) {
		return errors.New("album response ID is missing or mismatched")
	}
	album.Title = strings.TrimSpace(album.Title)
	album.Description = strings.Join(strings.Fields(album.Description), " ")
	album.CoverURL = strings.TrimSpace(album.CoverURL)
	if len(album.Title) > 512 || len(album.Description) > 4096 || hasControlChars(album.Title) || hasControlChars(album.Description) {
		return errors.New("album metadata exceeds its limits")
	}
	if err := validateCatalogNewReleaseURL(album.CoverURL); err != nil {
		return fmt.Errorf("album cover URL: %w", err)
	}
	if album.SeasonCount < 0 || album.SeasonCount > 1000 || len(album.Seasons) > 100 {
		return errors.New("album season count exceeds its limits")
	}
	seasons := make([]CatalogAlbumSeason, 0, len(album.Seasons))
	seen := make(map[string]struct{}, len(album.Seasons))
	for index, season := range album.Seasons {
		season.SeriesID = strings.TrimSpace(season.SeriesID)
		season.Title = strings.TrimSpace(season.Title)
		season.CoverURL = strings.TrimSpace(season.CoverURL)
		if !validV103SeriesID(season.SeriesID) || len(season.Title) > 512 || hasControlChars(season.Title) {
			return fmt.Errorf("album season %d has invalid identity or title", index+1)
		}
		if err := validateCatalogNewReleaseURL(season.CoverURL); err != nil {
			return fmt.Errorf("album season %d cover URL: %w", index+1, err)
		}
		if season.Index < 0 || season.Index > 1000 || season.EpisodeCount < 0 || season.EpisodeCount > 100000 ||
			season.Status < 0 || season.Status > 255 {
			return fmt.Errorf("album season %d has invalid numeric metadata", index+1)
		}
		if _, exists := seen[season.SeriesID]; exists {
			continue
		}
		seen[season.SeriesID] = struct{}{}
		seasons = append(seasons, season)
	}
	if seasons == nil {
		seasons = []CatalogAlbumSeason{}
	}
	album.Seasons = seasons
	if album.SeasonCount == 0 {
		album.SeasonCount = len(seasons)
	}
	return nil
}

func decodeV103AlbumObject(raw json.RawMessage) ([]byte, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("album_data is missing")
	}
	if raw[0] == '"' {
		var encoded string
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, err
		}
		raw = []byte(strings.TrimSpace(encoded))
	}
	if len(raw) == 0 || raw[0] != '{' {
		return nil, errors.New("album_data must be an object")
	}
	return append([]byte(nil), raw...), nil
}
