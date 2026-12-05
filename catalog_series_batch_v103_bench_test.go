package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// benchmarkV103SeriesBatchPayload builds one near-limit, valid response before
// any benchmark timer starts. All benchmark variants consume the same bytes.
func benchmarkV103SeriesBatchPayload(b *testing.B) []byte {
	b.Helper()

	var body strings.Builder
	body.Grow(maxCatalogSeriesBatchIDs * 112)
	body.WriteString(`{"code":0,"data":{`)
	for index := 0; index < maxCatalogSeriesBatchIDs; index++ {
		if index > 0 {
			body.WriteByte(',')
		}
		id := fmt.Sprintf("71000000000009%02d", index)
		encodedID, err := json.Marshal(id)
		if err != nil {
			b.Fatal(err)
		}
		body.Write(encodedID)
		body.WriteString(`:{"video_data":{"series_id":`)
		body.Write(encodedID)
		body.WriteString(`,"series_title":"Benchmark series","episode_cnt":0,"video_list":[]}}`)
	}
	body.WriteString("}}")
	return []byte(body.String())
}

func BenchmarkV103SeriesBatchParser(b *testing.B) {
	payload := benchmarkV103SeriesBatchPayload(b)
	protocol := V103CatalogProtocol{}

	b.Run("preflight-only", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(payload)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := preflightV103SeriesBatchData(payload); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("typed-map-rawmessage-decode-only", func(b *testing.B) {
		type envelope struct {
			Code json.RawMessage            `json:"code"`
			Data map[string]json.RawMessage `json:"data"`
		}
		b.ReportAllocs()
		b.SetBytes(int64(len(payload)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var decoded envelope
			if err := json.Unmarshal(payload, &decoded); err != nil {
				b.Fatal(err)
			}
			if len(decoded.Data) != maxCatalogSeriesBatchIDs {
				b.Fatalf("decoded %d rows, want %d", len(decoded.Data), maxCatalogSeriesBatchIDs)
			}
		}
	})

	b.Run("full-parser", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(payload)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			parsed, err := protocol.ParseSeriesBatchResponse(200, payload)
			if err != nil {
				b.Fatal(err)
			}
			if len(parsed) != maxCatalogSeriesBatchIDs {
				b.Fatalf("parsed %d rows, want %d", len(parsed), maxCatalogSeriesBatchIDs)
			}
		}
	})
}
