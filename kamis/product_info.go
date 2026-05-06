package kamis

import (
	"context"
	"fmt"
	"net/url"
)

// ProductInfoRequest holds parameters for the productInfo endpoint (boardno=15).
// See docs/kamis/endpoints/product_info.md.
type ProductInfoRequest struct {
	StartDay         string // p_startday
	EndDay           string // p_endday
	CountryCode      string // p_countrycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
	ItemCategoryCode string // p_itemcategorycode
	ItemCode         string // p_itemcode
	KindCode         string // p_kindcode
	ProductRankCode  string // p_productrankcode
}

// ProductInfoResponse holds fields from the productInfo response.
type ProductInfoResponse struct {
	Condition                string `json:"condition"`
	Data                     string `json:"data"`
	ItemCategoryCode         string `json:"itemcategorycode"`
	ItemCategoryName         string `json:"itemcategoryname"`
	ItemCode                 string `json:"itemcode"`
	ItemName                 string `json:"itemname"`
	KindCode                 string `json:"kindcode"`
	KindName                 string `json:"kindname"`
	WholesaleUnit            string `json:"wholesale_unit"`
	WholesaleUnitSize        string `json:"wholesale_unitsize"`
	RetailUnit               string `json:"retail_unit"`
	RetailUnitSize           string `json:"retail_unitsize"`
	EcoUnit                  string `json:"eco_unit"`
	EcoUnitSize              string `json:"eco_unitsize"`
	WholeProductRankCode     string `json:"whole_productrankcode"`
	RetailProductRankCode    string `json:"retail_productrankcode"`
	NewNatreuProductRankCode string `json:"new_natreu_productrankcode"`
	Price                    string `json:"price"`
	MarketName               string `json:"marketname"`
	YYYY                     string `json:"yyyy"`
	Regday                   string `json:"regday"`
	CountyName               string `json:"countyname"`
}

// ProductInfo calls the KAMIS endpoint productInfo (boardno=15).
// See docs/kamis/endpoints/product_info.md.
func (c *Client) ProductInfo(ctx context.Context, req ProductInfoRequest) (*ProductInfoResponse, error) {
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
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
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

	var resp ProductInfoResponse
	if err := c.do(ctx, "productInfo", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: productInfo: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
