package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const maxCatalogSeriesBatchIDs = 10

// catalogSeriesBatchProtocol is an optional capability that does not expand
// the existing exported SeriesProtocol interface.
type catalogSeriesBatchProtocol interface {
	BuildSeriesBatchRequest(profile DeviceProfile, seriesIDs []string, now time.Time) (*http.Request, error)
	ParseSeriesBatchResponse(statusCode int, body []byte) (map[string]CatalogSeriesDetail, error)
}

// GetSeriesBatch reads up to ten series in one signed request. Missing IDs are
// omitted from the result, and returned rows preserve the caller's input order.
func (c *Client) GetSeriesBatch(ctx context.Context, seriesIDs []string) ([]CatalogSeriesDetail, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", errors.New("client and context are required"))
	}
	if len(seriesIDs) > maxCatalogSeriesBatchIDs {
		return nil, newCoreError(CodeInvalidArgument, "catalog.series_batch", errors.New("at most ten series IDs may be requested"))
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

	result := make([]CatalogSeriesDetail, 0, len(ids))
	err := c.withOperationBudget(ctx, func(operation context.Context) error {
		profile, err := c.ensureActiveDevice(operation)
		if err != nil {
			return err
		}
		request, buildErr := protocol.BuildSeriesBatchRequest(profile, ids, c.clock())
		if buildErr != nil {
			closeRequestBody(request)
			return newCoreError(CodeProtocol, "catalog.series_batch.build", buildErr)
		}
		backupBuilder := c.v103APIBackupBuilder(c.seriesProtocol, func(v103 V103CatalogProtocol, now time.Time) (*http.Request, error) {
			return v103.BuildSeriesBatchRequest(profile, ids, now)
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
		if len(byID) > len(ids) {
			return newCoreError(CodeProtocol, "catalog.series_batch.parse", errors.New("series batch response contains unexpected rows"))
		}
		requested := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			requested[id] = struct{}{}
		}
		for id, detail := range byID {
			if _, ok := requested[id]; !ok {
				return newCoreError(CodeProtocol, "catalog.series_batch.parse", errors.New("series batch response contains an unrequested series"))
			}
			if err := validateCatalogSeriesDetail(id, &detail); err != nil {
				return newCoreError(CodeProtocol, "catalog.series_batch.parse", err)
			}
			byID[id] = detail
		}
		for _, id := range ids {
			if detail, ok := byID[id]; ok {
				result = append(result, detail)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
