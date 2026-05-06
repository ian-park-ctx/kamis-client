package kamis

import (
	"context"
	"fmt"
)

// DailySalesListResponse holds fields from the dailySalesList response.
type DailySalesListResponse struct {
	Condition      string `json:"condition"`
	Price          string `json:"price"` // API response message, not a price value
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

// DailySalesList calls the KAMIS endpoint dailySalesList (boardno=6).
// This endpoint takes no request parameters beyond authentication.
// See docs/kamis/endpoints/daily_sales_list.md.
func (c *Client) DailySalesList(ctx context.Context) (*DailySalesListResponse, error) {
	var resp DailySalesListResponse
	if err := c.do(ctx, "dailySalesList", nil, &resp); err != nil {
		return nil, fmt.Errorf("kamis: dailySalesList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
