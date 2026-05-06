package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// PeriodEcoPriceListRequest holds parameters for the periodEcoPriceList endpoint (boardno=12).
// See docs/kamis/endpoints/period_eco_price_list.md.
type PeriodEcoPriceListRequest struct {
	StartDay         string // p_startday
	EndDay           string // p_endday
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// PeriodEcoPriceListResponse holds fields from the periodEcoPriceList response.
// Item contains the list of market price records.
type PeriodEcoPriceListResponse struct {
	Condition  string          `json:"condition"`
	Data       string          `json:"data"`
	Item       json.RawMessage `json:"item"`
	CountyName string          `json:"countyname"`
	MarketName string          `json:"marketname"`
	Unit       string          `json:"unit"`
	Regday     string          `json:"regday"`
	Price      string          `json:"price"`
}

// PeriodEcoPriceList calls the KAMIS endpoint periodEcoPriceList (boardno=12).
// See docs/kamis/endpoints/period_eco_price_list.md.
func (c *Client) PeriodEcoPriceList(ctx context.Context, req PeriodEcoPriceListRequest) (*PeriodEcoPriceListResponse, error) {
	q := url.Values{}
	if req.StartDay != "" {
		q.Set("p_startday", req.StartDay)
	}
	if req.EndDay != "" {
		q.Set("p_endday", req.EndDay)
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

	var resp PeriodEcoPriceListResponse
	if err := c.do(ctx, "periodEcoPriceList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: periodEcoPriceList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
