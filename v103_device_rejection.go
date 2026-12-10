package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// v103DeviceRejectionError mirrors the pinned OpenHongguo v1.0.7 response
// precedence: a non-zero top-level business code is handled before BaseResp.
// BaseResp.StatusCode 263175/263176 specifically rejects the anonymous device
// or installation and is eligible for one bounded profile replacement.
func v103DeviceRejectionError(statusCode int, body []byte) error {
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		return nil
	}
	// Most successful responses contain neither pinned rejection code; avoid a
	// complete JSON object decode before route-specific bounded preflight.
	if !bytes.Contains(body, []byte("263175")) && !bytes.Contains(body, []byte("263176")) {
		return nil
	}
	var envelope struct {
		Code     json.RawMessage `json:"code"`
		BaseResp json.RawMessage `json:"BaseResp"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil
	}
	serviceCode, err := v103WireString(envelope.Code)
	if err != nil || (serviceCode != "" && strings.TrimSpace(serviceCode) != "0") {
		return nil
	}
	var base struct {
		StatusCode json.RawMessage `json:"StatusCode"`
	}
	if err := json.Unmarshal(envelope.BaseResp, &base); err != nil {
		return nil
	}
	status, err := v103WireString(base.StatusCode)
	if err != nil {
		return nil
	}
	switch strings.TrimSpace(status) {
	case "263175", "263176":
		return newCoreError(CodeDeviceRejected, "response.device", errV103DeviceRejected)
	default:
		return nil
	}
}

var errV103DeviceRejected = errors.New("upstream rejected the anonymous device or installation")

func isV103DeviceRejectedError(err error) bool {
	return errors.Is(err, errV103DeviceRejected)
}
