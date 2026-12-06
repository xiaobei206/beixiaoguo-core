package core

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestReadAndCloseResponseRecognizesPinnedDeviceRejectionCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		code string
		want ErrorCode
	}{
		{name: "device numeric", code: "263175", want: CodeDeviceRejected},
		{name: "installation numeric", code: "263176", want: CodeDeviceRejected},
		{name: "device string", code: `"263175"`, want: CodeDeviceRejected},
		{name: "installation string", code: `"263176"`, want: CodeDeviceRejected},
		{name: "other base status", code: "263174", want: CodeUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"code":0,"BaseResp":{"StatusCode":` + tc.code + `}}`
			_, err := readAndCloseResponse(&http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
			})
			if got := ErrorCodeOf(err); got != tc.want {
				t.Fatalf("error code=%q, want %q (err=%v)", got, tc.want, err)
			}
		})
	}
}

func TestReadAndCloseResponsePreservesBusinessCodeAndHTTPPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "top level nonzero code", status: http.StatusOK, body: `{"code":100103,"BaseResp":{"StatusCode":263175}}`},
		{name: "non-success HTTP status", status: http.StatusBadRequest, body: `{"code":0,"BaseResp":{"StatusCode":263175}}`},
		{name: "malformed JSON", status: http.StatusOK, body: `{"BaseResp":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := readAndCloseResponse(&http.Response{
				StatusCode: tc.status,
				Body:       io.NopCloser(strings.NewReader(tc.body)),
			})
			if err != nil {
				t.Fatalf("unexpected device-rejection classification: %v", err)
			}
			if string(body) != tc.body {
				t.Fatalf("body changed: got %q, want %q", body, tc.body)
			}
		})
	}
}
