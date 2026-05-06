package kamis

import (
	"context"
	"fmt"
	"net/url"
)

// PeriodWholesaleProductListRequest holds parameters for the periodWholesaleProductList endpoint (boardno=16).
// See docs/kamis/endpoints/period_wholesale_product_list.md.
// Maximum query window is 1 year.
type PeriodWholesaleProductListRequest struct {
	StartDay         string // p_startday
	EndDay           string // p_endday
	CountryCode      string // p_countrycode
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// PeriodWholesaleProductListResponse holds fields from the periodWholesaleProductList response.
type PeriodWholesaleProductListResponse struct {
	Condition  string `json:"condition"`
	Data       string `json:"data"`
	ItemName   string `json:"itemname"`
	KindName   string `json:"kindname"`
	CountyName string `json:"countyname"`
	MarketName string `json:"marketname"`
	YYYY       string `json:"yyyy"`
	Regday     string `json:"regday"`
	Price      string `json:"price"`
}

// PeriodWholesaleProductList calls the KAMIS endpoint periodWholesaleProductList (boardno=16).
// See docs/kamis/endpoints/period_wholesale_product_list.md.
func (c *Client) PeriodWholesaleProductList(ctx context.Context, req PeriodWholesaleProductListRequest) (*PeriodWholesaleProductListResponse, error) {
	q := url.Values{}
	if req.StartDay != "" {
		q.Set("p_startday", req.StartDay)
	}
	if req.EndDay != "" {
		q.Set("p_endday", req.EndDay)
	}
	if req.CountryCode != "" {
		q.Set("p_countrycode", req.CountryCode)
	}
	if req.ItemCategoryCode != "" {
		q.Set("p_itemcategorycode", req.ItemCategoryCode)
	}
	if req.ItemCode != "" {
		q.Set("p_itemcode", req.ItemCode)
	}
	if req.KindCode != "" {
		q.Set("p_kindcode", req.KindCode)
	}
	if req.ProductRankCode != "" {
		q.Set("p_productrankcode", req.ProductRankCode)
	}
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp PeriodWholesaleProductListResponse
	if err := c.do(ctx, "periodWholesaleProductList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: periodWholesaleProductList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
