package core

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestV103SeriesSubtitleAndRightTextExactBounds(t *testing.T) {
	protocol := v103Protocol()
	base := map[string]any{
		"series_id_str": "7100000000000101",
		"series_title":  "Fixture",
	}
	parse := func(video map[string]any) error {
		encoded, err := json.Marshal(video)
		if err != nil {
			t.Fatal(err)
		}
		body := append([]byte(`{"code":0,"data":{"video_data":`), encoded...)
		body = append(body, []byte(`}}`)...)
		_, err = protocol.ParseSeriesDetailResponse(http.StatusOK, body)
		return err
	}

	t.Run("subtitle text at byte limit accepted", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["series_sub_title_list"] = []string{strings.Repeat("x", 512)}
		if err := parse(video); err != nil {
			t.Fatalf("512-byte subtitle rejected: %v", err)
		}
	})

	t.Run("subtitle text above byte limit rejected", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["series_sub_title_list"] = []string{strings.Repeat("x", 513)}
		if err := parse(video); err == nil {
			t.Fatal("513-byte subtitle accepted")
		}
	})

	t.Run("right text at byte limit accepted", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["episode_right_text"] = strings.Repeat("x", 512)
		if err := parse(video); err != nil {
			t.Fatalf("512-byte right text rejected: %v", err)
		}
	})

	t.Run("right text above byte limit rejected", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["episode_right_text"] = strings.Repeat("x", 513)
		if err := parse(video); err == nil {
			t.Fatal("513-byte right text accepted")
		}
	})
}


func TestV103SecondaryInfoKindAcceptsIntegerStringsAndRequiresAValue(t *testing.T) {
	protocol := v103Protocol()
	parse := func(row string) (CatalogSeriesDetail, error) {
		body := []byte(`{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture","secondary_infos":[` + row + `]}}}`)
		return protocol.ParseSeriesDetailResponse(http.StatusOK, body)
	}

	for _, tc := range []struct {
		name string
		row  string
		want int
	}{
		{name: "numeric zero remains a valid known kind", row: `{"data_type":0,"content":"legacy kind"}`, want: 0},
		{name: "numeric kind", row: `{"data_type":17,"content":"numeric kind"}`, want: 17},
		{name: "string encoded kind", row: `{"data_type":"9876","content":"string encoded kind"}`, want: 9876},
	} {
		t.Run(tc.name, func(t *testing.T) {
			detail, err := parse(tc.row)
			if err != nil {
				t.Fatalf("valid metadata kind rejected: %v", err)
			}
			if len(detail.SecondaryInfos) != 1 || detail.SecondaryInfos[0].Kind != tc.want {
				t.Fatalf("parsed metadata rows = %#v, want kind %d", detail.SecondaryInfos, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		row  string
	}{
		{name: "missing kind", row: `{"content":"uncategorized row"}`},
		{name: "null kind", row: `{"data_type":null,"content":"uncategorized row"}`},
		{name: "fractional kind", row: `{"data_type":1.5,"content":"fractional kind"}`},
		{name: "boolean kind", row: `{"data_type":true,"content":"boolean kind"}`},
		{name: "object kind", row: `{"data_type":{},"content":"object kind"}`},
		{name: "numeric content", row: `{"data_type":1,"content":123}`},
		{name: "object schema", row: `{"data_type":1,"content":"row","schema":{}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parse(tc.row); err == nil {
				t.Fatalf("malformed metadata row was accepted: %s", tc.row)
			}
		})
	}
}

func TestV103SecondaryMetadataLimitsCountUTF8Bytes(t *testing.T) {
	protocol := v103Protocol()
	marshalString := func(value string) string {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}
	parse := func(subtitles []string, rightText string, secondary string) error {
		video := map[string]any{
			"series_id_str": "7100000000000101",
			"series_title":  "Fixture",
		}
		if subtitles != nil {
			video["series_sub_title_list"] = subtitles
		}
		if rightText != "" {
			video["episode_right_text"] = rightText
		}
		if secondary != "" {
			var row any
			if err := json.Unmarshal([]byte(secondary), &row); err != nil {
				t.Fatal(err)
			}
			video["secondary_infos"] = []any{row}
		}
		encoded, err := json.Marshal(video)
		if err != nil {
			t.Fatal(err)
		}
		body := append([]byte(`{"code":0,"data":{"video_data":`), encoded...)
		body = append(body, []byte(`}}`)...)
		_, err = protocol.ParseSeriesDetailResponse(http.StatusOK, body)
		return err
	}

	text512 := strings.Repeat("中", 170) + "xx"
	text513 := strings.Repeat("中", 170) + "xxx"
	schema2048 := strings.Repeat("中", 682) + "xx"
	schema2049 := strings.Repeat("中", 682) + "xxx"

	for _, tc := range []struct {
		name      string
		subtitles []string
		rightText string
		secondary string
		wantError bool
	}{
		{name: "subtitle 512 UTF-8 bytes accepted", subtitles: []string{text512}},
		{name: "subtitle 513 UTF-8 bytes rejected", subtitles: []string{text513}, wantError: true},
		{name: "right text 512 UTF-8 bytes accepted", rightText: text512},
		{name: "right text 513 UTF-8 bytes rejected", rightText: text513, wantError: true},
		{name: "secondary text 512 UTF-8 bytes accepted", secondary: `{"data_type":1,"content":` + marshalString(text512) + `}`},
		{name: "secondary text 513 UTF-8 bytes rejected", secondary: `{"data_type":1,"content":` + marshalString(text513) + `}`, wantError: true},
		{name: "secondary schema 2048 UTF-8 bytes accepted", secondary: `{"data_type":1,"content":"row","schema":` + marshalString(schema2048) + `}`},
		{name: "secondary schema 2049 UTF-8 bytes rejected", secondary: `{"data_type":1,"content":"row","schema":` + marshalString(schema2049) + `}`, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := parse(tc.subtitles, tc.rightText, tc.secondary)
			if tc.wantError && err == nil {
				t.Fatal("over-limit UTF-8 metadata was accepted")
			}
			if !tc.wantError && err != nil {
				t.Fatalf("metadata at byte limit was rejected: %v", err)
			}
		})
	}
}
