package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// catalogSeriesSeasonsProtocol is an optional capability so existing
// CatalogExtrasProtocol implementations remain source-compatible.
type catalogSeriesSeasonsProtocol interface {
	BuildSeriesSeasonsRequest(profile DeviceProfile, seriesID, sessionID string, now time.Time) (*http.Request, error)
	ParseSeriesSeasonsResponse(statusCode int, body []byte) ([]CatalogAlbumSeason, error)
}

// GetSeriesSeasons reads the explicit 系列剧 plan cell for one series.
// It returns an empty slice when the service does not include that cell. The
// legacy SDK's album/search-based fallback discovery is intentionally separate.
func (c *Client) GetSeriesSeasons(ctx context.Context, seriesID string) ([]CatalogAlbumSeason, error) {
	var result []CatalogAlbumSeason
	err := c.withClientOperation(ctx, "catalog.series_seasons", func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.getSeriesSeasons(operationCtx, seriesID)
		return innerErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) getSeriesSeasons(ctx context.Context, seriesID string) ([]CatalogAlbumSeason, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_seasons", errors.New("client and context are required"))
	}
	if !validV103SeriesID(seriesID) {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_seasons", errors.New("series ID is invalid"))
	}
	if c.catalogExtrasProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.series_seasons", nil)
	}
	protocol, ok := c.catalogExtrasProtocol.(catalogSeriesSeasonsProtocol)
	if !ok {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.series_seasons", errors.New("series seasons protocol is not implemented"))
	}
	sessionID, err := newCatalogSessionUUID()
	if err != nil {
		return nil, newCoreError(CodeProtocol, "catalog.series_seasons.session", err)
	}

	body, err := c.fetchCatalogExtrasGET(ctx, "catalog.series_seasons", func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return protocol.BuildSeriesSeasonsRequest(profile, seriesID, sessionID, now)
	})
	if err != nil {
		return nil, err
	}
	seasons, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, body)
	if err != nil {
		return nil, newCoreError(CodeProtocol, "catalog.series_seasons.parse", err)
	}
	if err := validateCatalogSeriesSeasons(&seasons); err != nil {
		return nil, newCoreError(CodeProtocol, "catalog.series_seasons.validate", err)
	}
	return seasons, nil
}

func validateCatalogSeriesSeasons(seasons *[]CatalogAlbumSeason) error {
	if seasons == nil {
		return errors.New("series seasons result is nil")
	}
	if len(*seasons) > maxCatalogSeriesSeasons {
		return errors.New("series seasons response exceeds its item limit")
	}
	unique := make([]CatalogAlbumSeason, 0, len(*seasons))
	seen := make(map[string]struct{}, len(*seasons))
	for index, season := range *seasons {
		season.SeriesID = strings.TrimSpace(season.SeriesID)
		season.Title = strings.TrimSpace(season.Title)
		season.CoverURL = strings.TrimSpace(season.CoverURL)
		if !validV103SeriesID(season.SeriesID) || len(season.Title) > 512 || hasControlChars(season.Title) {
			return fmt.Errorf("season %d has invalid identity or title", index+1)
		}
		if err := validateCatalogNewReleaseURL(season.CoverURL); err != nil {
			return fmt.Errorf("season %d cover URL: %w", index+1, err)
		}
		if season.Index < 0 || season.Index > 1000 || season.EpisodeCount < 0 || season.EpisodeCount > 100000 ||
			season.Status < 0 || season.Status > 255 {
			return fmt.Errorf("season %d has invalid numeric metadata", index+1)
		}
		if _, exists := seen[season.SeriesID]; exists {
			continue
		}
		seen[season.SeriesID] = struct{}{}
		unique = append(unique, season)
	}
	if unique == nil {
		unique = []CatalogAlbumSeason{}
	}
	sort.SliceStable(unique, func(i, j int) bool {
		if unique[i].Index != unique[j].Index {
			return unique[i].Index < unique[j].Index
		}
		return unique[i].SeriesID < unique[j].SeriesID
	})
	*seasons = unique
	return nil
}
