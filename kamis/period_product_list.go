package kamis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// PeriodProductListRequest holds parameters for the periodProductList endpoint (boardno=2).
// See docs/kamis/endpoints/period_product_list.md.
type PeriodProductListRequest struct {
	StartDay         string // p_startday YYYY-MM-DD (required)
	EndDay           string // p_endday YYYY-MM-DD (required)
	ProductClsCode   string // p_productclscode: "01" retail, "02" wholesale
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// PeriodProductListResponse holds fields from the periodProductList response.
type PeriodProductListResponse struct {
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

// PeriodProductList calls the KAMIS endpoint periodProductList (boardno=2).
// See docs/kamis/endpoints/period_product_list.md.
func (c *Client) PeriodProductList(ctx context.Context, req PeriodProductListRequest) (*PeriodProductListResponse, error) {
	if strings.TrimSpace(req.StartDay) == "" {
		return nil, errors.New("kamis: StartDay is required (p_startday)")
	}
	if strings.TrimSpace(req.EndDay) == "" {
		return nil, errors.New("kamis: EndDay is required (p_endday)")
	}

	q := url.Values{}
	q.Set("p_startday", req.StartDay)
	q.Set("p_endday", req.EndDay)
	if req.ProductClsCode != "" {
		q.Set("p_productclscode", req.ProductClsCode)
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
	if req.CountryCode != "" {
		q.Set("p_countrycode", req.CountryCode)
	}
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp PeriodProductListResponse
	if err := c.do(ctx, "periodProductList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: periodProductList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
