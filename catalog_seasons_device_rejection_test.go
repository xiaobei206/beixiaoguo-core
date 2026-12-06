package core

import (
	"context"
	"errors"
	"testing"
)

func TestSeriesSeasonFallbackTerminalPreservesDeviceRejection(t *testing.T) {
	rejected := newCoreError(CodeDeviceRejected, "response.device", errors.New("upstream rejected device"))
	got := seriesSeasonFallbackTerminalError(context.Background(), rejected)
	if got != rejected {
		t.Fatalf("terminal error = %v, want original CodeDeviceRejected", got)
	}
}
