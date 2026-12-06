package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	maxCatalogRankOffset = 100000
	maxCatalogRankItems  = 100
)

// CatalogRankGroup identifies a classic ranking algorithm exposed by the
// bookmall ranking tab (for example 推荐榜 or 高分榜).
type CatalogRankGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CatalogRankItem is one normalized book ranking row.
type CatalogRankItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	CoverURL  string `json:"cover_url,omitempty"`
	Rank      int    `json:"rank,omitempty"`
	RankScore string `json:"rank_score,omitempty"`
}

// CatalogRankPage contains one classic book ranking page. Use NextOffset with
// the same CellID to request the next page when HasMore is true.
type CatalogRankPage struct {
	Items      []CatalogRankItem `json:"items"`
	HasMore    bool              `json:"has_more"`
	NextOffset int               `json:"next_offset,omitempty"`
}

// CatalogRankRowsOptions identifies a ranking cell and its zero-based offset.
// Empty CellID selects the observed default classic 推荐榜 cell.
type CatalogRankRowsOptions struct {
	CellID string
	Offset int
}

// CatalogRankingProtocol owns the classic ranking wire shape; Core owns
// device lifecycle, signing, transport budgets and bounded response reads.
type CatalogRankingProtocol interface {
	BuildRankGroupsRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
	ParseRankGroupsResponse(statusCode int, body []byte) ([]CatalogRankGroup, error)
	BuildRankRowsRequest(profile DeviceProfile, cellID string, offset int, now time.Time) (*http.Request, error)
	ParseRankRowsResponse(statusCode int, body []byte, offset int) (CatalogRankPage, error)
}

// GetCatalogRankGroups returns the classic ranking tabs available in bookmall.
func (c *Client) GetCatalogRankGroups(ctx context.Context) ([]CatalogRankGroup, error) {
	const operation = "catalog.rank_groups"
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	if c.catalogRankingProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, operation, nil)
	}

	var groups []CatalogRankGroup
	err := c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, err := c.catalogRankingProtocol.BuildRankGroupsRequest(profile, c.clock())
		if err != nil {
			return newCoreError(CodeProtocol, operation+".build", err)
		}
		body, err := c.executeSignedCatalogGET(budgeted, operation, request, profile)
		if err != nil {
			return err
		}
		groups, err = c.catalogRankingProtocol.ParseRankGroupsResponse(http.StatusOK, body)
		if err != nil {
			return newCoreError(CodeProtocol, operation+".parse", err)
		}
		if len(groups) == 0 {
			return newCoreError(CodeContentUnavailable, operation, errors.New("ranking groups are empty"))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// GetCatalogRankRows loads one page from the classic book ranking cell.
func (c *Client) GetCatalogRankRows(ctx context.Context, options CatalogRankRowsOptions) (CatalogRankPage, error) {
	const operation = "catalog.rank_rows"
	if c == nil || ctx == nil {
		return CatalogRankPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	if c.catalogRankingProtocol == nil {
		return CatalogRankPage{}, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	if c.signer == nil {
		return CatalogRankPage{}, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	if options.Offset < 0 || options.Offset > maxCatalogRankOffset {
		return CatalogRankPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("ranking offset is outside its allowed range"))
	}
	if len(options.CellID) > 64 || hasControlChars(options.CellID) ||
		(options.CellID != "" && strings.TrimSpace(options.CellID) != options.CellID) {
		return CatalogRankPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("ranking cell ID is invalid"))
	}

	var result CatalogRankPage
	err := c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, err := c.catalogRankingProtocol.BuildRankRowsRequest(profile, options.CellID, options.Offset, c.clock())
		if err != nil {
			return newCoreError(CodeProtocol, operation+".build", err)
		}
		body, err := c.executeSignedCatalogGET(budgeted, operation, request, profile)
		if err != nil {
			return err
		}
		result, err = c.catalogRankingProtocol.ParseRankRowsResponse(http.StatusOK, body, options.Offset)
		if err != nil {
			return newCoreError(CodeProtocol, operation+".parse", err)
		}
		if len(result.Items) == 0 && options.Offset == 0 {
			return newCoreError(CodeContentUnavailable, operation, errors.New("ranking rows are empty"))
		}
		return nil
	})
	if err != nil {
		return CatalogRankPage{}, err
	}
	return result, nil
}

// executeSignedCatalogGET shares Core's validation, signer, request-budget,
// redirect and bounded-body policy for read-only catalog surfaces.
func (c *Client) executeSignedCatalogGET(ctx context.Context, operation string, request *http.Request, profile DeviceProfile) ([]byte, error) {
	defer closeRequestBody(request)
	if err := validateBuiltRequest(request, http.MethodGet); err != nil {
		return nil, newCoreError(CodeProtocol, operation+".build", err)
	}
	signed, err := c.signRequest(ctx, request, profile)
	if err != nil {
		return nil, err
	}
	response, err := c.doWithPolicy(ctx, signed, requestPolicy{signed: true})
	if err != nil {
		return nil, err
	}
	body, err := readAndCloseResponse(response)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, newCoreError(CodeHTTPStatus, operation, fmt.Errorf("catalog request returned HTTP %d", response.StatusCode))
	}
	return body, nil
}
