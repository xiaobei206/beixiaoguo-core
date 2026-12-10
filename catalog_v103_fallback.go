package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultV103BackupAPIOrigin = "https://api3-normal-sinfonlinea.fqnovel.com"

// v103APIBackupBuilder creates a one-shot api3 request builder only when the
// configured protocol uses the built-in api5 production origin. Custom origins
// remain isolated and can never fall through to the production host.
func (c *Client) v103APIBackupBuilder(
	protocol any,
	build func(V103CatalogProtocol, time.Time) (*http.Request, error),
) func() (*http.Request, error) {
	if c == nil || build == nil {
		return nil
	}
	v103, ok := v103CatalogProtocolValue(protocol)
	if !ok {
		return nil
	}
	origin := strings.TrimRight(strings.TrimSpace(v103.APIOrigin), "/")
	if origin == "" {
		origin = defaultV103APIOrigin
	}
	if origin != defaultV103APIOrigin {
		return nil
	}
	v103.APIOrigin = defaultV103BackupAPIOrigin
	return func() (*http.Request, error) {
		return build(v103, c.clock())
	}
}

func v103CatalogProtocolValue(protocol any) (V103CatalogProtocol, bool) {
	switch value := protocol.(type) {
	case V103CatalogProtocol:
		return value, true
	case *V103CatalogProtocol:
		if value != nil {
			return *value, true
		}
	}
	return V103CatalogProtocol{}, false
}

// v103LegacyCatalogRequestBuilder enables the legacy POST escape hatch only
// for the two mapped series endpoints. The legacy request retains the configured
// API origin, reuses the exact validated JSON body, and receives a fresh ticket.
func (c *Client) v103LegacyCatalogRequestBuilder(
	protocol any,
	profile DeviceProfile,
	request *http.Request,
	path string,
) (func() (*http.Request, error), error) {
	v103, ok := v103CatalogProtocolValue(protocol)
	if !ok || (path != v103SeriesPath && path != v103SeriesBatchPath) {
		return nil, nil
	}
	body, err := snapshotRequestBody(request, c.maxRequestBodyBytes)
	if err != nil {
		return nil, err
	}
	return func() (*http.Request, error) {
		return buildV103LegacyCatalogRequest(v103, profile, path, body, c.clock())
	}, nil
}

func snapshotRequestBody(request *http.Request, maxBytes int64) ([]byte, error) {
	if request == nil || request.Body == nil || request.Body == http.NoBody {
		return nil, nil
	}
	if request.GetBody == nil {
		return nil, errors.New("series request body cannot be replayed for legacy fallback")
	}
	if maxBytes <= 0 {
		return nil, errors.New("request body snapshot limit is invalid")
	}
	reader, err := request.GetBody()
	if err != nil {
		return nil, err
	}
	body, readErr := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	closeErr := reader.Close()
	if readErr != nil {
		return nil, readErr
	}
	if int64(len(body)) > maxBytes {
		return nil, errors.New("series request body exceeds snapshot limit")
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return body, nil
}

func buildV103LegacyCatalogRequest(
	protocol V103CatalogProtocol,
	profile DeviceProfile,
	path string,
	body []byte,
	now time.Time,
) (*http.Request, error) {
	if path != v103SeriesPath && path != v103SeriesBatchPath {
		return nil, errors.New("legacy POST fallback path is not allowlisted")
	}
	pairs, err := v103DeviceQueryPairs(profile, protocol.DeviceType)
	if err != nil {
		return nil, err
	}
	requestURL, err := protocol.buildURL(path, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := protocol.applyHeaders(request, profile, now, body); err != nil {
		closeRequestBody(request)
		return nil, err
	}
	return request, nil
}

// v103SeriesLegacyFallbackEligible mirrors the pinned upstream's narrow
// compatibility fallback: only an empty 2xx response, HTTP 404/405, or the
// known transient service code 101116 qualifies. Auth, rate-limit, other 4xx,
// malformed non-empty responses and 5xx after host failover are terminal.
func v103SeriesLegacyFallbackEligible(statusCode int, body []byte) bool {
	if statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed {
		return true
	}
	if statusCode < 200 || statusCode >= 300 {
		return false
	}
	return v103FallbackResponseRetryable(body)
}

// doSignedCatalogRequestWithFallback owns request/body lifecycle for bounded V5
// host fallback and, optionally, the allowlisted series legacy compatibility
// fallback. All attempts share this operation context and request budget.
func (c *Client) doSignedCatalogRequestWithFallback(
	ctx context.Context,
	profile DeviceProfile,
	request *http.Request,
	method string,
	operation string,
	backupBuilder func() (*http.Request, error),
	legacyBuilder func() (*http.Request, error),
) (int, []byte, error) {
	triedBackup := false
	triedLegacy := false
	for {
		if ctx == nil {
			closeRequestBody(request)
			return 0, nil, newCoreError(CodeInvalidArgument, "client.catalog.request", errors.New("context is required"))
		}
		if err := ctx.Err(); err != nil {
			closeRequestBody(request)
			return 0, nil, contextError(err, operation)
		}
		if request == nil || request.URL == nil {
			closeRequestBody(request)
			return 0, nil, newCoreError(CodeInvalidArgument, "client.catalog.request", errors.New("request and URL are required"))
		}

		guardRequestBodyClose(request)
		if err := validateBuiltRequest(request, method); err != nil {
			closeRequestBody(request)
			return 0, nil, newCoreError(CodeProtocol, operation+".build", err)
		}
		signed, err := c.signRequest(ctx, request, profile)
		closeRequestBody(request)
		if err != nil {
			closeRequestBody(signed)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return 0, nil, contextError(ctxErr, operation)
			}
			return 0, nil, err
		}
		response, err := c.doWithPolicy(ctx, signed, requestPolicy{signed: true})
		closeRequestBody(signed)
		if err != nil {
			if !triedBackup && !triedLegacy && backupBuilder != nil && ctx.Err() == nil && v103FallbackTransportRetryable(err) {
				request, err = backupBuilder()
				if err != nil {
					return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
				}
				triedBackup = true
				continue
			}
			return 0, nil, err
		}
		if response == nil {
			return 0, nil, newCoreError(CodeTransport, "client.catalog.request", errors.New("transport returned a nil response"))
		}

		if response.StatusCode >= 500 && !triedBackup && !triedLegacy && backupBuilder != nil {
			_ = response.Body.Close()
			if ctxErr := ctx.Err(); ctxErr != nil {
				return 0, nil, contextError(ctxErr, operation)
			}
			request, err = backupBuilder()
			if err != nil {
				return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
			}
			triedBackup = true
			continue
		}

		body, readErr := readAndCloseResponse(response)
		if readErr != nil {
			if !triedBackup && !triedLegacy && backupBuilder != nil && ctx.Err() == nil && v103FallbackTransportRetryable(readErr) {
				request, err = backupBuilder()
				if err != nil {
					return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
				}
				triedBackup = true
				continue
			}
			return 0, nil, readErr
		}
		if !triedBackup && !triedLegacy && backupBuilder != nil &&
			response.StatusCode >= 200 && response.StatusCode < 300 &&
			v103FallbackResponseRetryable(body) {
			request, err = backupBuilder()
			if err != nil {
				return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
			}
			triedBackup = true
			continue
		}
		if !triedLegacy && legacyBuilder != nil &&
			v103SeriesLegacyFallbackEligible(response.StatusCode, body) {
			request, err = legacyBuilder()
			if err != nil {
				return 0, nil, newCoreError(CodeProtocol, operation+".legacy_fallback.build", err)
			}
			triedLegacy = true
			continue
		}
		return response.StatusCode, body, nil
	}
}

func v103FallbackTransportRetryable(err error) bool {
	switch ErrorCodeOf(err) {
	case CodeTransport, CodeTimeout:
		return true
	default:
		return false
	}
}

func v103FallbackResponseRetryable(body []byte) bool {
	if len(bytes.TrimSpace(body)) == 0 {
		return true
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return false
	}
	rawCode, ok := envelope["code"]
	if !ok || len(rawCode) == 0 {
		return false
	}
	code, err := v103WireString(rawCode)
	return err == nil && code == "101116"
}
