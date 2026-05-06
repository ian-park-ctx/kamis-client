package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// MonthlySalesListRequest holds parameters for the monthlySalesList endpoint (boardno=3).
// See docs/kamis/endpoints/monthly_sales_list.md.
type MonthlySalesListRequest struct {
	YYYY             string // p_yyyy
	Period           string // p_period (default: 3년)
	ItemCategoryCode string // p_itemcategorycode
	KindCode         string // p_kindcode
	GradeRank        string // p_graderank: 상품 or 중품
	CountyCode       string // p_countycode
	ItemCode         string // p_itemcode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// MonthlySalesListResponse holds fields from the monthlySalesList response.
type MonthlySalesListResponse struct {
	Condition      string          `json:"condition"`
	Price          string          `json:"price"` // API response message, not a price value
	ProductClsCode string          `json:"productclscode"`
	M1             string          `json:"m1"`
	M2             string          `json:"m2"`
	M3             string          `json:"m3"`
	M4             string          `json:"m4"`
	M5             string          `json:"m5"`
	M6             string          `json:"m6"`
	M7             string          `json:"m7"`
	M8             string          `json:"m8"`
	M9             string          `json:"m9"`
	M10            string          `json:"m10"`
	M11            string          `json:"m11"`
	M12            string          `json:"m12"`
	YYYY           string          `json:"yyyy"`
	Item           json.RawMessage `json:"item"`
	YearAvg        string          `json:"yearavg"`
	Caption        string          `json:"caption"`
}

// MonthlySalesList calls the KAMIS endpoint monthlySalesList (boardno=3).
// See docs/kamis/endpoints/monthly_sales_list.md.
func (c *Client) MonthlySalesList(ctx context.Context, req MonthlySalesListRequest) (*MonthlySalesListResponse, error) {
	q := url.Values{}
	if req.YYYY != "" {
		q.Set("p_yyyy", req.YYYY)
	}
	if req.Period != "" {
		q.Set("p_period", req.Period)
	}
	if req.ItemCategoryCode != "" {
		q.Set("p_itemcategorycode", req.ItemCategoryCode)
	}
	if req.KindCode != "" {
		q.Set("p_kindcode", req.KindCode)
	}
	if req.GradeRank != "" {
		q.Set("p_graderank", req.GradeRank)
	}
	if req.CountyCode != "" {
		q.Set("p_countycode", req.CountyCode)
	}
	if req.ItemCode != "" {
		q.Set("p_itemcode", req.ItemCode)
	}
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp MonthlySalesListResponse
	if err := c.do(ctx, "monthlySalesList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: monthlySalesList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
