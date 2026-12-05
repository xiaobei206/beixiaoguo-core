package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// doSignedCatalogRequestWithFallback owns the request/body lifecycle for
// bounded V5 catalog host fallback. Both attempts use this operation's context
// and request budget, and each host attempt is independently rebuilt and signed.
func (c *Client) doSignedCatalogRequestWithFallback(
	ctx context.Context,
	profile DeviceProfile,
	request *http.Request,
	method string,
	operation string,
	backupBuilder func() (*http.Request, error),
) (int, []byte, error) {
	triedBackup := false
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
			if !triedBackup && backupBuilder != nil && ctx.Err() == nil && v103FallbackTransportRetryable(err) {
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

		if response.StatusCode >= 500 && !triedBackup && backupBuilder != nil {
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
			if !triedBackup && backupBuilder != nil && ctx.Err() == nil && v103FallbackTransportRetryable(readErr) {
				request, err = backupBuilder()
				if err != nil {
					return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
				}
				triedBackup = true
				continue
			}
			return 0, nil, readErr
		}
		if !triedBackup && backupBuilder != nil &&
			response.StatusCode >= 200 && response.StatusCode < 300 &&
			v103FallbackResponseRetryable(body) {
			request, err = backupBuilder()
			if err != nil {
				return 0, nil, newCoreError(CodeProtocol, operation+".fallback.build", err)
			}
			triedBackup = true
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
