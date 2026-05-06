package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// PeriodNaturePriceListRequest holds parameters for the periodNaturePriceList endpoint (boardno=5).
// See docs/kamis/endpoints/period_nature_price_list.md.
type PeriodNaturePriceListRequest struct {
	StartDay         string // p_startday (note: KAMIS sample URL has typo p_strartday)
	EndDay           string // p_endday
	Regday           string // regday (alias for end date per docs)
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// PeriodNaturePriceListResponse holds fields from the periodNaturePriceList response.
// Item contains the list of market price records.
type PeriodNaturePriceListResponse struct {
	Condition         string          `json:"condition"`
	Price             string          `json:"price"` // API response message, not a price value
	Item              json.RawMessage `json:"item"`
	Seqnum            string          `json:"seqnum"`
	CountyName        string          `json:"countyname"`
	CountyName1       string          `json:"countyname1"`
	MarketName        string          `json:"marketname"`
	Unit              string          `json:"unit"`
	Regday            string          `json:"regday"`
	GroupFirstYN      string          `json:"group_first_yn"`
	GroupLastYN       string          `json:"group_last_yn"`
	CountyNameRowspan string          `json:"countyname_rowspan"`
	CountyNameFirstYN string          `json:"countyname_first_yn"`
	MarketNameRowspan string          `json:"marketname_rowspan"`
	MarketNameFirstYN string          `json:"marketname_first_yn"`
}

// PeriodNaturePriceList calls the KAMIS endpoint periodNaturePriceList (boardno=5).
// See docs/kamis/endpoints/period_nature_price_list.md.
func (c *Client) PeriodNaturePriceList(ctx context.Context, req PeriodNaturePriceListRequest) (*PeriodNaturePriceListResponse, error) {
	q := url.Values{}
	if req.StartDay != "" {
		q.Set("p_startday", req.StartDay)
	}
	if req.EndDay != "" {
		q.Set("p_endday", req.EndDay)
	}
	if req.Regday != "" {
		q.Set("regday", req.Regday)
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

	var resp PeriodNaturePriceListResponse
	if err := c.do(ctx, "periodNaturePriceList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: periodNaturePriceList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
