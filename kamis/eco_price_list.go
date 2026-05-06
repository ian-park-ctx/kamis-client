package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// EcoPriceListRequest holds parameters for the EcoPriceList endpoint (boardno=13).
// See docs/kamis/endpoints/eco_price_list.md.
type EcoPriceListRequest struct {
	Regday           string // p_regday
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// EcoPriceListResponse holds fields from the EcoPriceList response.
// Item contains the list of market price records.
type EcoPriceListResponse struct {
	Condition  string          `json:"condition"`
	Data       string          `json:"data"`
	Item       json.RawMessage `json:"item"`
	Seqnum     string          `json:"seqnum"`
	CountyName string          `json:"countyname"`
	MarketName string          `json:"marketname"`
	Unit       string          `json:"unit"`
	Regday     string          `json:"regday"`
	Price      string          `json:"price"`
}

// EcoPriceList calls the KAMIS endpoint EcoPriceList (boardno=13).
// See docs/kamis/endpoints/eco_price_list.md.
func (c *Client) EcoPriceList(ctx context.Context, req EcoPriceListRequest) (*EcoPriceListResponse, error) {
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

	var resp EcoPriceListResponse
	if err := c.do(ctx, "EcoPriceList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: EcoPriceList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
