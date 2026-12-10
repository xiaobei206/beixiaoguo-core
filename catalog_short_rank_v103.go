package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	maxShortRankTotalNestedSelectors = maxShortRankSelectors * maxShortRankSelectors
	maxShortRankTotalActorSubtitles  = maxShortRankItems * maxShortRankItems
)

// ParseShortRankResponse parses selector metadata and either work or actor rows
// from the v1.0.3 cell/change response. Numeric identifiers may be strings or
// JSON numbers, matching the legacy wire format.
func (p V103CatalogProtocol) ParseShortRankResponse(statusCode int, body []byte) (CatalogShortRankResponse, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogShortRankResponse{}, fmt.Errorf("unexpected short-rank HTTP status %d", statusCode)
	}
	if err := preflightShortRankCollections(body); err != nil {
		return CatalogShortRankResponse{}, err
	}
	type selectorItem struct {
		Name     string          `json:"show_name"`
		ID       json.RawMessage `json:"selector_item_id"`
		Selected bool            `json:"is_selected"`
		Sub      struct {
			Outer struct {
				Items []selectorItem `json:"items"`
			} `json:"outer_row"`
		} `json:"sub_cell_selector"`
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			NextOffset int             `json:"next_offset"`
			HasMore    bool            `json:"has_more"`
			Session    json.RawMessage `json:"session_id"`
			Version    json.RawMessage `json:"rank_version"`
			CellView   struct {
				Selector struct {
					Outer struct {
						Items []selectorItem `json:"items"`
					} `json:"outer_row"`
				} `json:"cell_selector"`
				Cells []struct {
					Videos []struct {
						ID    json.RawMessage `json:"series_id"`
						Title string          `json:"title"`
						Cover string          `json:"cover"`
						Count json.RawMessage `json:"episode_cnt"`
						Rank  json.RawMessage `json:"recommend_info"`
						Score struct {
							Text string `json:"RecommendText"`
						} `json:"rec_text_item"`
					} `json:"video_data"`
					Actors []struct {
						User struct {
							Base struct {
								Name    string          `json:"user_name"`
								Avatar  string          `json:"user_avatar"`
								ActorID json.RawMessage `json:"actor_id_str"`
								UserID  json.RawMessage `json:"user_id"`
							} `json:"base_info"`
						} `json:"user_info"`
						Score struct {
							Text string `json:"RecommendText"`
						} `json:"rec_text_item"`
						Intro   string `json:"intro"`
						Details []struct {
							Text string `json:"content"`
						} `json:"sub_title_list"`
						Change *struct {
							Kind   json.RawMessage `json:"rank_change_type"`
							Places json.RawMessage `json:"ChangeNum"`
						} `json:"rank_change_data"`
					} `json:"ugc_user_data"`
				} `json:"cell_data"`
			} `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogShortRankResponse{}, fmt.Errorf("decode short-rank response: %w", err)
	}
	// Enforce the public response bounds before expanding nested wire rows into
	// the returned model. Client-level validation remains a second boundary.
	cellView := envelope.Data.CellView
	if len(cellView.Selector.Outer.Items) > maxShortRankSelectors {
		return CatalogShortRankResponse{}, errors.New("short-rank selector count exceeds its limit")
	}
	if len(cellView.Cells) > maxShortRankItems {
		return CatalogShortRankResponse{}, errors.New("short-rank cell count exceeds its limit")
	}
	rowCount := 0
	for _, cell := range cellView.Cells {
		rowCount += len(cell.Videos) + len(cell.Actors)
		if rowCount > maxShortRankItems {
			return CatalogShortRankResponse{}, errors.New("short-rank item count exceeds its limit")
		}
	}
	code, err := shortRankWireString(envelope.Code)
	if err != nil {
		return CatalogShortRankResponse{}, fmt.Errorf("decode short-rank response code: %w", err)
	}
	if code != "" && code != "0" {
		return CatalogShortRankResponse{}, fmt.Errorf("short-rank service returned code %s", code)
	}
	session, err := shortRankWireString(envelope.Data.Session)
	if err != nil {
		return CatalogShortRankResponse{}, fmt.Errorf("decode short-rank session: %w", err)
	}
	version, err := shortRankWireString(envelope.Data.Version)
	if err != nil {
		return CatalogShortRankResponse{}, fmt.Errorf("decode short-rank version: %w", err)
	}
	response := CatalogShortRankResponse{
		Contents:   []CatalogRankContent{},
		Items:      []CatalogShortRankItem{},
		NextOffset: envelope.Data.NextOffset,
		HasMore:    envelope.Data.HasMore,
		SessionID:  session,
		Version:    version,
	}
	for _, option := range envelope.Data.CellView.Selector.Outer.Items {
		id, err := shortRankWireString(option.ID)
		if err != nil {
			return CatalogShortRankResponse{}, fmt.Errorf("decode content selector ID: %w", err)
		}
		if id == "" {
			continue
		}
		content := CatalogRankContent{ID: id, Name: option.Name, Selected: option.Selected, Boards: []CatalogRankBoard{}}
		for _, board := range option.Sub.Outer.Items {
			boardID, err := shortRankWireString(board.ID)
			if err != nil {
				return CatalogShortRankResponse{}, fmt.Errorf("decode board selector ID: %w", err)
			}
			if boardID != "" {
				content.Boards = append(content.Boards, CatalogRankBoard{ID: boardID, Name: board.Name, Selected: board.Selected})
			}
		}
		response.Contents = append(response.Contents, content)
	}
	for _, cell := range envelope.Data.CellView.Cells {
		for _, video := range cell.Videos {
			id, err := shortRankWireString(video.ID)
			if err != nil {
				return CatalogShortRankResponse{}, fmt.Errorf("decode work series ID: %w", err)
			}
			title := strings.TrimSpace(video.Title)
			if id == "" || title == "" {
				continue
			}
			count, err := shortRankWireInt(video.Count)
			if err != nil || count < 0 || count > 100000 {
				return CatalogShortRankResponse{}, errors.New("short-rank episode count is invalid")
			}
			rank, err := shortRankRecommendRank(video.Rank)
			if err != nil {
				return CatalogShortRankResponse{}, fmt.Errorf("decode short-rank rank: %w", err)
			}
			response.Items = append(response.Items, CatalogShortRankItem{
				Position:     len(response.Items) + 1,
				Rank:         rank,
				SeriesID:     id,
				Title:        title,
				CoverURL:     video.Cover,
				EpisodeCount: count,
				Score:        video.Score.Text,
				Promoted:     video.Score.Text == "平台推荐",
			})
		}
		for _, actor := range cell.Actors {
			actorID, err := shortRankWireString(actor.User.Base.ActorID)
			if err != nil {
				return CatalogShortRankResponse{}, fmt.Errorf("decode actor ID: %w", err)
			}
			userID, err := shortRankWireString(actor.User.Base.UserID)
			if err != nil {
				return CatalogShortRankResponse{}, fmt.Errorf("decode actor user ID: %w", err)
			}
			if actorID == "" {
				actorID = userID
			}
			name := strings.TrimSpace(actor.User.Base.Name)
			if actorID == "" || name == "" {
				continue
			}
			item := CatalogShortRankItem{
				Position:  len(response.Items) + 1,
				ActorID:   actorID,
				UserID:    userID,
				Actor:     name,
				AvatarURL: actor.User.Base.Avatar,
				Score:     actor.Score.Text,
				Intro:     actor.Intro,
				Details:   []string{},
			}
			for _, detail := range actor.Details {
				if detail.Text != "" {
					item.Details = append(item.Details, detail.Text)
				}
			}
			if actor.Change != nil {
				kind, kindErr := shortRankWireInt(actor.Change.Kind)
				places, placesErr := shortRankWireInt(actor.Change.Places)
				if kindErr != nil || placesErr != nil {
					return CatalogShortRankResponse{}, errors.New("actor rank-change data is invalid")
				}
				item.Change = &CatalogRankChange{Kind: kind, Places: places}
			}
			response.Items = append(response.Items, item)
		}
	}
	return response, nil
}

func preflightShortRankCollections(body []byte) error {
	check := func(raw json.RawMessage, limit int, name string) ([]json.RawMessage, error) {
		if err := v103RequireJSONArrayLimit(raw, limit, "short-rank "+name); err != nil {
			return nil, fmt.Errorf("short-rank %s count exceeds its limit: %w", name, err)
		}
		if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return nil, nil
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(raw, &rows); err != nil {
			return nil, fmt.Errorf("decode short-rank %s: %w", name, err)
		}
		return rows, nil
	}
	var wire struct {
		Data struct {
			CellView struct {
				Selector struct {
					Outer struct {
						Items json.RawMessage `json:"items"`
					} `json:"outer_row"`
				} `json:"cell_selector"`
				Cells json.RawMessage `json:"cell_data"`
			} `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return fmt.Errorf("decode short-rank collection envelope: %w", err)
	}
	selectors, err := check(wire.Data.CellView.Selector.Outer.Items, maxShortRankSelectors, "selectors")
	if err != nil {
		return err
	}
	cells, err := check(wire.Data.CellView.Cells, maxShortRankItems, "cells")
	if err != nil {
		return err
	}
	nestedSelectorCount := 0
	for _, rawSelector := range selectors {
		var selector struct {
			Sub struct {
				Outer struct {
					Items json.RawMessage `json:"items"`
				} `json:"outer_row"`
			} `json:"sub_cell_selector"`
		}
		if err := json.Unmarshal(rawSelector, &selector); err != nil {
			return fmt.Errorf("decode short-rank selector: %w", err)
		}
		boards, err := check(selector.Sub.Outer.Items, maxShortRankSelectors, "nested selectors")
		if err != nil {
			return err
		}
		nestedSelectorCount += len(boards)
		if nestedSelectorCount > maxShortRankTotalNestedSelectors {
			return errors.New("short-rank aggregate nested selector count exceeds its limit")
		}
	}
	rowCount := 0
	subtitleRowCount := 0
	for _, rawCell := range cells {
		var cell struct {
			Videos json.RawMessage `json:"video_data"`
			Actors json.RawMessage `json:"ugc_user_data"`
		}
		if err := json.Unmarshal(rawCell, &cell); err != nil {
			return fmt.Errorf("decode short-rank cell: %w", err)
		}
		videos, err := check(cell.Videos, maxShortRankItems, "video rows")
		if err != nil {
			return err
		}
		actors, err := check(cell.Actors, maxShortRankItems, "actor rows")
		if err != nil {
			return err
		}
		rowCount += len(videos) + len(actors)
		if rowCount > maxShortRankItems {
			return errors.New("short-rank item count exceeds its limit")
		}
		for _, rawActor := range actors {
			var actor struct {
				Details json.RawMessage `json:"sub_title_list"`
			}
			if err := json.Unmarshal(rawActor, &actor); err != nil {
				return fmt.Errorf("decode short-rank actor: %w", err)
			}
			details, err := check(actor.Details, maxShortRankItems, "actor subtitle rows")
			if err != nil {
				return err
			}
			subtitleRowCount += len(details)
			if subtitleRowCount > maxShortRankTotalActorSubtitles {
				return errors.New("short-rank aggregate actor subtitle count exceeds its limit")
			}
		}
	}
	return nil
}

func shortRankWireString(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return strings.TrimSpace(value), nil
	}
	text := string(raw)
	if text != "" && (text[0] == '-' || (text[0] >= '0' && text[0] <= '9')) {
		return text, nil
	}
	return "", errors.New("expected a string or numeric scalar")
}

func shortRankWireInt(raw json.RawMessage) (int, error) {
	value, err := shortRankWireString(raw)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}

func shortRankRecommendRank(raw json.RawMessage) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	var encoded string
	if json.Unmarshal(raw, &encoded) == nil {
		raw = []byte(encoded)
	}
	var info struct {
		Rank json.RawMessage `json:"rank"`
	}
	if err := json.Unmarshal(raw, &info); err != nil {
		return 0, err
	}
	return shortRankWireInt(info.Rank)
}
