package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// Series-season fallback can call detail, plan, album, search and batch
	// endpoints. All nested calls share this one finite exchange budget.
	defaultSeriesSeasonsRequestBudget = 24
	maxCatalogSeriesSeasonCandidates  = 10
)

var catalogSeasonSuffix = regexp.MustCompile(`(?s)\s*(第\s*[0-9一二三四五六七八九十百]+\s*[季部期]|[0-9]+)\s*$`)

// catalogSeriesSeasonsProtocol is an optional capability so existing
// CatalogExtrasProtocol implementations remain source-compatible.
type catalogSeriesSeasonsProtocol interface {
	BuildSeriesSeasonsRequest(profile DeviceProfile, seriesID, sessionID string, now time.Time) (*http.Request, error)
	ParseSeriesSeasonsResponse(statusCode int, body []byte) ([]CatalogAlbumSeason, error)
}

// GetSeriesSeasons follows the v1.0.7 discovery order: the explicit detail-page
// plan cell, related album, then a bounded title-search plus multi-detail fallback.
// The complete chain shares one request budget so nested public methods cannot
// each reset the operation limit.
func (c *Client) GetSeriesSeasons(ctx context.Context, seriesID string) ([]CatalogAlbumSeason, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_seasons", errors.New("client and context are required"))
	}
	if !validV103SeriesID(seriesID) {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_seasons", errors.New("series ID is invalid"))
	}

	// Keep the original explicit-plan capability working for existing Core
	// consumers that have not configured a SeriesProtocol yet.
	if c.seriesProtocol == nil {
		var result []CatalogAlbumSeason
		err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.series_seasons", defaultSeriesSeasonsRequestBudget, func(operation context.Context) error {
			result = nil
			var innerErr error
			result, innerErr = c.getSeriesSeasons(operation, seriesID)
			return innerErr
		})
		if err != nil {
			return result, err
		}
		if result == nil {
			result = []CatalogAlbumSeason{}
		}
		return result, nil
	}

	var result []CatalogAlbumSeason
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.series_seasons", defaultSeriesSeasonsRequestBudget, func(operation context.Context) error {
		result = nil
		detail, err := c.GetSeriesDetail(operation, seriesID)
		if err != nil {
			return err
		}
		current := catalogSeasonFromSeriesDetail(detail)

		// The dedicated plan cell is authoritative when it contains seasons.
		// A missing cell or an ordinary endpoint failure falls through to the
		// same compatibility paths used by the pinned SDK.
		planSeasons, planErr := c.getSeriesSeasons(operation, detail.ID)
		if planErr == nil && len(planSeasons) > 0 {
			for i := range planSeasons {
				if planSeasons[i].SeriesID == detail.ID {
					planSeasons[i].Status = detail.Status
				}
			}
			result = planSeasons
			if err := validateCatalogSeriesSeasons(&result); err != nil {
				return newCoreError(CodeProtocol, "catalog.series_seasons.validate", err)
			}
			return nil
		}
		if terminal := seriesSeasonFallbackTerminalError(operation, planErr); terminal != nil {
			result = []CatalogAlbumSeason{current}
			return terminal
		}

		// Album metadata often contains all seasons even when the plan feed
		// omits its show_type=547 cell. Preserve the album endpoint's ordering
		// only after Core's common validation/deduplication/sort pass.
		if detail.RelatedAlbumID != "" {
			album, albumErr := c.GetCatalogAlbum(operation, detail.RelatedAlbumID)
			if albumErr == nil && len(album.Seasons) > 0 {
				result = append([]CatalogAlbumSeason(nil), album.Seasons...)
				if err := validateCatalogSeriesSeasons(&result); err != nil {
					return newCoreError(CodeProtocol, "catalog.series_seasons.album", err)
				}
				return nil
			}
			if terminal := seriesSeasonFallbackTerminalError(operation, albumErr); terminal != nil {
				result = []CatalogAlbumSeason{current}
				return terminal
			}
		}

		result = []CatalogAlbumSeason{current}
		if !detail.IsMultiSeason && detail.RelatedAlbumID == "" {
			// Do not search same-title one-off works and accidentally present
			// unrelated titles as seasons of a single-season series.
			return nil
		}

		baseTitle := catalogSeasonBaseTitle(detail.Title)
		if baseTitle == "" {
			return nil
		}
		query := baseTitle
		if runes := []rune(baseTitle); len(runes) > 6 {
			query = string(runes[:6])
		}
		page, searchErr := c.SearchCatalog(operation, CatalogSearchOptions{
			Query: query, PageSize: 20,
		})
		if searchErr != nil {
			if terminal := seriesSeasonFallbackTerminalError(operation, searchErr); terminal != nil {
				return terminal
			}
			// The upstream Seasons API returns the current season alongside
			// a non-terminal search error, rather than discarding useful data.
			return searchErr
		}

		candidates := make([]string, 0, maxCatalogSeriesSeasonCandidates)
		seen := make(map[string]struct{}, maxCatalogSeriesSeasonCandidates)
		for _, item := range page.Items {
			if item.ID == detail.ID || !validV103SeriesID(item.ID) {
				continue
			}
			if !catalogSeasonTitleMatches(item.Title, baseTitle) {
				continue
			}
			if _, exists := seen[item.ID]; exists {
				continue
			}
			seen[item.ID] = struct{}{}
			candidates = append(candidates, item.ID)
			if len(candidates) == maxCatalogSeriesSeasonCandidates {
				break
			}
		}
		if len(candidates) > 0 {
			batch, batchErr := c.GetSeriesBatch(operation, candidates)
			if batchErr != nil {
				if terminal := seriesSeasonFallbackTerminalError(operation, batchErr); terminal != nil {
					return terminal
				}
				// Match the reference SDK: a non-cancellation batch failure
				// leaves the already-known current season available.
			} else {
				for _, candidate := range batch {
					if detail.RelatedAlbumID != "" && candidate.RelatedAlbumID != detail.RelatedAlbumID {
						continue
					}
					result = append(result, catalogSeasonFromSeriesDetail(candidate))
				}
			}
		}

		if err := validateCatalogSeriesSeasons(&result); err != nil {
			return newCoreError(CodeProtocol, "catalog.series_seasons.search_fallback", err)
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	if result == nil {
		result = []CatalogAlbumSeason{}
	}
	return result, nil
}

func seriesSeasonFallbackTerminalError(ctx context.Context, err error) error {
	if ctx != nil && ctx.Err() != nil {
		return contextError(ctx.Err(), "catalog.series_seasons")
	}
	if err == nil {
		return nil
	}
	switch ErrorCodeOf(err) {
	case CodeCanceled, CodeTimeout, CodeRequestBudgetExceeded, CodeConcurrencyLimit, CodeDeviceRejected:
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return contextError(err, "catalog.series_seasons")
	}
	return nil
}

func catalogSeasonFromSeriesDetail(detail CatalogSeriesDetail) CatalogAlbumSeason {
	return CatalogAlbumSeason{
		SeriesID: detail.ID, Title: detail.Title, Index: detail.SeasonIndex,
		CoverURL: detail.CoverURL, EpisodeCount: detail.EpisodeCount, Status: detail.Status,
	}
}

func catalogSeasonBaseTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return ""
	}
	if loc := catalogSeasonSuffix.FindStringIndex(title); loc != nil && loc[0] > 0 {
		title = strings.TrimSpace(title[:loc[0]])
	}
	return title
}

func catalogSeasonTitleMatches(candidateTitle, baseTitle string) bool {
	candidateBase := catalogSeasonBaseTitle(candidateTitle)
	return candidateBase != "" && baseTitle != "" &&
		(candidateBase == baseTitle || strings.HasPrefix(candidateBase, baseTitle) ||
			strings.HasPrefix(baseTitle, candidateBase))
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
