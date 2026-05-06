package kamis

import (
	"context"
	"fmt"
	"net/url"
)

// DailyCountyListRequest holds parameters for the dailyCountyList endpoint (boardno=10).
// See docs/kamis/endpoints/daily_county_list.md.
type DailyCountyListRequest struct {
	CountyCode string // p_countycode
}

// DailyCountyListResponse holds fields from the dailyCountyList response.
// Note: this endpoint uses "0" for success (not "000").
type DailyCountyListResponse struct {
	Condition      string `json:"condition"`
	Price          string `json:"price"` // API response message, not a price value
	CountyCode     string `json:"county_code"`
	CountyName     string `json:"county_name"`
	ProductClsCode string `json:"product_cls_code"`
	ProductClsName string `json:"product_cls_name"`
	CategoryCode   string `json:"category_code"`
	CategoryName   string `json:"category_name"`
	ProductNo      string `json:"productno"`
	LastestDate    string `json:"lastest_date"`
	ProductName    string `json:"productName"`
	ItemName       string `json:"item_name"`
	Unit           string `json:"unit"`
	Day1           string `json:"day1"`
	Dpr1           string `json:"dpr1"`
	Day2           string `json:"day2"`
	Dpr2           string `json:"dpr2"`
	Day3           string `json:"day3"`
	Dpr3           string `json:"dpr3"`
	Day4           string `json:"day4"`
	Dpr4           string `json:"dpr4"`
	Direction      string `json:"direction"`
	Value          string `json:"value"`
	ResultCode     string `json:"result_code"`
}

// DailyCountyList calls the KAMIS endpoint dailyCountyList (boardno=10).
// See docs/kamis/endpoints/daily_county_list.md.
func (c *Client) DailyCountyList(ctx context.Context, req DailyCountyListRequest) (*DailyCountyListResponse, error) {
	q := url.Values{}
	if req.CountyCode != "" {
		q.Set("p_countycode", req.CountyCode)
	}

	var resp DailyCountyListResponse
	if err := c.do(ctx, "dailyCountyList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: dailyCountyList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
