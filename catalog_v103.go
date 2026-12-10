package core

import (
	"bytes"
	"crypto/md5"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultV103APIOrigin          = "https://api5-normal-sinfonlinea.fqnovel.com"
	defaultV103DistributionOrigin = defaultV103APIOrigin
	v103Package                   = "com.phoenix.read"
	v103AppName                   = "novelread"
	v103AID                       = "8662"
	v103VersionName               = "7.3.9.32"
	v103VersionCode               = "73932"
	v103SearchPath                = "/reading/bookapi/search/tab/v"
	v103SeriesPath                = "/novel/player/video_detail/v1/"
	maxCatalogSeriesEpisodes      = 2000
	maxCatalogSearchRows          = 50
)

// V103CatalogProtocol builds search and single-series request shapes and parses
// their response schema as observed in openhongguo v1.0.3. It does not implement
// device registration, signature families or guest-cookie state.
type V103CatalogProtocol struct {
	APIOrigin string
	// DistributionOrigin separately configures /reading/distribution/ routes.
	// Its v1.0.3 default currently matches the API host, independently of APIOrigin.
	DistributionOrigin string
	RandomInt31        func() (int32, error)
	DeviceType         string // phone (default) or pad
}

var _ CatalogProtocol = V103CatalogProtocol{}
var _ SeriesProtocol = V103CatalogProtocol{}
var _ catalogSeriesBatchProtocol = V103CatalogProtocol{}

// BuildSearchRequest preserves the query order recorded in the v1.0.3 source.
// The injected Core Signer must perform the corresponding signing family.
func (p V103CatalogProtocol) BuildSearchRequest(profile DeviceProfile, options CatalogSearchOptions, now time.Time) (*http.Request, error) {
	query := strings.TrimSpace(options.Query)
	if query == "" || len(query) > 256 || hasControlChars(query) {
		return nil, errors.New("search query is empty or invalid")
	}
	count := options.PageSize
	if count == 0 {
		count = 20
	}
	if count < 1 || count > 50 {
		return nil, errors.New("page size must be between 1 and 50")
	}
	offset := 0
	if options.Cursor != "" {
		parsed, err := strconv.Atoi(options.Cursor)
		if err != nil || parsed < 0 {
			return nil, errors.New("v1.0.3 search cursor must be a non-negative offset")
		}
		offset = parsed
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"query", query},
		[2]string{"tab_type", "11"},
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"use_correct", "true"},
		[2]string{"bookshelf_search_plan", "4"},
		[2]string{"search_source", "1"},
		[2]string{"tab_name", "feed"},
		[2]string{"bookstore_tab", "16"},
		[2]string{"user_is_login", "0"},
	)
	selectedItems, err := normalizeCatalogSearchFilters(options.Filters)
	if err != nil {
		return nil, err
	}
	if selectedItems != "" {
		pairs = append(pairs, [2]string{"selected_items", selectedItems})
	}
	requestURL, err := p.buildURL(v103SearchPath, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, err
	}
	if err := p.applyHeaders(request, profile, now, nil); err != nil {
		return nil, err
	}
	return request, nil
}

// ParseSearchResponse reads the short-play search tab (tab_type=11).
// Numeric/string IDs and object/array video_data are accepted. Passing these
// tests proves only local parser behaviour, not live API compatibility.
func (p V103CatalogProtocol) ParseSearchResponse(statusCode int, body []byte) (CatalogPage, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogPage{}, fmt.Errorf("unexpected search HTTP status %d", statusCode)
	}
	if err := preflightV103SearchCollections(body); err != nil {
		return CatalogPage{}, err
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Tabs json.RawMessage `json:"search_tabs"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogPage{}, fmt.Errorf("decode search response: %w", err)
	}
	if err := v103RequireJSONArrayLimit(envelope.Tabs, maxCatalogAuxiliaryItems, "search tabs"); err != nil {
		return CatalogPage{}, err
	}
	var tabs []struct {
		TabType    int             `json:"tab_type"`
		HasMore    bool            `json:"has_more"`
		NextOffset int             `json:"next_offset"`
		Data       json.RawMessage `json:"data"`
	}
	if len(bytes.TrimSpace(envelope.Tabs)) > 0 {
		if err := json.Unmarshal(envelope.Tabs, &tabs); err != nil {
			return CatalogPage{}, fmt.Errorf("decode search tabs: %w", err)
		}
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return CatalogPage{}, fmt.Errorf("decode search response code: %w", err)
	}
	if code != "" && code != "0" {
		return CatalogPage{}, fmt.Errorf("search returned service code %s", code)
	}

	page := CatalogPage{Items: []CatalogItem{}}
	for _, tab := range tabs {
		if tab.TabType != 11 {
			continue
		}
		page.HasMore = tab.HasMore
		if tab.NextOffset > 0 {
			page.Cursor = strconv.Itoa(tab.NextOffset)
		}
		if err := v103RequireJSONArrayLimit(tab.Data, maxCatalogSearchRows, "search rows"); err != nil {
			return CatalogPage{}, err
		}
		var rows []struct {
			VideoData json.RawMessage `json:"video_data"`
		}
		if len(bytes.TrimSpace(tab.Data)) > 0 {
			if err := json.Unmarshal(tab.Data, &rows); err != nil {
				return CatalogPage{}, fmt.Errorf("decode search rows: %w", err)
			}
		}
		for _, row := range rows {
			if err := v103RequireObjectListLimit(row.VideoData, maxCatalogSearchRows, "search video_data"); err != nil {
				return CatalogPage{}, err
			}
			videos, err := v103ObjectList(row.VideoData)
			if err != nil {
				return CatalogPage{}, fmt.Errorf("decode search video_data: %w", err)
			}
			for _, rawVideo := range videos {
				var video struct {
					SeriesID    json.RawMessage `json:"series_id"`
					SeriesIDStr json.RawMessage `json:"series_id_str"`
					Title       string          `json:"title"`
					Detail      struct {
						SeriesTitle  string          `json:"series_title"`
						SeriesIntro  string          `json:"series_intro"`
						SeriesCover  string          `json:"series_cover"`
						EpisodeCount int             `json:"episode_cnt"`
						VideoList    json.RawMessage `json:"video_list"`
						Cards        json.RawMessage `json:"video_detail_list"`
					} `json:"video_detail"`
				}
				if err := json.Unmarshal(rawVideo, &video); err != nil {
					return CatalogPage{}, fmt.Errorf("decode search video: %w", err)
				}
				id, err := v103FirstWireString(video.SeriesIDStr, video.SeriesID)
				if err != nil {
					return CatalogPage{}, fmt.Errorf("decode search series ID: %w", err)
				}
				title := strings.TrimSpace(video.Detail.SeriesTitle)
				if title == "" {
					title = strings.TrimSpace(video.Title)
				}
				if id != "" && title != "" {
					count := video.Detail.EpisodeCount
					if count == 0 {
						if itemErr := v103RequireJSONArrayLimit(video.Detail.VideoList, maxCatalogSeriesEpisodes, "search series video_list"); itemErr != nil {
							return CatalogPage{}, itemErr
						}
						items, itemErr := v103ObjectList(video.Detail.VideoList)
						if itemErr != nil {
							return CatalogPage{}, fmt.Errorf("decode search series video_list: %w", itemErr)
						}
						count = len(items)
					}
					page.Items = append(page.Items, CatalogItem{
						ID: id, Title: title, Description: strings.TrimSpace(video.Detail.SeriesIntro),
						CoverURL: video.Detail.SeriesCover, CoverExpiresAt: catalogNewReleaseURLExpiry(video.Detail.SeriesCover),
						EpisodeCount: count,
					})
					continue
				}
				if err := v103RequireJSONArrayLimit(video.Detail.Cards, maxCatalogSearchRows, "search nested cards"); err != nil {
					return CatalogPage{}, err
				}
				var cards []struct {
					SeriesID    json.RawMessage `json:"series_id"`
					SeriesIDStr json.RawMessage `json:"series_id_str"`
					Title       string          `json:"series_title"`
					Intro       string          `json:"series_intro"`
					Cover       string          `json:"series_cover"`
					Count       int             `json:"episode_cnt"`
				}
				if len(bytes.TrimSpace(video.Detail.Cards)) > 0 {
					if err := json.Unmarshal(video.Detail.Cards, &cards); err != nil {
						return CatalogPage{}, fmt.Errorf("decode search nested cards: %w", err)
					}
				}
				for _, card := range cards {
					cardID, err := v103FirstWireString(card.SeriesIDStr, card.SeriesID)
					if err != nil {
						return CatalogPage{}, fmt.Errorf("decode search card ID: %w", err)
					}
					cardTitle := strings.TrimSpace(card.Title)
					if cardID == "" || cardTitle == "" {
						continue
					}
					page.Items = append(page.Items, CatalogItem{
						ID: cardID, Title: cardTitle, Description: strings.TrimSpace(card.Intro),
						CoverURL: card.Cover, CoverExpiresAt: catalogNewReleaseURLExpiry(card.Cover),
						EpisodeCount: card.Count,
					})
				}
			}
		}
	}
	if page.HasMore && page.Cursor == "" {
		return CatalogPage{}, errors.New("search says more data exists without next_offset")
	}
	if !page.HasMore {
		page.Cursor = ""
	}
	return page, nil
}

// BuildSeriesDetailRequest creates the observed video_detail POST and body.
// Signature processing remains the responsibility of Core's injected Signer.
func (p V103CatalogProtocol) BuildSeriesDetailRequest(profile DeviceProfile, seriesID string, now time.Time) (*http.Request, error) {
	if !validV103SeriesID(seriesID) {
		return nil, errors.New("series ID must be a 4-25 digit identifier")
	}
	pairs, err := v103PlaybackQueryPairs(profile, p.DeviceType, now)
	if err != nil {
		return nil, err
	}
	requestURL, err := p.buildV5URL(v103SeriesPath, pairs, now)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"series_id": seriesID,
		"biz_param": map[string]any{
			"caller_scene":              "single_col",
			"detail_page_version":       0,
			"from_video_id":             "",
			"need_all_video_definition": false,
			"need_mp4_align":            false,
			"source":                    4,
			"video_id_type":             1,
		},
	})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := p.applyV5CatalogHeaders(request, profile, now, body); err != nil {
		return nil, err
	}
	return request, nil
}

// ParseSeriesDetailResponse parses the video_detail response. Missing disable_play
// remains unknown rather than being interpreted as playable.
func (p V103CatalogProtocol) ParseSeriesDetailResponse(statusCode int, body []byte) (CatalogSeriesDetail, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogSeriesDetail{}, fmt.Errorf("unexpected series HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			VideoData   json.RawMessage `json:"video_data"`
			RelatedBook json.RawMessage `json:"video_relate_book"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series response: %w", err)
	}
	return p.parseSeriesDetailData(envelope.Code, envelope.Data.VideoData, envelope.Data.RelatedBook)
}

func (p V103CatalogProtocol) parseSeriesDetailData(codeRaw, videoData, relatedBook json.RawMessage) (CatalogSeriesDetail, error) {
	code, err := v103WireString(codeRaw)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series response code: %w", err)
	}
	if code != "" && code != "0" {
		return CatalogSeriesDetail{}, fmt.Errorf("series returned service code %s", code)
	}
	if err := v103RequireObjectListLimit(videoData, maxCatalogAuxiliaryItems, "series video_data"); err != nil {
		return CatalogSeriesDetail{}, err
	}
	rows, err := v103ObjectList(videoData)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series video_data: %w", err)
	}
	if len(rows) != 1 {
		return CatalogSeriesDetail{}, errors.New("series response must contain exactly one video_data object")
	}

	var wire struct {
		SeriesID    json.RawMessage `json:"series_id"`
		SeriesIDStr json.RawMessage `json:"series_id_str"`
		Title       string          `json:"series_title"`
		Intro       string          `json:"series_intro"`
		Cover       string          `json:"series_cover"`
		Count       int             `json:"episode_cnt"`
		Status      int             `json:"series_status"`
		PayInfo     struct {
			PayType int `json:"pay_type"`
		} `json:"pay_info"`
		ContentType        int             `json:"content_type"`
		CreateTime         int64           `json:"create_time"`
		IsMultiSeason      bool            `json:"is_multi_season"`
		SeasonIndex        json.RawMessage `json:"season_index"`
		RelatedAlbumID     json.RawMessage `json:"related_album_id"`
		RelatedNovelBookID json.RawMessage `json:"related_novel_book_id"`
		Subtitles          json.RawMessage `json:"series_sub_title_list"`
		RightText          string          `json:"episode_right_text"`
		SecondaryInfos     json.RawMessage `json:"secondary_infos"`
		HotScore           json.RawMessage `json:"hot_score"`
		SeriesPlayCnt      json.RawMessage `json:"series_play_cnt"`
		FollowedCnt        json.RawMessage `json:"followed_cnt"`
		DiggCnt            json.RawMessage `json:"digg_cnt"`
		VideoPlatform      json.RawMessage `json:"video_platform"`
		AgeGateInfo        struct {
			AgeGate json.RawMessage `json:"age_gate"`
		} `json:"age_gate_info"`
		Episodes json.RawMessage `json:"video_list"`
	}
	if err := json.Unmarshal(rows[0], &wire); err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series video_data fields: %w", err)
	}
	if err := v103RequireJSONArrayLimit(wire.Subtitles, 16, "series subtitles"); err != nil {
		return CatalogSeriesDetail{}, err
	}
	if err := v103RequireJSONArrayLimit(wire.SecondaryInfos, 64, "series secondary infos"); err != nil {
		return CatalogSeriesDetail{}, err
	}
	var subtitlesWire []string
	if len(bytes.TrimSpace(wire.Subtitles)) > 0 && !bytes.Equal(bytes.TrimSpace(wire.Subtitles), []byte("null")) {
		if err := json.Unmarshal(wire.Subtitles, &subtitlesWire); err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("decode series subtitles: %w", err)
		}
	}
	var secondaryInfosWire []struct {
		Content  string          `json:"content"`
		DataType json.RawMessage `json:"data_type"`
		Schema   string          `json:"schema"`
	}
	if len(bytes.TrimSpace(wire.SecondaryInfos)) > 0 && !bytes.Equal(bytes.TrimSpace(wire.SecondaryInfos), []byte("null")) {
		if err := json.Unmarshal(wire.SecondaryInfos, &secondaryInfosWire); err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("decode series secondary infos: %w", err)
		}
	}
	id, err := v103FirstWireString(wire.SeriesIDStr, wire.SeriesID)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series ID: %w", err)
	}
	if id == "" || strings.TrimSpace(wire.Title) == "" {
		return CatalogSeriesDetail{}, errors.New("series response is missing ID or title")
	}
	relatedAlbumID, err := v103FirstWireString(wire.RelatedAlbumID)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode related album ID: %w", err)
	}
	relatedNovelBookID, err := v103FirstWireString(wire.RelatedNovelBookID)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode related novel book ID: %w", err)
	}
	// The upstream uses "0" as an empty sentinel for optional relationship IDs.
	if relatedAlbumID == "0" {
		relatedAlbumID = ""
	}
	if relatedNovelBookID == "0" {
		relatedNovelBookID = ""
	}
	for name, value := range map[string]string{
		"related album ID":      relatedAlbumID,
		"related novel book ID": relatedNovelBookID,
	} {
		if value != "" && !validV103SeriesID(value) {
			return CatalogSeriesDetail{}, fmt.Errorf("%s is invalid", name)
		}
	}
	seasonIndex, err := parseV103SeasonInt(wire.SeasonIndex, "season index", 1000)
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	novel, err := parseV103RelatedNovel(relatedBook)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode related novel: %w", err)
	}
	heat, err := parseV103NonNegativeInt64(wire.HotScore, "series hot score")
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	playCount, err := parseV103NonNegativeInt64(wire.SeriesPlayCnt, "series play count")
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	followCount, err := parseV103NonNegativeInt64(wire.FollowedCnt, "series follow count")
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	diggCount, err := parseV103NonNegativeInt64(wire.DiggCnt, "series digg count")
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	platform, err := parseV103SeasonInt(wire.VideoPlatform, "video platform", 255)
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	ageGate, err := parseV103SeasonInt(wire.AgeGateInfo.AgeGate, "age gate", 255)
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	subtitles, err := parseV103SeriesSubtitles(subtitlesWire)
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	rightText := strings.TrimSpace(wire.RightText)
	if len(rightText) > 512 || hasControlChars(rightText) {
		return CatalogSeriesDetail{}, errors.New("series right text is invalid")
	}
	secondaryInfos, err := parseV103SecondaryInfos(secondaryInfosWire)
	if err != nil {
		return CatalogSeriesDetail{}, err
	}
	if err := v103RequireJSONArrayLimit(wire.Episodes, maxCatalogSeriesEpisodes, "series video_list"); err != nil {
		return CatalogSeriesDetail{}, err
	}
	rawEpisodes, err := v103ObjectList(wire.Episodes)
	if err != nil {
		return CatalogSeriesDetail{}, fmt.Errorf("decode series video_list: %w", err)
	}

	type episodeWire struct {
		ID           json.RawMessage `json:"vid"`
		Number       int             `json:"vid_index"`
		Title        string          `json:"title"`
		Duration     int64           `json:"duration"`
		SeriesID     json.RawMessage `json:"series_id"`
		DisablePlay  *bool           `json:"disable_play"`
		Vertical     bool            `json:"vertical"`
		IsNew        bool            `json:"is_newly_update"`
		Cover        string          `json:"cover"`
		EpisodeCover string          `json:"episode_cover"`
		ContentType  int             `json:"content_type"`
		CommentCount json.RawMessage `json:"comment_count"`
		DiggCount    json.RawMessage `json:"digged_count"`
	}
	parsed := make([]episodeWire, len(rawEpisodes))
	minNumber := 0
	for i, raw := range rawEpisodes {
		if err := json.Unmarshal(raw, &parsed[i]); err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("decode episode %d: %w", i+1, err)
		}
		if i == 0 || parsed[i].Number < minNumber {
			minNumber = parsed[i].Number
		}
	}
	shift := 0
	if len(parsed) > 0 && minNumber == 0 {
		shift = 1
	}
	sharedEpisodeTitle := ""
	sharedTitle := len(parsed) > 1
	for index, item := range parsed {
		title := strings.TrimSpace(item.Title)
		if index == 0 {
			sharedEpisodeTitle = title
			continue
		}
		if title != sharedEpisodeTitle {
			sharedTitle = false
			break
		}
	}
	seriesIntro := strings.TrimSpace(wire.Intro)
	episodes := make([]CatalogEpisode, 0, len(parsed))
	for i, item := range parsed {
		episodeID, err := v103WireString(item.ID)
		if err != nil || episodeID == "" {
			return CatalogSeriesDetail{}, fmt.Errorf("episode %d has no valid ID", i+1)
		}
		episodeSeriesID, err := v103WireString(item.SeriesID)
		if err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("episode %d has an invalid series ID", i+1)
		}
		if episodeSeriesID == "" {
			episodeSeriesID = id
		}
		number := item.Number + shift
		if number < 1 {
			return CatalogSeriesDetail{}, fmt.Errorf("episode %d has an invalid number", i+1)
		}
		playable, known := false, item.DisablePlay != nil
		if known {
			playable = !*item.DisablePlay
		}
		episodeTitle := strings.TrimSpace(item.Title)
		if episodeTitle == "" || episodeTitle == seriesIntro || (sharedTitle && episodeTitle == sharedEpisodeTitle) {
			episodeTitle = fmt.Sprintf("第%d集", number)
		}
		cover := item.EpisodeCover
		if cover == "" {
			cover = item.Cover
		}
		commentCount, err := parseV103NonNegativeInt64(item.CommentCount, "episode comment count")
		if err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("episode %d: %w", i+1, err)
		}
		diggCount, err := parseV103NonNegativeInt64(item.DiggCount, "episode digg count")
		if err != nil {
			return CatalogSeriesDetail{}, fmt.Errorf("episode %d: %w", i+1, err)
		}
		episodes = append(episodes, CatalogEpisode{
			ID: episodeID, SeriesID: episodeSeriesID, Number: number, Title: episodeTitle,
			DurationSeconds: item.Duration, Playable: playable, PlayabilityKnown: known,
			Vertical: item.Vertical, IsNew: item.IsNew, CoverURL: cover,
			CoverExpiresAt: catalogNewReleaseURLExpiry(cover), ContentType: item.ContentType,
			CommentCount: commentCount, DiggCount: diggCount,
		})
	}
	if wire.Count == 0 {
		wire.Count = len(episodes)
	}
	return CatalogSeriesDetail{
		CatalogItem: CatalogItem{ID: id, Title: strings.TrimSpace(wire.Title),
			Description: strings.TrimSpace(wire.Intro), CoverURL: wire.Cover,
			CoverExpiresAt: catalogNewReleaseURLExpiry(wire.Cover), EpisodeCount: wire.Count},
		Status: wire.Status, PayType: wire.PayInfo.PayType, ContentType: wire.ContentType,
		CreatedAtUnix: wire.CreateTime, IsMultiSeason: wire.IsMultiSeason,
		SeasonIndex: seasonIndex, RelatedAlbumID: relatedAlbumID,
		RelatedNovelBookID: relatedNovelBookID, Novel: novel,
		RightText: rightText, Subtitles: subtitles, SecondaryInfos: secondaryInfos,
		Platform: platform, AgeGate: ageGate, Heat: heat, PlayCount: playCount,
		FollowCount: followCount, DiggCount: diggCount, Episodes: episodes,
	}, nil
}

func parseV103NonNegativeInt64(raw json.RawMessage, field string) (int64, error) {
	value, err := v103WireString(raw)
	if err != nil {
		return 0, fmt.Errorf("decode %s: %w", field, err)
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("%s is outside its limit", field)
	}
	return parsed, nil
}

// normalizeV103DisplayText accepts benign line breaks/tabs in upstream display
// copy and reduces them to a single space; schema and URL fields stay strict.
func normalizeV103DisplayText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func parseV103SeriesSubtitles(values []string) ([]string, error) {
	if len(values) > 16 {
		return nil, errors.New("series subtitle count exceeds its limit")
	}
	out := make([]string, 0, len(values))
	for index, value := range values {
		value = normalizeV103DisplayText(value)
		if value == "" {
			continue
		}
		if len(value) > 512 || hasControlChars(value) {
			return nil, fmt.Errorf("series subtitle %d is invalid", index+1)
		}
		out = append(out, value)
	}
	return out, nil
}

func parseV103SecondaryInfos(values []struct {
	Content  string          `json:"content"`
	DataType json.RawMessage `json:"data_type"`
	Schema   string          `json:"schema"`
}) ([]CatalogSecondaryInfo, error) {
	if len(values) > 64 {
		return nil, errors.New("series secondary info count exceeds its limit")
	}
	out := make([]CatalogSecondaryInfo, 0, len(values))
	for index, value := range values {
		content := normalizeV103DisplayText(value.Content)
		schema := strings.TrimSpace(value.Schema)
		if content == "" {
			continue
		}
		rawKind := bytes.TrimSpace(value.DataType)
		if len(rawKind) == 0 || bytes.Equal(rawKind, []byte("null")) {
			return nil, fmt.Errorf("series secondary info %d is missing data type", index+1)
		}
		kind, err := parseV103SeasonInt(rawKind, "secondary info data type", 10000)
		if err != nil {
			return nil, fmt.Errorf("series secondary info %d has invalid data type: %w", index+1, err)
		}
		if len(content) > 512 || hasControlChars(content) ||
			len(schema) > 2048 || hasControlChars(schema) {
			return nil, fmt.Errorf("series secondary info %d is invalid", index+1)
		}
		out = append(out, CatalogSecondaryInfo{Kind: kind, Text: content, Schema: schema})
	}
	return out, nil
}

func parseV103RelatedNovel(raw json.RawMessage) (*CatalogNovel, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	if raw[0] != '{' {
		return nil, errors.New("related book must be an object or null")
	}
	var wire struct {
		ShowAt json.RawMessage `json:"ShowInEpisodeIndex"`
		Book   struct {
			ID     json.RawMessage `json:"book_id"`
			Title  string          `json:"book_name"`
			Short  string          `json:"book_short_name"`
			Status json.RawMessage `json:"creation_status"`
			Reads  json.RawMessage `json:"read_count"`
			Tags   string          `json:"tags"`
			Cover  string          `json:"thumb_url"`
		} `json:"book_info"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, err
	}
	if err := v103RequireJSONArrayLimit(wire.ShowAt, 64, "related novel display episodes"); err != nil {
		return nil, err
	}
	var showAtWire []int
	if len(bytes.TrimSpace(wire.ShowAt)) > 0 && !bytes.Equal(bytes.TrimSpace(wire.ShowAt), []byte("null")) {
		if err := json.Unmarshal(wire.ShowAt, &showAtWire); err != nil {
			return nil, fmt.Errorf("decode related novel display episodes: %w", err)
		}
	}
	bookID, err := v103FirstWireString(wire.Book.ID)
	if err != nil {
		return nil, fmt.Errorf("decode book ID: %w", err)
	}
	if bookID == "" || bookID == "0" {
		return nil, nil
	}
	if !validV103SeriesID(bookID) {
		return nil, errors.New("book ID is invalid")
	}
	status := -1
	statusText, err := v103WireString(wire.Book.Status)
	if err != nil {
		return nil, fmt.Errorf("decode creation status: %w", err)
	}
	if statusText != "" {
		status, err = strconv.Atoi(statusText)
		if err != nil || status < 0 || status > 255 {
			return nil, errors.New("creation status is outside its limit")
		}
	}
	reads := int64(0)
	readsText, err := v103WireString(wire.Book.Reads)
	if err != nil {
		return nil, fmt.Errorf("decode read count: %w", err)
	}
	if readsText != "" {
		reads, err = strconv.ParseInt(readsText, 10, 64)
		if err != nil || reads < 0 {
			return nil, errors.New("read count is outside its limit")
		}
	}
	tagsText := strings.TrimSpace(wire.Book.Tags)
	if len(tagsText) > 2048 || hasControlChars(tagsText) {
		return nil, errors.New("related novel tags exceed their limit")
	}
	tags := make([]string, 0)
	if tagsText != "" {
		for _, item := range strings.Split(tagsText, ",") {
			tag := strings.TrimSpace(item)
			if tag == "" {
				continue
			}
			if len(tag) > 128 || len(tags) >= 64 || hasControlChars(tag) {
				return nil, errors.New("related novel tag is invalid")
			}
			tags = append(tags, tag)
		}
	}
	showAt := 0
	if len(showAtWire) > 0 {
		showAt = showAtWire[0]
	}
	cover := strings.TrimSpace(wire.Book.Cover)
	if err := validateCatalogNewReleaseURL(cover); err != nil {
		return nil, fmt.Errorf("related novel cover: %w", err)
	}
	novel := &CatalogNovel{
		BookID: bookID, Title: strings.TrimSpace(wire.Book.Title),
		ShortTitle: strings.TrimSpace(wire.Book.Short), Status: status,
		Tags: tags, Reads: reads, CoverURL: cover,
		CoverExpiresAt: catalogNewReleaseURLExpiry(cover), ShowAtEpisode: showAt,
	}
	if err := validateCatalogNovel(novel); err != nil {
		return nil, err
	}
	return novel, nil
}

// buildV5URL creates a V5 query without the legacy ts parameter. The V5 signer
// replaces the existing _rticket value in place and signs this exact order.
func (p V103CatalogProtocol) buildV5URL(path string, pairs [][2]string, now time.Time) (*url.URL, error) {
	return buildV103V5OriginURL(p.APIOrigin, defaultV103APIOrigin, "APIOrigin", path, pairs, now)
}

func buildV103V5OriginURL(originText, defaultOrigin, originName, path string, pairs [][2]string, now time.Time) (*url.URL, error) {
	if now.IsZero() {
		return nil, errors.New("V5 request timestamp is required")
	}
	originText = strings.TrimRight(strings.TrimSpace(originText), "/")
	if originText == "" {
		originText = defaultOrigin
	}
	origin, err := url.Parse(originText)
	if err != nil || origin.Host == "" || (origin.Scheme != "https" && origin.Scheme != "http") ||
		origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" ||
		(origin.Path != "" && origin.Path != "/") {
		return nil, fmt.Errorf("%s must be an HTTP(S) origin without path, query, userinfo or fragment", originName)
	}
	if !strings.HasPrefix(path, "/") {
		return nil, errors.New("protocol path must be absolute")
	}
	pairs = append([][2]string(nil), pairs...)
	tickets := 0
	for i := range pairs {
		switch pairs[i][0] {
		case "ts":
			return nil, errors.New("V5 request query must not contain ts")
		case "_rticket":
			tickets++
			pairs[i][1] = strconv.FormatInt(now.UnixMilli(), 10)
		}
	}
	if tickets != 1 {
		return nil, errors.New("V5 request query must contain exactly one _rticket")
	}
	origin.Path = path
	origin.RawPath = ""
	origin.RawQuery = v103EncodeQuery(pairs)
	return origin, nil
}

// applyV5CatalogHeaders sets the uncompressed JSON request metadata shared by
// V5 catalog detail operations. Playback media requests use their own gzip headers.
func (p V103CatalogProtocol) applyV5CatalogHeaders(request *http.Request, profile DeviceProfile, now time.Time, body []byte) error {
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("User-Agent", v103PlaybackUserAgent(profile.Device))
	request.Header.Set("x-ss-req-ticket", strconv.FormatInt(now.UnixMilli(), 10))
	request.Header.Set("sdk-version", "2")
	request.Header.Set("passport-sdk-version", "5051452")
	request.Header.Set("x-vc-bdturing-sdk-version", "4.0.3.cn")
	request.Header.Set("x-xs-from-web", "0")
	if body != nil {
		request.Header.Set("Content-Type", "application/json; charset=utf-8")
		sum := md5.Sum(body)
		request.Header.Set("x-ss-stub", strings.ToUpper(hex.EncodeToString(sum[:])))
	}
	if cookie := v103GuestCookie(profile); cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	if profile.StoreRegion != "" {
		request.Header.Set("x-tt-store-region", profile.StoreRegion)
	}
	if profile.StoreRegionSrc != "" {
		request.Header.Set("x-tt-store-region-src", profile.StoreRegionSrc)
	}
	return nil
}

func (p V103CatalogProtocol) buildURL(path string, pairs [][2]string, now time.Time) (*url.URL, error) {
	return buildV103OriginURL(p.APIOrigin, defaultV103APIOrigin, "APIOrigin", path, pairs, now)
}

func (p V103CatalogProtocol) buildDistributionURL(path string, pairs [][2]string, now time.Time) (*url.URL, error) {
	return buildV103OriginURL(
		p.DistributionOrigin, defaultV103DistributionOrigin, "DistributionOrigin", path, pairs, now,
	)
}

func buildV103OriginURL(originText, defaultOrigin, originName, path string, pairs [][2]string, now time.Time) (*url.URL, error) {
	originText = strings.TrimRight(strings.TrimSpace(originText), "/")
	if originText == "" {
		originText = defaultOrigin
	}
	origin, err := url.Parse(originText)
	if err != nil || origin.Host == "" || (origin.Scheme != "https" && origin.Scheme != "http") ||
		origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" ||
		(origin.Path != "" && origin.Path != "/") {
		return nil, fmt.Errorf("%s must be an HTTP(S) origin without path, query, userinfo or fragment", originName)
	}
	if !strings.HasPrefix(path, "/") {
		return nil, errors.New("protocol path must be absolute")
	}
	pairs = append(append([][2]string{}, pairs...),
		[2]string{"ts", strconv.FormatInt(now.UnixMilli()/1000, 10)},
		[2]string{"_rticket", strconv.FormatInt(now.UnixMilli(), 10)},
	)
	origin.Path = path
	origin.RawPath = ""
	origin.RawQuery = v103EncodeQuery(pairs)
	return origin, nil
}

func v103DeviceQueryPairs(profile DeviceProfile, deviceType string) ([][2]string, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, fmt.Errorf("invalid registered device profile: %w", err)
	}
	if profile.DeviceID == "" || profile.InstallID == "" {
		return nil, errors.New("device profile must be registered before building a signed catalog request")
	}
	kind, pad := "phone", "0"
	switch deviceType {
	case "", "phone":
	case "pad":
		kind, pad = "pad", "1"
	default:
		return nil, errors.New("DeviceType must be phone or pad")
	}
	d := profile.Device
	return [][2]string{
		{"iid", profile.InstallID},
		{"device_id", profile.DeviceID},
		{"ac", "wifi"},
		{"channel", d.Channel},
		{"aid", v103AID},
		{"app_name", v103AppName},
		{"cdid", profile.CDID},
		{"version_code", v103VersionCode},
		{"version_name", v103VersionName},
		{"device_platform", "android"},
		{"os", "android"},
		{"ssmix", "a"},
		{"device_type", d.Model},
		{"device_brand", d.Brand},
		{"language", "zh"},
		{"os_api", strconv.Itoa(d.OSAPI)},
		{"os_version", d.OSVersion},
		{"manifest_version_code", v103VersionCode},
		{"resolution", d.Resolution},
		{"dpi", strconv.Itoa(d.DPI)},
		{"update_version_code", v103VersionCode},
		{"host_abi", "arm64-v8a"},
		{"dragon_device_type", kind},
		{"pv_player", v103VersionCode},
		{"compliance_status", "0"},
		{"need_personal_recommend", "1"},
		{"player_so_load", "1"},
		{"is_android_pad_screen", pad},
		{"openudid", profile.OpenUDID},
	}, nil
}

func (p V103CatalogProtocol) applyHeaders(request *http.Request, profile DeviceProfile, now time.Time, body []byte) error {
	n, err := p.nextRandomInt31()
	if err != nil {
		return fmt.Errorf("generate reading request ID: %w", err)
	}
	suffix := int64(n)
	if suffix < 0 {
		suffix = -suffix
	}
	d := profile.Device
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("X-Xs-From-Web", "0")
	request.Header.Set("x-vc-bdturing-sdk-version", "3.7.2.cn")
	request.Header.Set("User-Agent", fmt.Sprintf("%s/%s (Linux; U; Android %s; zh_CN; %s; Build/%s; Cronet/TTNetVersion:8d40f833 2026-03-03 QuicVersion:21ac1950 2025-11-18)",
		v103Package, v103VersionCode, d.OSVersion, d.Model, d.Build))
	request.Header.Set("x-reading-request", fmt.Sprintf("%d-%d", now.UnixMilli(), suffix))
	request.Header.Set("x-ss-dp", v103AID)
	request.Header.Set("lc", "101")
	if body != nil {
		request.Header.Set("Content-Type", "application/json; charset=UTF-8")
		sum := md5.Sum(body)
		request.Header.Set("x-ss-stub", strings.ToUpper(hex.EncodeToString(sum[:])))
	}
	if profile.TTReq != "" {
		request.Header.Set("Cookie", v103GuestCookie(profile))
	}
	return nil
}

func (p V103CatalogProtocol) nextRandomInt31() (int32, error) {
	if p.RandomInt31 != nil {
		return p.RandomInt31()
	}
	n, err := crand.Int(crand.Reader, big.NewInt(1<<31))
	if err != nil {
		return 0, err
	}
	return int32(n.Int64()), nil
}

func v103EncodeQuery(pairs [][2]string) string {
	parts := make([]string, len(pairs))
	for index, pair := range pairs {
		parts[index] = v103EncodeComponent(pair[0]) + "=" + v103EncodeComponent(pair[1])
	}
	return strings.Join(parts, "&")
}

func v103EncodeComponent(value string) string {
	const unreserved = "-_.!~*'()"
	var out strings.Builder
	for _, char := range []byte(value) {
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') ||
			(char >= '0' && char <= '9') || strings.ContainsRune(unreserved, rune(char)) {
			out.WriteByte(char)
		} else {
			out.WriteString(fmt.Sprintf("%%%02X", char))
		}
	}
	return out.String()
}

func v103WireString(raw json.RawMessage) (string, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return "", nil
	}
	if raw[0] == '"' {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", err
		}
		return value, nil
	}
	if (raw[0] >= '0' && raw[0] <= '9') || raw[0] == '-' {
		return string(raw), nil
	}
	return "", errors.New("value must be a string or number")
}

func v103FirstWireString(values ...json.RawMessage) (string, error) {
	for _, raw := range values {
		value, err := v103WireString(raw)
		if err != nil {
			return "", err
		}
		if value != "" {
			return value, nil
		}
	}
	return "", nil
}

func v103ObjectList(raw json.RawMessage) ([]json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	switch raw[0] {
	case '[':
		var many []json.RawMessage
		if err := json.Unmarshal(raw, &many); err != nil {
			return nil, err
		}
		return many, nil
	case '{':
		return []json.RawMessage{append(json.RawMessage(nil), raw...)}, nil
	default:
		return nil, errors.New("value must be an object, array or null")
	}
}

func validV103SeriesID(value string) bool {
	if len(value) < 4 || len(value) > 25 {
		return false
	}
	return digitsOnly(value)
}

func v103GuestCookie(profile DeviceProfile) string {
	return "passport_csrf_token=; passport_csrf_token_default=; store-region=" + profile.StoreRegion +
		"; store-region-src=" + profile.StoreRegionSrc + "; install_id=" + profile.InstallID + "; ttreq=" + profile.TTReq
}
