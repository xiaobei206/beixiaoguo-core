package core

import (
	"context"
	"errors"
	"fmt"
	"net"
)

// ErrorCode is a stable, machine-readable category for Core errors.
type ErrorCode string

const (
	CodeUnknown                 ErrorCode = "unknown"
	CodeInvalidArgument         ErrorCode = "invalid_argument"
	CodeTransport               ErrorCode = "transport"
	CodeRedirectRejected        ErrorCode = "redirect_rejected"
	CodeTimeout                 ErrorCode = "timeout"
	CodeCanceled                ErrorCode = "canceled"
	CodeProfileStoreUnavailable ErrorCode = "profile_store_unavailable"
	CodeProfileNotFound         ErrorCode = "profile_not_found"
	CodeProfileStore            ErrorCode = "profile_store"
	CodeProfileInvalid          ErrorCode = "profile_invalid"
	CodeProfileTooLarge         ErrorCode = "profile_too_large"
	CodeResponseTooLarge        ErrorCode = "response_too_large"
	CodeRequestBudgetExceeded   ErrorCode = "request_budget_exceeded"
	CodeConcurrencyLimit        ErrorCode = "concurrency_limit"
	CodeSignerUnavailable       ErrorCode = "signer_unavailable"
	CodeSignatureInvalid        ErrorCode = "signature_invalid"
	CodeProtocolUnavailable     ErrorCode = "protocol_unavailable"
	CodeProtocol                ErrorCode = "protocol"
	CodeDeviceRegistration      ErrorCode = "device_registration"
	CodeDeviceActivation        ErrorCode = "device_activation"
	CodeDeviceRejected          ErrorCode = "device_rejected"
	CodeHTTPStatus              ErrorCode = "http_status"
	CodeContentUnavailable      ErrorCode = "content_unavailable"
)

// CoreError carries a stable code and operation name without formatting the
// underlying error into Error(). Causes remain available through Unwrap().
type CoreError struct {
	code  ErrorCode
	op    string
	cause error
}

// Error returns a safe, stable message. It deliberately omits transport and
// storage causes, which may contain URLs, query parameters, or other secrets.
func (e *CoreError) Error() string {
	if e == nil {
		return "beixiaoguo: unknown"
	}
	if e.op == "" {
		return fmt.Sprintf("beixiaoguo: %s", e.code)
	}
	return fmt.Sprintf("beixiaoguo: %s: %s", e.op, e.code)
}

// Unwrap exposes the original cause for errors.Is/errors.As without leaking it
// through the default error string.
func (e *CoreError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Code returns the machine-readable error category.
func (e *CoreError) Code() ErrorCode {
	if e == nil {
		return CodeUnknown
	}
	return e.code
}

// Op returns the operation that failed.
func (e *CoreError) Op() string {
	if e == nil {
		return ""
	}
	return e.op
}

// ErrorCodeOf extracts a Core error code. Non-Core errors map to CodeUnknown.
func ErrorCodeOf(err error) ErrorCode {
	var coreErr *CoreError
	if errors.As(err, &coreErr) {
		return coreErr.Code()
	}
	return CodeUnknown
}

func newCoreError(code ErrorCode, op string, cause error) error {
	return &CoreError{code: code, op: op, cause: cause}
}

func contextError(ctxErr error, op string) error {
	switch {
	case errors.Is(ctxErr, context.DeadlineExceeded):
		return newCoreError(CodeTimeout, op, ctxErr)
	case errors.Is(ctxErr, context.Canceled):
		return newCoreError(CodeCanceled, op, ctxErr)
	default:
		return nil
	}
}

// classifyTransportError maps low-level network failures to stable Core codes.
func classifyTransportError(err error, op string) error {
	switch {
	case errors.Is(err, errCrossOriginRedirect), errors.Is(err, errSignedRedirect),
		errors.Is(err, errUnsafeMethodRedirect), errors.Is(err, errNoRedirect), errors.Is(err, errTooManyRedirects):
		return newCoreError(CodeRedirectRejected, op, err)
	case errors.Is(err, errRequestBudgetExceeded):
		return newCoreError(CodeRequestBudgetExceeded, op, err)
	case errors.Is(err, context.DeadlineExceeded):
		return newCoreError(CodeTimeout, op, err)
	case errors.Is(err, context.Canceled):
		return newCoreError(CodeCanceled, op, err)
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) && networkErr.Timeout() {
		return newCoreError(CodeTimeout, op, err)
	}
	return newCoreError(CodeTransport, op, err)
}
