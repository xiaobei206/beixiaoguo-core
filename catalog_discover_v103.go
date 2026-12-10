package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	v103DiscoverTabPath        = "/reading/bookapi/bookmall/tab/v1/"
	v103DiscoverCellChangePath = "/reading/bookapi/bookmall/cell/change/v1/"
)

var _ CatalogDiscoveryProtocol = V103CatalogProtocol{}

// ResolveDiscoverChannel maps the legacy bookmall tab names to their explicit
// request/response tab pair. The values are protocol data, not arbitrary paths.
func (p V103CatalogProtocol) ResolveDiscoverChannel(name string) (CatalogDiscoverChannel, error) {
	switch strings.TrimSpace(name) {
	case "", "推荐", "recommend":
		return CatalogDiscoverChannel{Name: "推荐", RequestTab: "-1", ResponseTab: 16, BottomTab: "7"}, nil
	case "漫剧", "motion":
		return CatalogDiscoverChannel{Name: "漫剧", RequestTab: "36", ResponseTab: 36, BottomTab: "7"}, nil
	case "真人剧", "live":
		return CatalogDiscoverChannel{Name: "真人剧", RequestTab: "39", ResponseTab: 39, BottomTab: "7"}, nil
	case "找剧":
		return CatalogDiscoverChannel{Name: "找剧", RequestTab: "8", ResponseTab: 8, BottomTab: "0"}, nil
	case "首页真人剧":
		return CatalogDiscoverChannel{Name: "首页真人剧", RequestTab: "38", ResponseTab: 38, BottomTab: "0"}, nil
	case "首页漫剧":
		return CatalogDiscoverChannel{Name: "首页漫剧", RequestTab: "32", ResponseTab: 32, BottomTab: "0"}, nil
	case "电影":
		return CatalogDiscoverChannel{Name: "电影", RequestTab: "14", ResponseTab: 14, BottomTab: "0"}, nil
	case "听书":
		return CatalogDiscoverChannel{Name: "听书", RequestTab: "5", ResponseTab: 5, BottomTab: "0"}, nil
	case "小说":
		return CatalogDiscoverChannel{Name: "小说", RequestTab: "2", ResponseTab: 2, BottomTab: "0"}, nil
	case "社区":
		return CatalogDiscoverChannel{Name: "社区", RequestTab: "33", ResponseTab: 33, BottomTab: "10"}, nil
	case "漫画":
		return CatalogDiscoverChannel{Name: "漫画", RequestTab: "9", ResponseTab: 9, BottomTab: "0"}, nil
	case "大视听":
		return CatalogDiscoverChannel{Name: "大视听", RequestTab: "19", ResponseTab: 19, BottomTab: "0"}, nil
	case "经典":
		return CatalogDiscoverChannel{Name: "经典", RequestTab: "11", ResponseTab: 11, BottomTab: "0"}, nil
	case "知识":
		return CatalogDiscoverChannel{Name: "知识", RequestTab: "12", ResponseTab: 12, BottomTab: "0"}, nil
	default:
		return CatalogDiscoverChannel{}, fmt.Errorf("unknown discover channel %q", name)
	}
}

func (p V103CatalogProtocol) validateDiscoverChannel(channel CatalogDiscoverChannel) error {
	resolved, err := p.ResolveDiscoverChannel(channel.Name)
	if err != nil || resolved != channel {
		return errors.New("discover channel does not match a supported v1.0.3 channel")
	}
	return nil
}

// BuildDiscoverTabRequest constructs the signed bookmall/tab request.
func (p V103CatalogProtocol) BuildDiscoverTabRequest(profile DeviceProfile, channel CatalogDiscoverChannel, now time.Time) (*http.Request, error) {
	if err := p.validateDiscoverChannel(channel); err != nil {
		return nil, err
	}
	if now.IsZero() {
		return nil, errors.New("discover request timestamp is required")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"tab_type", channel.RequestTab},
		[2]string{"offset", "0"},
		[2]string{"client_req_type", "3"},
		[2]string{"bottom_tab_type", channel.BottomTab},
		[2]string{"bottom_tab_type_list", "7,0,1,2,3,4"},
	)
	requestURL, err := p.buildURL(v103DiscoverTabPath, pairs, now)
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

// BuildDiscoverCellChangeRequest constructs the unlimited-feed continuation GET.
func (p V103CatalogProtocol) BuildDiscoverCellChangeRequest(profile DeviceProfile, next CatalogDiscoverContinuation, now time.Time) (*http.Request, error) {
	if !validV103SeriesID(next.CellID) || !validDiscoverTypeCode(next.TabType) ||
		!validDiscoverTypeCode(next.ShowType) || next.Offset < 0 || next.Offset > maxCatalogDiscoverOffset ||
		next.SessionID == "" || len(next.SessionID) > maxCatalogDiscoverSessionBytes ||
		hasControlChars(next.SessionID) || len(next.ClientTemplate) > 32 || hasControlChars(next.ClientTemplate) {
		return nil, errors.New("discover continuation is invalid")
	}
	if now.IsZero() {
		return nil, errors.New("discover request timestamp is required")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"cell_id", next.CellID},
		[2]string{"offset", strconv.Itoa(next.Offset)},
		[2]string{"limit", "20"},
		[2]string{"change_type", "0"},
		[2]string{"tab_type", next.TabType},
		[2]string{"show_type", next.ShowType},
		[2]string{"client_req_type", "2"},
		[2]string{"session_id", next.SessionID},
	)
	if next.ClientTemplate != "" {
		pairs = append(pairs, [2]string{"client_template", next.ClientTemplate})
	}
	requestURL, err := p.buildURL(v103DiscoverCellChangePath, pairs, now)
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

// ParseDiscoverTabResponse extracts the requested bookmall tab and its first
// unlimited-feed handle. It accepts numeric or string tab/session fields.
func (p V103CatalogProtocol) ParseDiscoverTabResponse(statusCode int, body []byte, channel CatalogDiscoverChannel) (CatalogDiscoverTab, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogDiscoverTab{}, fmt.Errorf("unexpected discover HTTP status %d", statusCode)
	}
	if err := p.validateDiscoverChannel(channel); err != nil {
		return CatalogDiscoverTab{}, err
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Tabs json.RawMessage `json:"tab_item"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogDiscoverTab{}, fmt.Errorf("decode discover response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogDiscoverTab{}, fmt.Errorf("discover returned invalid service code %q", code)
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Tabs, maxCatalogAuxiliaryItems, "discover tabs"); err != nil {
		return CatalogDiscoverTab{}, err
	}
	var tabs []struct {
		TabType  json.RawMessage `json:"tab_type"`
		HasMore  bool            `json:"has_more"`
		Session  json.RawMessage `json:"session_id"`
		Template json.RawMessage `json:"client_template"`
		Cells    json.RawMessage `json:"cell_data"`
	}
	if len(envelope.Data.Tabs) > 0 && string(envelope.Data.Tabs) != "null" {
		if err := json.Unmarshal(envelope.Data.Tabs, &tabs); err != nil {
			return CatalogDiscoverTab{}, fmt.Errorf("decode discover tabs: %w", err)
		}
	}
	result := CatalogDiscoverTab{Items: []CatalogItem{}}
	for _, tab := range tabs {
		tabType, err := v103DiscoverWireInt(tab.TabType)
		if err != nil {
			return CatalogDiscoverTab{}, fmt.Errorf("decode discover tab type: %w", err)
		}
		if tabType != channel.ResponseTab {
			continue
		}
		result.HasMore = tab.HasMore
		if err := v103ParseDiscoverCells(tab.Cells, &result.Items); err != nil {
			return CatalogDiscoverTab{}, err
		}
		session, err := v103WireString(tab.Session)
		if err != nil {
			return CatalogDiscoverTab{}, fmt.Errorf("decode discover session: %w", err)
		}
		template, err := v103WireString(tab.Template)
		if err != nil {
			return CatalogDiscoverTab{}, fmt.Errorf("decode discover template: %w", err)
		}
		if session != "" {
			result.Continuation = v103FindDiscoverContinuation(tab.Cells, session, template, channel.ResponseTab)
		}
		break
	}
	return result, nil
}

// ParseDiscoverCellChangeResponse parses a continuation page with bounded
// recursive card traversal and validates its service paging metadata.
func (p V103CatalogProtocol) ParseDiscoverCellChangeResponse(statusCode int, body []byte) (CatalogDiscoverChange, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogDiscoverChange{}, fmt.Errorf("unexpected cell-change HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			HasMore    bool            `json:"has_more"`
			NextOffset json.RawMessage `json:"next_offset"`
			Session    json.RawMessage `json:"session_id"`
			View       json.RawMessage `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogDiscoverChange{}, fmt.Errorf("decode cell-change response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogDiscoverChange{}, fmt.Errorf("cell change returned invalid service code %q", code)
	}
	offset, err := v103DiscoverWireInt(envelope.Data.NextOffset)
	if err != nil || offset < 0 || offset > maxCatalogDiscoverOffset {
		return CatalogDiscoverChange{}, errors.New("cell-change next offset is invalid")
	}
	session, err := v103WireString(envelope.Data.Session)
	if err != nil || len(session) > maxCatalogDiscoverSessionBytes || hasControlChars(session) {
		return CatalogDiscoverChange{}, errors.New("cell-change session is invalid")
	}
	result := CatalogDiscoverChange{
		Items: []CatalogItem{}, HasMore: envelope.Data.HasMore,
		NextOffset: offset, SessionID: session,
	}
	if err := v103ParseDiscoverCells(envelope.Data.View, &result.Items); err != nil {
		return CatalogDiscoverChange{}, err
	}
	if result.HasMore && (result.NextOffset == 0 || len(result.Items) == 0) {
		result.HasMore = false
	}
	return result, nil
}

func validDiscoverTypeCode(value string) bool {
	if value == "" || len(value) > 8 {
		return false
	}
	parsed, err := strconv.Atoi(value)
	return err == nil && parsed > 0
}

func v103DiscoverWireInt(raw json.RawMessage) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	value, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("value is not an integer")
	}
	return parsed, nil
}

func v103FindDiscoverContinuation(raw json.RawMessage, session, template string, tabType int) *CatalogDiscoverContinuation {
	cells, err := v103ObjectList(raw)
	if err != nil {
		return nil
	}
	var fallback *CatalogDiscoverContinuation
	for _, encoded := range cells {
		var cell map[string]json.RawMessage
		if json.Unmarshal(encoded, &cell) != nil {
			continue
		}
		cellID, err := v103FirstWireString(cell["cell_id_str"], cell["cell_id"])
		if err != nil || !validV103SeriesID(cellID) {
			continue
		}
		showType, err := v103DiscoverWireInt(cell["show_type"])
		if err != nil || showType <= 0 {
			continue
		}
		next := &CatalogDiscoverContinuation{
			CellID: cellID, SessionID: session, ClientTemplate: template,
			ShowType: strconv.Itoa(showType), TabType: strconv.Itoa(tabType),
		}
		nested, err := v103ObjectList(cell["cell_data"])
		if err == nil && len(nested) > 0 {
			return next
		}
		if fallback == nil {
			fallback = next
		}
	}
	return fallback
}

const (
	maxV103DiscoverAggregateEntries  = 512
	maxV103DiscoverAggregateEpisodes = maxCatalogSeriesEpisodes * 4
)

func v103ParseDiscoverCells(raw json.RawMessage, out *[]CatalogItem) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := preflightV103DiscoverCells(raw); err != nil {
		return err
	}
	nodes := 0
	return v103ParseDiscoverCellsDepth(raw, out, 0, &nodes)
}

// preflightV103DiscoverCells counts cell and media fan-out across the complete
// recursive tree before any typed video/book/card decoding takes place.
func preflightV103DiscoverCells(raw json.RawMessage) error {
	entryBudget := 0
	episodeBudget := 0
	return preflightV103DiscoverCellsDepth(raw, 0, &entryBudget, &episodeBudget)
}

func preflightV103DiscoverCellsDepth(raw json.RawMessage, depth int, budget, episodeBudget *int) error {
	if depth > 12 {
		return errors.New("discover cell nesting exceeds its limit")
	}
	if err := v103RequireObjectListLimit(raw, maxCatalogAuxiliaryItems, "discover cells"); err != nil {
		return err
	}
	rows, err := v103ObjectList(raw)
	if err != nil {
		return fmt.Errorf("decode discover cell list: %w", err)
	}
	addEntries := func(count int, label string) error {
		if count > maxV103DiscoverAggregateEntries-*budget {
			return fmt.Errorf("discover aggregate %s count exceeds its limit", label)
		}
		*budget += count
		return nil
	}
	addEpisodes := func(count int) error {
		if count > maxV103DiscoverAggregateEpisodes-*episodeBudget {
			return errors.New("discover aggregate video_list count exceeds its limit")
		}
		*episodeBudget += count
		return nil
	}
	if err := addEntries(len(rows), "entry"); err != nil {
		return err
	}
	for _, row := range rows {
		var cell map[string]json.RawMessage
		if err := json.Unmarshal(row, &cell); err != nil {
			return fmt.Errorf("decode discover cell preflight: %w", err)
		}
		for _, field := range []struct {
			key, label string
		}{{"video_data", "video"}, {"book_data", "book"}} {
			encoded := cell[field.key]
			if len(encoded) == 0 {
				continue
			}
			if err := v103RequireObjectListLimit(encoded, maxCatalogAuxiliaryItems, "discover "+field.key); err != nil {
				return err
			}
			items, err := v103ObjectList(encoded)
			if err != nil {
				return fmt.Errorf("decode discover %s preflight: %w", field.key, err)
			}
			if err := addEntries(len(items), field.label); err != nil {
				return err
			}
			if field.key != "video_data" {
				continue
			}
			for _, item := range items {
				var video struct {
					Detail json.RawMessage `json:"video_detail"`
				}
				if err := json.Unmarshal(item, &video); err != nil {
					return fmt.Errorf("decode discover video preflight: %w", err)
				}
				if len(video.Detail) == 0 {
					continue
				}
				var detail struct {
					Cards json.RawMessage `json:"video_detail_list"`
					List  json.RawMessage `json:"video_list"`
				}
				if err := json.Unmarshal(video.Detail, &detail); err != nil {
					return fmt.Errorf("decode discover video detail preflight: %w", err)
				}
				if len(detail.Cards) > 0 {
					if err := v103RequireJSONArrayLimit(detail.Cards, maxCatalogAuxiliaryItems, "discover nested card"); err != nil {
						return err
					}
					var children []json.RawMessage
					if err := json.Unmarshal(detail.Cards, &children); err != nil {
						return fmt.Errorf("decode discover nested card preflight: %w", err)
					}
					if err := addEntries(len(children), "card"); err != nil {
						return err
					}
				}
				if len(detail.List) > 0 {
					if err := v103RequireJSONArrayLimit(detail.List, maxCatalogSeriesEpisodes, "discover nested video"); err != nil {
						return err
					}
					var children []json.RawMessage
					if err := json.Unmarshal(detail.List, &children); err != nil {
						return fmt.Errorf("decode discover nested video preflight: %w", err)
					}
					if err := addEpisodes(len(children)); err != nil {
						return err
					}
				}
			}
		}
		// Cell-level video_detail is parsed below as well; account for its
		// card fan-out before typed card decoding allocates the result.
		if encoded := cell["video_detail"]; len(encoded) > 0 {
			var detail struct {
				Cards json.RawMessage `json:"video_detail_list"`
			}
			if err := json.Unmarshal(encoded, &detail); err != nil {
				return fmt.Errorf("decode discover cell video detail preflight: %w", err)
			}
			if len(detail.Cards) > 0 {
				if err := v103RequireJSONArrayLimit(detail.Cards, maxCatalogAuxiliaryItems, "discover cell video cards"); err != nil {
					return err
				}
				var cards []json.RawMessage
				if err := json.Unmarshal(detail.Cards, &cards); err != nil {
					return fmt.Errorf("decode discover cell video cards preflight: %w", err)
				}
				if err := addEntries(len(cards), "cell video card"); err != nil {
					return err
				}
			}
		}
		if nested := cell["cell_data"]; len(nested) > 0 {
			if err := preflightV103DiscoverCellsDepth(nested, depth+1, budget, episodeBudget); err != nil {
				return err
			}
		}
	}
	return nil
}

// v103RequireDiscoverObjectListLimit preserves the protocol's object-or-array
// collection shapes while checking array lengths before v103ObjectList expands them.

func v103ParseDiscoverCellsDepth(raw json.RawMessage, out *[]CatalogItem, depth int, nodes *int) error {
	if depth > 12 {
		return errors.New("discover cell nesting exceeds its limit")
	}
	if err := v103RequireObjectListLimit(raw, maxCatalogAuxiliaryItems, "discover cells"); err != nil {
		return err
	}
	rows, err := v103ObjectList(raw)
	if err != nil {
		return fmt.Errorf("decode discover cell list: %w", err)
	}
	for _, row := range rows {
		*nodes++
		if *nodes > 512 {
			return errors.New("discover response exceeds its cell limit")
		}
		var cell map[string]json.RawMessage
		if err := json.Unmarshal(row, &cell); err != nil {
			return fmt.Errorf("decode discover cell: %w", err)
		}
		if encoded := cell["video_data"]; len(encoded) > 0 {
			if err := v103RequireObjectListLimit(encoded, maxCatalogAuxiliaryItems, "discover video_data"); err != nil {
				return err
			}
			videos, err := v103ObjectList(encoded)
			if err != nil {
				return fmt.Errorf("decode discover video_data: %w", err)
			}
			for _, video := range videos {
				if err := v103AppendDiscoverVideo(video, out); err != nil {
					return err
				}
			}
		}
		if encoded := cell["video_detail"]; len(encoded) > 0 {
			var detail struct {
				Cards json.RawMessage `json:"video_detail_list"`
			}
			if err := json.Unmarshal(encoded, &detail); err != nil {
				return fmt.Errorf("decode discover cell video detail: %w", err)
			}
			if err := v103RequireObjectListLimit(detail.Cards, maxCatalogAuxiliaryItems, "discover cell video cards"); err != nil {
				return err
			}
			cards, err := v103ObjectList(detail.Cards)
			if err != nil {
				return fmt.Errorf("decode discover cell video cards: %w", err)
			}
			for _, card := range cards {
				if err := v103AppendDiscoverCard(card, out); err != nil {
					return err
				}
			}
		}
		if encoded := cell["book_data"]; len(encoded) > 0 {
			if err := v103RequireObjectListLimit(encoded, maxCatalogAuxiliaryItems, "discover book_data"); err != nil {
				return err
			}
			books, err := v103ObjectList(encoded)
			if err != nil {
				return fmt.Errorf("decode discover book_data: %w", err)
			}
			for _, book := range books {
				if err := v103AppendDiscoverBook(book, out); err != nil {
					return err
				}
			}
		}
		if nested := cell["cell_data"]; len(nested) > 0 {
			if err := v103RequireObjectListLimit(nested, maxCatalogAuxiliaryItems, "discover nested cell_data"); err != nil {
				return err
			}
			if err := v103ParseDiscoverCellsDepth(nested, out, depth+1, nodes); err != nil {
				return err
			}
		}
		if len(*out) > maxCatalogDiscoverItems {
			return errors.New("discover response exceeds its item limit")
		}
	}
	return nil
}

func v103AppendDiscoverVideo(raw json.RawMessage, out *[]CatalogItem) error {
	var video struct {
		ID           json.RawMessage `json:"series_id"`
		IDString     json.RawMessage `json:"series_id_str"`
		Title        string          `json:"title"`
		Cover        string          `json:"cover"`
		EpisodeCount json.RawMessage `json:"episode_cnt"`
		Detail       struct {
			Title        string          `json:"series_title"`
			Intro        string          `json:"series_intro"`
			Cover        string          `json:"series_cover"`
			EpisodeCount json.RawMessage `json:"episode_cnt"`
			VideoList    json.RawMessage `json:"video_list"`
			Cards        json.RawMessage `json:"video_detail_list"`
		} `json:"video_detail"`
	}
	if err := json.Unmarshal(raw, &video); err != nil {
		return fmt.Errorf("decode discover video: %w", err)
	}
	if err := v103RequireJSONArrayLimit(video.Detail.VideoList, maxCatalogSeriesEpisodes, "discover video list"); err != nil {
		return err
	}
	if err := v103RequireJSONArrayLimit(video.Detail.Cards, maxCatalogAuxiliaryItems, "discover video detail cards"); err != nil {
		return err
	}
	videoList, err := v103ObjectList(video.Detail.VideoList)
	if err != nil {
		return fmt.Errorf("decode discover video list: %w", err)
	}
	cards, err := v103ObjectList(video.Detail.Cards)
	if err != nil {
		return fmt.Errorf("decode discover video detail cards: %w", err)
	}
	id, err := v103FirstWireString(video.IDString, video.ID)
	if err != nil {
		return fmt.Errorf("decode discover series ID: %w", err)
	}
	title := strings.TrimSpace(video.Detail.Title)
	if title == "" {
		title = strings.TrimSpace(video.Title)
	}
	cover := video.Detail.Cover
	if cover == "" {
		cover = video.Cover
	}
	count, err := v103DiscoverWireInt(video.Detail.EpisodeCount)
	if err != nil || count == 0 {
		count = len(videoList)
	}
	if count == 0 {
		count, _ = v103DiscoverWireInt(video.EpisodeCount)
	}
	intro := strings.TrimSpace(video.Detail.Intro)
	if id != "" && title != "" {
		*out = append(*out, CatalogItem{ID: id, Title: title, Description: intro, CoverURL: cover, EpisodeCount: count})
	}
	for _, card := range cards {
		if err := v103AppendDiscoverCard(card, out); err != nil {
			return err
		}
	}
	return nil
}

func v103AppendDiscoverCard(raw json.RawMessage, out *[]CatalogItem) error {
	var card struct {
		ID           json.RawMessage `json:"series_id"`
		IDString     json.RawMessage `json:"series_id_str"`
		Title        string          `json:"series_title"`
		Intro        string          `json:"series_intro"`
		Cover        string          `json:"series_cover"`
		EpisodeCount json.RawMessage `json:"episode_cnt"`
	}
	if err := json.Unmarshal(raw, &card); err != nil {
		return fmt.Errorf("decode discover card: %w", err)
	}
	cardID, err := v103FirstWireString(card.IDString, card.ID)
	if err != nil {
		return fmt.Errorf("decode discover card ID: %w", err)
	}
	if cardID == "" || strings.TrimSpace(card.Title) == "" {
		return nil
	}
	cardCount, err := v103DiscoverWireInt(card.EpisodeCount)
	if err != nil {
		return fmt.Errorf("decode discover card episode count: %w", err)
	}
	*out = append(*out, CatalogItem{ID: cardID, Title: strings.TrimSpace(card.Title), Description: strings.TrimSpace(card.Intro), CoverURL: card.Cover, EpisodeCount: cardCount})
	return nil
}

func v103AppendDiscoverBook(raw json.RawMessage, out *[]CatalogItem) error {
	var book struct {
		ID           json.RawMessage `json:"book_id"`
		Title        string          `json:"book_name"`
		Intro        string          `json:"abstract"`
		Cover        string          `json:"thumb_url"`
		EpisodeCount json.RawMessage `json:"serial_count"`
	}
	if err := json.Unmarshal(raw, &book); err != nil {
		return fmt.Errorf("decode discover book: %w", err)
	}
	id, err := v103WireString(book.ID)
	if err != nil {
		return fmt.Errorf("decode discover book ID: %w", err)
	}
	count, err := v103DiscoverWireInt(book.EpisodeCount)
	if err != nil {
		return fmt.Errorf("decode discover book count: %w", err)
	}
	if id != "" && strings.TrimSpace(book.Title) != "" {
		*out = append(*out, CatalogItem{ID: id, Title: strings.TrimSpace(book.Title), Description: strings.TrimSpace(book.Intro), CoverURL: book.Cover, EpisodeCount: count})
	}
	return nil
}
