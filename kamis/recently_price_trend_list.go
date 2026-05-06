package kamis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// RecentlyPriceTrendListRequest holds parameters for the recentlyPriceTrendList endpoint (boardno=7).
// See docs/kamis/endpoints/recently_price_trend_list.md.
type RecentlyPriceTrendListRequest struct {
	ProductNo string // p_productno (required)
	Regday    string // p_regday YYYY-MM-DD
}

// RecentlyPriceTrendListResponse holds fields from the recentlyPriceTrendList response.
type RecentlyPriceTrendListResponse struct {
	Condition string `json:"condition"`
	Price     string `json:"price"` // API response message, not a price value
	YYYY      string `json:"yyyy"`
	D40       string `json:"d40"` // date 40 days before reference
	D30       string `json:"d30"`
	D20       string `json:"d20"`
	D10       string `json:"d10"`
	D0        string `json:"d0"` // reference date
	Mx        string `json:"mx"` // max price in range
	Mn        string `json:"mn"` // min price in range
}

// RecentlyPriceTrendList calls the KAMIS endpoint recentlyPriceTrendList (boardno=7).
// See docs/kamis/endpoints/recently_price_trend_list.md.
func (c *Client) RecentlyPriceTrendList(ctx context.Context, req RecentlyPriceTrendListRequest) (*RecentlyPriceTrendListResponse, error) {
	if strings.TrimSpace(req.ProductNo) == "" {
		return nil, errors.New("kamis: ProductNo is required (p_productno)")
	}

	q := url.Values{}
	q.Set("p_productno", req.ProductNo)
	if req.Regday != "" {
		q.Set("p_regday", req.Regday)
	}

	var resp RecentlyPriceTrendListResponse
	if err := c.do(ctx, "recentlyPriceTrendList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: recentlyPriceTrendList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
