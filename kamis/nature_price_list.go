package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// NaturePriceListRequest holds parameters for the NaturePriceList endpoint (boardno=11).
// See docs/kamis/endpoints/nature_price_list.md.
type NaturePriceListRequest struct {
	Regday           string // p_regday
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// NaturePriceListResponse holds fields from the NaturePriceList response.
// Item contains the list of market price records.
type NaturePriceListResponse struct {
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

// NaturePriceList calls the KAMIS endpoint NaturePriceList (boardno=11).
// See docs/kamis/endpoints/nature_price_list.md.
func (c *Client) NaturePriceList(ctx context.Context, req NaturePriceListRequest) (*NaturePriceListResponse, error) {
	q := url.Values{}
	if req.Regday != "" {
		q.Set("p_regday", req.Regday)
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

	var resp NaturePriceListResponse
	if err := c.do(ctx, "NaturePriceList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: NaturePriceList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
