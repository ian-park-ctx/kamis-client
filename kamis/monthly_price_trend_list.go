package kamis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// MonthlyPriceTrendListRequest holds parameters for the monthlyPriceTrendList endpoint (boardno=8).
// See docs/kamis/endpoints/monthly_price_trend_list.md.
type MonthlyPriceTrendListRequest struct {
	ProductNo string // p_productno (required; KAMIS docs list as "productno" but sample URL uses p_productno)
	Regday    string // p_regday YYYY-MM-DD
}

// MonthlyPriceTrendListResponse holds fields from the monthlyPriceTrendList response.
type MonthlyPriceTrendListResponse struct {
	Condition string `json:"condition"`
	Price     string `json:"price"` // API response message, not a price value
	Yyyymm    string `json:"yyyymm"`
	Max       string `json:"max"`
	Min       string `json:"min"`
}

// MonthlyPriceTrendList calls the KAMIS endpoint monthlyPriceTrendList (boardno=8).
// See docs/kamis/endpoints/monthly_price_trend_list.md.
func (c *Client) MonthlyPriceTrendList(ctx context.Context, req MonthlyPriceTrendListRequest) (*MonthlyPriceTrendListResponse, error) {
	if strings.TrimSpace(req.ProductNo) == "" {
		return nil, errors.New("kamis: ProductNo is required (p_productno)")
	}

	q := url.Values{}
	q.Set("p_productno", req.ProductNo)
	if req.Regday != "" {
		q.Set("p_regday", req.Regday)
	}

	var resp MonthlyPriceTrendListResponse
	if err := c.do(ctx, "monthlyPriceTrendList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: monthlyPriceTrendList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
