package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CatalogEpisode is player-independent metadata for one episode.
// PlayabilityKnown is false when upstream omitted disable_play; unknown is
// never treated as a confirmed playable episode.
type CatalogEpisode struct {
	ID               string    `json:"id"`
	SeriesID         string    `json:"series_id"`
	Number           int       `json:"number"`
	Title            string    `json:"title,omitempty"`
	DurationSeconds  int64     `json:"duration_seconds,omitempty"`
	Playable         bool      `json:"playable"`
	PlayabilityKnown bool      `json:"playability_known"`
	Vertical         bool      `json:"vertical,omitempty"`
	IsNew            bool      `json:"is_new,omitempty"`
	CoverURL         string    `json:"cover_url,omitempty"`
	CoverExpiresAt   time.Time `json:"cover_expires_at,omitempty"`
	ContentType      int       `json:"content_type,omitempty"`
	CommentCount     int64     `json:"comment_count,omitempty"`
	DiggCount        int64     `json:"digg_count,omitempty"`
}

// CatalogNovel contains public metadata for the novel associated with a series.
// It intentionally excludes account data and playback credentials.
type CatalogNovel struct {
	BookID         string    `json:"book_id"`
	Title          string    `json:"title,omitempty"`
	ShortTitle     string    `json:"short_title,omitempty"`
	Status         int       `json:"status"`
	Tags           []string  `json:"tags,omitempty"`
	Reads          int64     `json:"reads,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	CoverExpiresAt time.Time `json:"cover_expires_at,omitempty"`
	ShowAtEpisode  int       `json:"show_at_episode,omitempty"`
}

// CatalogSecondaryInfo is one labeled metadata row from the series detail.
// Kind preserves the upstream data_type integer, including unknown future values.
type CatalogSecondaryInfo struct {
	Kind   int    `json:"kind"`
	Text   string `json:"text"`
	Schema string `json:"schema,omitempty"`
}

// CatalogSeriesDetail contains public metadata and ordered episodes. It
// intentionally excludes playback URLs, credentials and key material.
type CatalogSeriesDetail struct {
	CatalogItem
	Status             int                    `json:"status,omitempty"`
	PayType            int                    `json:"pay_type,omitempty"`
	ContentType        int                    `json:"content_type,omitempty"`
	CreatedAtUnix      int64                  `json:"created_at_unix,omitempty"`
	IsMultiSeason      bool                   `json:"is_multi_season,omitempty"`
	SeasonIndex        int                    `json:"season_index,omitempty"`
	RelatedAlbumID     string                 `json:"related_album_id,omitempty"`
	RelatedNovelBookID string                 `json:"related_novel_book_id,omitempty"`
	Novel              *CatalogNovel          `json:"novel,omitempty"`
	RightText          string                 `json:"right_text,omitempty"`
	Subtitles          []string               `json:"subtitles,omitempty"`
	SecondaryInfos     []CatalogSecondaryInfo `json:"secondary_infos,omitempty"`
	Platform           int                    `json:"platform,omitempty"`
	AgeGate            int                    `json:"age_gate,omitempty"`
	Heat               int64                  `json:"heat,omitempty"`
	PlayCount          int64                  `json:"play_count,omitempty"`
	FollowCount        int64                  `json:"follow_count,omitempty"`
	DiggCount          int64                  `json:"digg_count,omitempty"`
	Episodes           []CatalogEpisode       `json:"episodes"`
}

// SeriesProtocol builds and parses a single series-detail request.
// Build methods do not perform network I/O. Returned requests transfer to
// Client ownership even when a non-nil request is returned with an error.
type SeriesProtocol interface {
	BuildSeriesDetailRequest(profile DeviceProfile, seriesID string, now time.Time) (*http.Request, error)
	ParseSeriesDetailResponse(statusCode int, body []byte) (CatalogSeriesDetail, error)
}

// GetSeriesDetail loads public series metadata and episodes through an injected
// adapter. Device lifecycle, signing, bounded I/O and cleanup remain in Client.
func (c *Client) GetSeriesDetail(ctx context.Context, seriesID string) (CatalogSeriesDetail, error) {
	if c == nil || ctx == nil {
		return CatalogSeriesDetail{}, newCoreError(CodeInvalidArgument, "catalog.series", errors.New("client and context are required"))
	}
	if seriesID == "" || strings.TrimSpace(seriesID) != seriesID || len(seriesID) > 64 || hasControlChars(seriesID) {
		return CatalogSeriesDetail{}, newCoreError(CodeInvalidArgument, "catalog.series", errors.New("series ID is empty or invalid"))
	}
	if c.seriesProtocol == nil {
		return CatalogSeriesDetail{}, newCoreError(CodeProtocolUnavailable, "catalog.series", nil)
	}
	if c.signer == nil {
		return CatalogSeriesDetail{}, newCoreError(CodeSignerUnavailable, "catalog.series", nil)
	}

	var detail CatalogSeriesDetail
	err := c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, buildErr := c.seriesProtocol.BuildSeriesDetailRequest(profile, seriesID, c.clock())
		if buildErr != nil {
			closeRequestBody(request)
			return newCoreError(CodeProtocol, "catalog.series.build", buildErr)
		}
		backupBuilder := c.v103APIBackupBuilder(c.seriesProtocol, func(protocol V103CatalogProtocol, now time.Time) (*http.Request, error) {
			return protocol.BuildSeriesDetailRequest(profile, seriesID, now)
		})
		legacyBuilder, legacyErr := c.v103LegacyCatalogRequestBuilder(c.seriesProtocol, profile, request, v103SeriesPath)
		if legacyErr != nil {
			closeRequestBody(request)
			return newCoreError(CodeProtocol, "catalog.series.legacy_fallback.build", legacyErr)
		}
		statusCode, body, err := c.doSignedCatalogRequestWithFallback(
			budgeted, profile, request, http.MethodPost, "catalog.series", backupBuilder, legacyBuilder,
		)
		if err != nil {
			return err
		}
		if statusCode < 200 || statusCode >= 300 {
			return newCoreError(CodeHTTPStatus, "catalog.series", fmt.Errorf("series detail returned HTTP %d", statusCode))
		}
		detail, err = c.seriesProtocol.ParseSeriesDetailResponse(statusCode, body)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.series.parse", err)
		}
		if err := validateCatalogSeriesDetail(seriesID, &detail); err != nil {
			return newCoreError(CodeProtocol, "catalog.series.parse", err)
		}
		return nil
	})
	return detail, err
}

func validateCatalogNovel(novel *CatalogNovel) error {
	if novel == nil {
		return nil
	}
	if !validV103SeriesID(novel.BookID) || novel.BookID == "0" {
		return errors.New("book ID is invalid")
	}
	if len(novel.Title) > 512 || hasControlChars(novel.Title) ||
		len(novel.ShortTitle) > 512 || hasControlChars(novel.ShortTitle) {
		return errors.New("title exceeds its limit")
	}
	if novel.Status < -1 || novel.Status > 255 || novel.Reads < 0 ||
		novel.ShowAtEpisode < 0 || novel.ShowAtEpisode > 100000 {
		return errors.New("status, read count or display episode is outside its limit")
	}
	if err := validateCatalogNewReleaseURL(novel.CoverURL); err != nil {
		return fmt.Errorf("cover URL: %w", err)
	}
	if len(novel.Tags) > 64 {
		return errors.New("tag count exceeds its limit")
	}
	for index, tag := range novel.Tags {
		if strings.TrimSpace(tag) == "" || len(tag) > 128 || hasControlChars(tag) {
			return fmt.Errorf("tag %d is invalid", index+1)
		}
		novel.Tags[index] = strings.TrimSpace(tag)
	}
	if novel.Tags == nil {
		novel.Tags = []string{}
	}
	return nil
}

func validateCatalogSeriesDetail(requestedID string, detail *CatalogSeriesDetail) error {
	if detail == nil || detail.ID == "" || detail.ID != requestedID || strings.TrimSpace(detail.Title) == "" {
		return errors.New("series detail is missing a matching ID or title")
	}
	if detail.SeasonIndex < 0 || detail.SeasonIndex > 1000 {
		return errors.New("series season index is outside its limit")
	}
	for name, value := range map[string]string{
		"related album ID":      detail.RelatedAlbumID,
		"related novel book ID": detail.RelatedNovelBookID,
	} {
		if len(value) > 64 || strings.TrimSpace(value) != value || hasControlChars(value) {
			return fmt.Errorf("series %s is invalid", name)
		}
	}
	if err := validateCatalogNovel(detail.Novel); err != nil {
		return fmt.Errorf("series novel is invalid: %w", err)
	}
	if len(detail.RightText) > 512 || hasControlChars(detail.RightText) {
		return errors.New("series right text is invalid")
	}
	if len(detail.Subtitles) > 16 {
		return errors.New("series subtitle count exceeds its limit")
	}
	for index, subtitle := range detail.Subtitles {
		if strings.TrimSpace(subtitle) == "" || len(subtitle) > 512 || hasControlChars(subtitle) {
			return fmt.Errorf("series subtitle %d is invalid", index+1)
		}
		detail.Subtitles[index] = strings.TrimSpace(subtitle)
	}
	if len(detail.SecondaryInfos) > 64 {
		return errors.New("series secondary info count exceeds its limit")
	}
	for index, row := range detail.SecondaryInfos {
		if row.Kind < 0 || row.Kind > 10000 || strings.TrimSpace(row.Text) == "" ||
			len(row.Text) > 512 || hasControlChars(row.Text) ||
			len(row.Schema) > 2048 || hasControlChars(row.Schema) {
			return fmt.Errorf("series secondary info %d is invalid", index+1)
		}
		detail.SecondaryInfos[index].Text = strings.TrimSpace(row.Text)
		detail.SecondaryInfos[index].Schema = strings.TrimSpace(row.Schema)
	}
	if detail.Platform < 0 || detail.Platform > 255 || detail.AgeGate < 0 || detail.AgeGate > 255 ||
		detail.Heat < 0 || detail.PlayCount < 0 || detail.FollowCount < 0 || detail.DiggCount < 0 {
		return errors.New("series platform, age gate or metrics are outside their limits")
	}
	if detail.Episodes == nil {
		detail.Episodes = []CatalogEpisode{}
	}
	for index := range detail.Episodes {
		episode := &detail.Episodes[index]
		if episode.ID == "" || hasControlChars(episode.ID) {
			return fmt.Errorf("episode %d is missing a valid ID", index+1)
		}
		if episode.Number < 0 {
			return fmt.Errorf("episode %d has an invalid number", index+1)
		}
		if episode.Number == 0 {
			episode.Number = index + 1
		}
		if episode.SeriesID == "" {
			episode.SeriesID = requestedID
		}
		if episode.SeriesID != requestedID {
			return fmt.Errorf("episode %d belongs to a different series", index+1)
		}
		if episode.CommentCount < 0 || episode.DiggCount < 0 {
			return fmt.Errorf("episode %d has negative engagement counters", index+1)
		}
	}
	return nil
}
