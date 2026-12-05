package core

import (
	"fmt"
	"strings"
	"testing"
)

const (
	seriesBatchBenchmarkIDs       = 10
	seriesBatchBenchmarkPadding  = 768 << 10
)

// BenchmarkV103SeriesBatchNearResponseLimit measures parser allocations for
// ten valid detail rows in a response near the default 8 MiB transport cap.
// The large unknown field models bounded wire metadata without inflating the
// public CatalogSeriesDetail result.
func BenchmarkV103SeriesBatchNearResponseLimit(b *testing.B) {
	var body strings.Builder
	body.Grow(seriesBatchBenchmarkIDs * (seriesBatchBenchmarkPadding + 160))
	body.WriteString(`{"code":0,"data":{`)
	padding := strings.Repeat("x", seriesBatchBenchmarkPadding)
	for i := 0; i < seriesBatchBenchmarkIDs; i++ {
		if i > 0 {
			body.WriteByte(',')
		}
		id := fmt.Sprintf("710000000000%04d", i+1)
		fmt.Fprintf(&body, `"%s":{"video_data":{"series_id":"%s","series_title":"Benchmark series %d","video_list":[]},"benchmark_padding":"%s"}`, id, id, i+1, padding)
	}
	body.WriteString("}}")
	response := []byte(body.String())
	if len(response) >= int(defaultMaxResponseBodyBytes) {
		b.Fatalf("benchmark fixture is not below response cap: %d >= %d", len(response), defaultMaxResponseBodyBytes)
	}
	b.SetBytes(int64(len(response)))
	b.ReportAllocs()
	b.ResetTimer()
	protocol := V103CatalogProtocol{}
	for i := 0; i < b.N; i++ {
		parsed, err := protocol.ParseSeriesBatchResponse(200, response)
		if err != nil {
			b.Fatal(err)
		}
		if len(parsed) != seriesBatchBenchmarkIDs {
			b.Fatalf("parsed %d rows, want %d", len(parsed), seriesBatchBenchmarkIDs)
		}
	}
}
