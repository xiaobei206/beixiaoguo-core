package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	v103PersonProfilePath        = "/reading/user/profile/get/v1/"
	v103PersonWorksPathPrefix    = "/novel/commentapi/user/profile/"
	v103PersonWorksPathSuffix    = "/v1"
	maxCatalogPersonSubTabsTotal = 100
)

var _ PersonProtocol = V103CatalogProtocol{}

func (p V103CatalogProtocol) BuildPersonProfileRequest(profile DeviceProfile, userID string, now time.Time) (*http.Request, error) {
	if !validCatalogPersonID(userID) || now.IsZero() {
		return nil, errors.New("person profile user ID or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs, [2]string{"user_id", userID}, [2]string{"user_is_login", "0"})
	u, err := p.buildURL(v103PersonProfilePath, pairs, now)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if err := p.applyHeaders(req, profile, now, nil); err != nil {
		return nil, err
	}
	return req, nil
}

func (p V103CatalogProtocol) ParsePersonProfileResponse(status int, body []byte) (CatalogPerson, error) {
	if status < 200 || status >= 300 {
		return CatalogPerson{}, fmt.Errorf("unexpected person-profile HTTP status %d", status)
	}
	var env struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			User struct {
				ID   json.RawMessage `json:"user_id"`
				Base struct {
					Name   string `json:"user_name"`
					Desc   string `json:"description"`
					Avatar string `json:"user_avatar"`
				} `json:"base_info"`
				Tag struct {
					Titles json.RawMessage `json:"sub_title_list"`
				} `json:"user_tag"`
				Rel struct {
					Fans  json.RawMessage `json:"fans_num"`
					Likes json.RawMessage `json:"recv_digged_count"`
				} `json:"user_relation"`
				Expand struct {
					Labels json.RawMessage `json:"sub_title_list"`
				} `json:"user_expand"`
			} `json:"ugc_user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return CatalogPerson{}, fmt.Errorf("decode person profile: %w", err)
	}
	code, err := v103WireString(env.Code)
	if err != nil {
		return CatalogPerson{}, err
	}
	if code != "" && code != "0" {
		return CatalogPerson{}, fmt.Errorf("person profile returned service code %s", code)
	}
	if err := v103RequireJSONArrayLimit(env.Data.User.Tag.Titles, maxCatalogAuxiliaryItems, "person tags"); err != nil {
		return CatalogPerson{}, err
	}
	if err := v103RequireJSONArrayLimit(env.Data.User.Expand.Labels, maxCatalogAuxiliaryItems, "person labels"); err != nil {
		return CatalogPerson{}, err
	}
	var titles, labels []struct {
		Text string `json:"text"`
	}
	if len(env.Data.User.Tag.Titles) > 0 && string(env.Data.User.Tag.Titles) != "null" {
		if err := json.Unmarshal(env.Data.User.Tag.Titles, &titles); err != nil {
			return CatalogPerson{}, fmt.Errorf("decode person tags: %w", err)
		}
	}
	if len(env.Data.User.Expand.Labels) > 0 && string(env.Data.User.Expand.Labels) != "null" {
		if err := json.Unmarshal(env.Data.User.Expand.Labels, &labels); err != nil {
			return CatalogPerson{}, fmt.Errorf("decode person labels: %w", err)
		}
	}
	id, err := v103WireString(env.Data.User.ID)
	if err != nil {
		return CatalogPerson{}, err
	}
	fans, err := v103PersonInt64(env.Data.User.Rel.Fans)
	if err != nil {
		return CatalogPerson{}, err
	}
	likes, err := v103PersonInt64(env.Data.User.Rel.Likes)
	if err != nil {
		return CatalogPerson{}, err
	}
	person := CatalogPerson{UserID: id, Name: strings.TrimSpace(env.Data.User.Base.Name), Description: env.Data.User.Base.Desc,
		AvatarURL: env.Data.User.Base.Avatar, Followers: fans, Likes: likes, Tags: []string{}, Labels: []string{}}
	for _, x := range titles {
		if strings.TrimSpace(x.Text) != "" {
			person.Tags = append(person.Tags, strings.TrimSpace(x.Text))
		}
	}
	for _, x := range labels {
		if strings.TrimSpace(x.Text) != "" {
			person.Labels = append(person.Labels, strings.TrimSpace(x.Text))
		}
	}
	return person, nil
}

func (p V103CatalogProtocol) BuildPersonWorksTabsRequest(profile DeviceProfile, userID string, now time.Time) (*http.Request, error) {
	if !validCatalogPersonID(userID) || now.IsZero() {
		return nil, errors.New("person-works tabs user ID or timestamp is invalid")
	}
	body, err := json.Marshal(map[string]any{"aid": 8662, "comment_source": 1506, "extra_param": map[string]string{"enter_source": "12"},
		"locate_album_id": "", "sort": "time_desc", "target_user_id": userID})
	if err != nil {
		return nil, err
	}
	return p.buildPersonWorksPOST(profile, userID, body, now)
}

func (p V103CatalogProtocol) ParsePersonWorksTabsResponse(status int, body []byte) (CatalogPersonWorksTab, bool, error) {
	if status < 200 || status >= 300 {
		return CatalogPersonWorksTab{}, false, fmt.Errorf("unexpected person-works-tabs HTTP status %d", status)
	}
	type tabEntry struct {
		Name string          `json:"name"`
		Type json.RawMessage `json:"tab_type"`
		Subs json.RawMessage `json:"sub_tabs"`
	}
	var env struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Tabs      json.RawMessage `json:"tabs"`
			Highlight json.RawMessage `json:"hightlight"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return CatalogPersonWorksTab{}, false, fmt.Errorf("decode person-works tabs: %w", err)
	}
	code, err := v103WireString(env.Code)
	if err != nil {
		return CatalogPersonWorksTab{}, false, err
	}
	if code != "" && code != "0" {
		return CatalogPersonWorksTab{}, false, fmt.Errorf("person-works tabs returned service code %s", code)
	}
	if err := v103RequireJSONArrayLimit(env.Data.Tabs, maxCatalogAuxiliaryItems, "person-works tabs"); err != nil {
		return CatalogPersonWorksTab{}, false, err
	}
	var tabs []tabEntry
	if len(env.Data.Tabs) > 0 && string(env.Data.Tabs) != "null" {
		if err := json.Unmarshal(env.Data.Tabs, &tabs); err != nil {
			return CatalogPersonWorksTab{}, false, fmt.Errorf("decode person-works tab entries: %w", err)
		}
	}
	if len(tabs) == 0 && len(env.Data.Highlight) > 0 && string(env.Data.Highlight) != "null" {
		var highlight tabEntry
		if err := json.Unmarshal(env.Data.Highlight, &highlight); err != nil {
			return CatalogPersonWorksTab{}, false, fmt.Errorf("decode person-works highlight: %w", err)
		}
		tabs = []tabEntry{highlight}
	}
	decodedSubs := make([][]struct {
		Name string          `json:"name"`
		Type json.RawMessage `json:"tab_type"`
	}, len(tabs))
	rawSubs := make([][]json.RawMessage, len(tabs))
	totalSubTabs := 0
	for i := range tabs {
		if err := v103RequireJSONArrayLimit(tabs[i].Subs, maxCatalogAuxiliaryItems, "person-works sub-tabs"); err != nil {
			return CatalogPersonWorksTab{}, false, err
		}
		if len(tabs[i].Subs) == 0 || string(tabs[i].Subs) == "null" {
			continue
		}
		if err := json.Unmarshal(tabs[i].Subs, &rawSubs[i]); err != nil {
			return CatalogPersonWorksTab{}, false, fmt.Errorf("decode person-works sub-tab entries: %w", err)
		}
		totalSubTabs += len(rawSubs[i])
		if totalSubTabs > maxCatalogPersonSubTabsTotal {
			return CatalogPersonWorksTab{}, false, fmt.Errorf("person-works sub-tab count exceeds total limit %d", maxCatalogPersonSubTabsTotal)
		}
	}
	for i := range rawSubs {
		if len(rawSubs[i]) == 0 {
			continue
		}
		if err := json.Unmarshal(tabs[i].Subs, &decodedSubs[i]); err != nil {
			return CatalogPersonWorksTab{}, false, fmt.Errorf("decode person-works sub-tabs: %w", err)
		}
	}
	for i, parent := range tabs {
		parentID, parentErr := v103PersonTabNumber(parent.Type)
		if parentErr != nil {
			continue
		}
		for _, child := range decodedSubs[i] {
			if child.Name == "剧作" {
				subID, e := v103PersonTabNumber(child.Type)
				if e == nil {
					return CatalogPersonWorksTab{Tab: parentID, Sub: subID}, true, nil
				}
			}
		}
	}
	for i, parent := range tabs {
		if parent.Name != "剧作" || len(decodedSubs[i]) == 0 {
			continue
		}
		parentID, e := v103PersonTabNumber(parent.Type)
		if e != nil {
			continue
		}
		selected := decodedSubs[i][0]
		for _, child := range decodedSubs[i] {
			if child.Name == "全部" {
				selected = child
				break
			}
		}
		subID, e := v103PersonTabNumber(selected.Type)
		if e == nil {
			return CatalogPersonWorksTab{Tab: parentID, Sub: subID}, true, nil
		}
	}
	return CatalogPersonWorksTab{}, false, nil
}

func (p V103CatalogProtocol) BuildPersonWorksRequest(profile DeviceProfile, userID, cursor string, tab CatalogPersonWorksTab, now time.Time) (*http.Request, error) {
	if !validCatalogPersonID(userID) || len(cursor) > maxCatalogPersonNextCursorBytes || hasControlChars(cursor) || !validCatalogPersonWorksTab(tab) || now.IsZero() {
		return nil, errors.New("person-works request paging state is invalid")
	}
	body, err := json.Marshal(map[string]any{"comment_source": 1506, "count": 18, "cursor": cursor,
		"extra_param": map[string]string{"is_video_tab_comment": "1"}, "locate_post_id": "", "profile_user_type": 0,
		"sort": "time_desc", "sub_tab_type": tab.Sub, "tab_type": tab.Tab, "target_user_id": userID})
	if err != nil {
		return nil, err
	}
	return p.buildPersonWorksPOST(profile, userID, body, now)
}

func (p V103CatalogProtocol) buildPersonWorksPOST(profile DeviceProfile, userID string, body []byte, now time.Time) (*http.Request, error) {
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	path := v103PersonWorksPathPrefix + userID + v103PersonWorksPathSuffix
	u, err := p.buildURL(path, pairs, now)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := p.applyHeaders(req, profile, now, body); err != nil {
		return nil, err
	}
	return req, nil
}

func (p V103CatalogProtocol) ParsePersonWorksResponse(status int, body []byte) (CatalogPersonWorksResult, error) {
	if status < 200 || status >= 300 {
		return CatalogPersonWorksResult{}, fmt.Errorf("unexpected person-works HTTP status %d", status)
	}
	var env struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			List json.RawMessage `json:"data_list"`
			Info struct {
				Cursor  string `json:"cursor"`
				HasMore bool   `json:"has_more"`
			} `json:"common_list_info"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return CatalogPersonWorksResult{}, fmt.Errorf("decode person works: %w", err)
	}
	code, err := v103WireString(env.Code)
	if err != nil {
		return CatalogPersonWorksResult{}, err
	}
	if code != "" && code != "0" {
		return CatalogPersonWorksResult{}, fmt.Errorf("person works returned service code %s", code)
	}
	if err := v103RequireJSONArrayLimit(env.Data.List, maxCatalogPersonItems, "person works"); err != nil {
		return CatalogPersonWorksResult{}, err
	}
	var rows []json.RawMessage
	if len(env.Data.List) > 0 && string(env.Data.List) != "null" {
		if err := json.Unmarshal(env.Data.List, &rows); err != nil {
			return CatalogPersonWorksResult{}, fmt.Errorf("decode person works rows: %w", err)
		}
	}
	type workRow struct {
		Video *struct {
			ID     json.RawMessage `json:"video_id"`
			Common struct {
				Title string `json:"title"`
				Intro string `json:"intro"`
				Cover string `json:"cover"`
			} `json:"common"`
			Stat struct {
				Hot   json.RawMessage `json:"hot"`
				Plays json.RawMessage `json:"play_cnt"`
			} `json:"stat"`
			Expand struct {
				Count  json.RawMessage `json:"episode_cnt"`
				Titles json.RawMessage `json:"sub_title_list"`
			} `json:"expand"`
		} `json:"video"`
	}
	result := CatalogPersonWorksResult{Items: []CatalogPersonWork{}, HasMore: env.Data.Info.HasMore, NextCursor: env.Data.Info.Cursor}
	for _, encodedRow := range rows {
		var row workRow
		if err := json.Unmarshal(encodedRow, &row); err != nil {
			return CatalogPersonWorksResult{}, fmt.Errorf("decode person work row: %w", err)
		}
		v := row.Video
		if v == nil {
			continue
		}
		id, err := v103WireString(v.ID)
		if err != nil {
			return CatalogPersonWorksResult{}, err
		}
		if id == "" || strings.TrimSpace(v.Common.Title) == "" {
			continue
		}
		episodes, err := v103PersonInt(v.Expand.Count)
		if err != nil {
			return CatalogPersonWorksResult{}, err
		}
		heat, err := v103PersonInt64(v.Stat.Hot)
		if err != nil {
			return CatalogPersonWorksResult{}, err
		}
		plays, err := v103PersonInt64(v.Stat.Plays)
		if err != nil {
			return CatalogPersonWorksResult{}, err
		}
		if err := v103RequireJSONArrayLimit(v.Expand.Titles, maxCatalogAuxiliaryItems, "person work tags"); err != nil {
			return CatalogPersonWorksResult{}, err
		}
		var tags []struct {
			Text string `json:"text"`
		}
		if len(v.Expand.Titles) > 0 && string(v.Expand.Titles) != "null" {
			if err := json.Unmarshal(v.Expand.Titles, &tags); err != nil {
				return CatalogPersonWorksResult{}, fmt.Errorf("decode person work tags: %w", err)
			}
		}
		item := CatalogPersonWork{SeriesID: id, Title: v.Common.Title, Description: v.Common.Intro, CoverURL: v.Common.Cover,
			CoverExpiresAt: catalogNewReleaseURLExpiry(v.Common.Cover), EpisodeCount: episodes, Heat: heat, Plays: plays, Tags: []string{}}
		for _, tag := range tags {
			if strings.TrimSpace(tag.Text) != "" {
				item.Tags = append(item.Tags, strings.TrimSpace(tag.Text))
			}
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func v103PersonTabNumber(raw json.RawMessage) (int, error) {
	s, err := v103WireString(raw)
	if err != nil || s == "" {
		return 0, errors.New("tab type is missing or invalid")
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 1000 {
		return 0, errors.New("tab type is out of range")
	}
	return n, nil
}
func v103PersonInt(raw json.RawMessage) (int, error) {
	s, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 100000 {
		return 0, errors.New("integer value is out of range")
	}
	return n, nil
}
func v103PersonInt64(raw json.RawMessage) (int64, error) {
	s, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New("integer value is out of range")
	}
	return n, nil
}
