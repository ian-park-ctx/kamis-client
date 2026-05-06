package kamis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// DailyPriceByCategoryListRequest represents KAMIS “dailyPriceByCategoryList” query inputs.
type DailyPriceByCategoryListRequest struct {
	// PProductClsCode corresponds to p_product_cls_code (01: retail, 02: wholesale).
	ProductClsCode string

	// PItemCategoryCode corresponds to p_item_category_code.
	ItemCategoryCode string

	// PCountryCode corresponds to p_country_code.
	// The docs list separate valid code sets for retail vs wholesale.
	CountryCode string

	// Regday corresponds to p_regday (yyyy-mm-dd). Optional (server default: recent survey date).
	Regday string

	// ConvertKgYN corresponds to p_convert_kg_yn (Y or N). Optional (default: N).
	ConvertKgYN string
}

// DailyPriceByCategoryListResponse represents KAMIS response fields (subset as documented).
type DailyPriceByCategoryListResponse struct {
	Condition string `json:"condition"`
	Data      string `json:"data"`

	ItemName string `json:"item_name"`
	ItemCode string `json:"itemcode"`

	KindName string `json:"kind_name"`
	KindCode string `json:"kindcode"`

	Rank string `json:"rank"`
	Unit string `json:"unit"`

	Day1 string `json:"day1"`
	Dpr1 string `json:"dpr1"`
	Day2 string `json:"day2"`
	Dpr2 string `json:"dpr2"`
	Day3 string `json:"day3"`
	Dpr3 string `json:"dpr3"`
	Day4 string `json:"day4"`
	Dpr4 string `json:"dpr4"`
	Day5 string `json:"day5"`
	Dpr5 string `json:"dpr5"`
	Day6 string `json:"day6"`
	Dpr6 string `json:"dpr6"`
	Day7 string `json:"day7"`
	Dpr7 string `json:"dpr7"`
}

// DailyPriceByCategoryList calls the KAMIS endpoint dailyPriceByCategoryList.
//
// Normalized endpoint documentation:
// - `docs/kamis/endpoints/daily_price_by_category_list.md`
func (c *Client) DailyPriceByCategoryList(ctx context.Context, req DailyPriceByCategoryListRequest) (*DailyPriceByCategoryListResponse, error) {
	if strings.TrimSpace(req.ProductClsCode) == "" {
		return nil, errors.New("kamis: ProductClsCode is required (p_product_cls_code)")
	}
	if strings.TrimSpace(req.ItemCategoryCode) == "" {
		return nil, errors.New("kamis: ItemCategoryCode is required (p_item_category_code)")
	}

	q := url.Values{}
	q.Set("p_product_cls_code", req.ProductClsCode)
	q.Set("p_item_category_code", req.ItemCategoryCode)
	if strings.TrimSpace(req.CountryCode) != "" {
		q.Set("p_country_code", req.CountryCode)
	}
	if strings.TrimSpace(req.Regday) != "" {
		q.Set("p_regday", req.Regday)
	}
	if strings.TrimSpace(req.ConvertKgYN) != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp DailyPriceByCategoryListResponse
	if err := c.do(ctx, "dailyPriceByCategoryList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: dailyPriceByCategoryList: %w", err)
	}

	if apiErr := apiErrorFromData(resp.Data); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}

