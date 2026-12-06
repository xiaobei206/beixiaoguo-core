package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	// Each upstream multi_video_detail request is limited to ten series.
	maxCatalogSeriesBatchIDs = 10
	// A public operation may issue at most two sequential requests.
	maxCatalogSeriesBatchTotalIDs = 20
	// Bound duplicate-heavy caller input before normalization and deduplication.
	maxCatalogSeriesBatchInputIDs   = 40
	defaultSeriesBatchRequestBudget = 10
	maxSeriesBatchRequestBudget     = 64
)

// catalogSeriesBatchProtocol is an optional capability that does not expand
// the existing exported SeriesProtocol interface.
type catalogSeriesBatchProtocol interface {
	BuildSeriesBatchRequest(profile DeviceProfile, seriesIDs []string, now time.Time) (*http.Request, error)
	ParseSeriesBatchResponse(statusCode int, body []byte) (map[string]CatalogSeriesDetail, error)
}

// GetSeriesBatch loads up to twenty distinct series using sequential requests
// of at most ten IDs. It deduplicates input IDs, preserves first-seen order,
// and omits series not returned by the service.
func (c *Client) GetSeriesBatch(ctx context.Context, seriesIDs []string) ([]CatalogSeriesDetail, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", errors.New("client and context are required"))
	}
	if len(seriesIDs) > maxCatalogSeriesBatchInputIDs {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", errors.New("at most forty series IDs may be supplied"))
	}
	ids := make([]string, 0, len(seriesIDs))
	seen := make(map[string]struct{}, len(seriesIDs))
	for index, id := range seriesIDs {
		id = strings.TrimSpace(id)
		if !validV103SeriesID(id) {
			return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", fmt.Errorf("series ID %d is invalid", index+1))
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		if len(ids) > maxCatalogSeriesBatchTotalIDs {
			return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", errors.New("at most twenty distinct series IDs may be requested"))
		}
	}
	if len(ids) == 0 {
		return []CatalogSeriesDetail{}, nil
	}
	if c.seriesProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.series_batch", nil)
	}
	protocol, ok := c.seriesProtocol.(catalogSeriesBatchProtocol)
	if !ok {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.series_batch", errors.New("series batch protocol is not implemented"))
	}
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, "catalog.series_batch", nil)
	}

	found := make(map[string]CatalogSeriesDetail, len(ids))
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.series_batch", c.seriesBatchRequestBudget, func(operation context.Context) error {
		found = make(map[string]CatalogSeriesDetail, len(ids))
		profile, err := c.ensureActiveDevice(operation)
		if err != nil {
			return err
		}
		for start := 0; start < len(ids); start += maxCatalogSeriesBatchIDs {
			end := min(start+maxCatalogSeriesBatchIDs, len(ids))
			chunk := ids[start:end]
			request, buildErr := protocol.BuildSeriesBatchRequest(profile, chunk, c.clock())
			if buildErr != nil {
				closeRequestBody(request)
				return newCoreError(CodeProtocol, "catalog.series_batch.build", buildErr)
			}
			backupBuilder := c.v103APIBackupBuilder(c.seriesProtocol, func(v103 V103CatalogProtocol, now time.Time) (*http.Request, error) {
				return v103.BuildSeriesBatchRequest(profile, chunk, now)
			})
			legacyBuilder, legacyErr := c.v103LegacyCatalogRequestBuilder(c.seriesProtocol, profile, request, v103SeriesBatchPath)
			if legacyErr != nil {
				closeRequestBody(request)
				return newCoreError(CodeProtocol, "catalog.series_batch.legacy_fallback.build", legacyErr)
			}
			statusCode, body, err := c.doSignedCatalogRequestWithFallback(
				operation, profile, request, http.MethodPost, "catalog.series_batch", backupBuilder, legacyBuilder,
			)
			if err != nil {
				return err
			}
			if statusCode < 200 || statusCode >= 300 {
				return newCoreError(CodeHTTPStatus, "catalog.series_batch", fmt.Errorf("series batch returned HTTP %d", statusCode))
			}
			byID, err := protocol.ParseSeriesBatchResponse(statusCode, body)
			if err != nil {
				return newCoreError(CodeProtocol, "catalog.series_batch.parse", err)
			}
			if len(byID) > len(chunk) {
				return newCoreError(CodeProtocol, "catalog.series_batch.parse", errors.New("series batch response contains unexpected rows"))
			}
			requested := make(map[string]struct{}, len(chunk))
			for _, id := range chunk {
				requested[id] = struct{}{}
			}
			for id, detail := range byID {
				if _, ok := requested[id]; !ok {
					return newCoreError(CodeProtocol, "catalog.series_batch.parse", errors.New("series batch response contains an unrequested series"))
				}
				if err := validateCatalogSeriesDetail(id, &detail); err != nil {
					return newCoreError(CodeProtocol, "catalog.series_batch.parse", err)
				}
				found[id] = detail
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogSeriesDetail, 0, len(found))
	for _, id := range ids {
		if detail, ok := found[id]; ok {
			result = append(result, detail)
		}
	}
	return result, nil
}
