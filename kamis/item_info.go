package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// ItemInfoRequest holds parameters for the ItemInfo endpoint (boardno=14).
// See docs/kamis/endpoints/item_info.md.
type ItemInfoRequest struct {
	ProductClsCode   string // p_productclscode: "01" retail, "02" wholesale
	Regday           string // p_regday YYYY-MM-DD
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
	CountyCode       string // p_countycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// ItemInfoResponse holds fields from the ItemInfo response.
// Note: this endpoint uses "0" for success and "1" for no data (not "000"/"001").
// Item contains the list of county price records.
type ItemInfoResponse struct {
	Condition  string          `json:"condition"`
	Data       string          `json:"data"`
	Item       json.RawMessage `json:"item"`
	CountyName string          `json:"countyname"`
	Unit       string          `json:"unit"`
	Price      string          `json:"price"`
	WeekPrice  string          `json:"weekprice"`
	MonthPrice string          `json:"monthprice"`
	YearPrice  string          `json:"yearprice"`
}

// ItemInfo calls the KAMIS endpoint ItemInfo (boardno=14).
// See docs/kamis/endpoints/item_info.md.
func (c *Client) ItemInfo(ctx context.Context, req ItemInfoRequest) (*ItemInfoResponse, error) {
	q := url.Values{}
	if req.ProductClsCode != "" {
		q.Set("p_productclscode", req.ProductClsCode)
	}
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
	if req.CountyCode != "" {
		q.Set("p_countycode", req.CountyCode)
	}
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp ItemInfoResponse
	if err := c.do(ctx, "ItemInfo", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: ItemInfo: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
