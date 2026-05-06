package kamis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// YearlyPriceTrendListRequest holds parameters for the yearlyPriceTrendList endpoint (boardno=9).
// See docs/kamis/endpoints/yearly_price_trend_list.md.
type YearlyPriceTrendListRequest struct {
	ProductNo string // p_productno (required; KAMIS docs list as "productno" but sample URL uses p_productno)
	Regday    string // p_regday YYYY-MM-DD
}

// YearlyPriceTrendListResponse holds fields from the yearlyPriceTrendList response.
type YearlyPriceTrendListResponse struct {
	Condition string `json:"condition"`
	Price     string `json:"price"` // API response message, not a price value
	YYYY      string `json:"yyyy"`
	Max       string `json:"max"`
	Min       string `json:"min"`
}

// YearlyPriceTrendList calls the KAMIS endpoint yearlyPriceTrendList (boardno=9).
// See docs/kamis/endpoints/yearly_price_trend_list.md.
func (c *Client) YearlyPriceTrendList(ctx context.Context, req YearlyPriceTrendListRequest) (*YearlyPriceTrendListResponse, error) {
	if strings.TrimSpace(req.ProductNo) == "" {
		return nil, errors.New("kamis: ProductNo is required (p_productno)")
	}

	q := url.Values{}
	q.Set("p_productno", req.ProductNo)
	if req.Regday != "" {
		q.Set("p_regday", req.Regday)
	}

	var resp YearlyPriceTrendListResponse
	if err := c.do(ctx, "yearlyPriceTrendList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: yearlyPriceTrendList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
