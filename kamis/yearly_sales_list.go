package kamis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// YearlySalesListRequest holds parameters for the yearlySalesList endpoint (boardno=4).
// See docs/kamis/endpoints/yearly_sales_list.md.
type YearlySalesListRequest struct {
	YYYY             string // p_yyyy
	KindCode         string // p_kindcode
	GradeRank        string // p_graderank
	CountyCode       string // p_countycode
	ItemCode         string // p_itemcode
	ItemCategoryCode string // p_itemcategorycode
	ConvertKgYN      string // p_convert_kg_yn: Y or N
}

// YearlySalesListResponse holds fields from the yearlySalesList response.
type YearlySalesListResponse struct {
	Condition  string          `json:"condition"`
	Price      string          `json:"price"` // API response message, not a price value
	Item       json.RawMessage `json:"item"`
	Div        string          `json:"div"`
	AvgData    string          `json:"avg_data"`
	MaxData    string          `json:"max_data"`
	MinData    string          `json:"min_data"`
	StddevData string          `json:"stddev_data"`
	CvData     string          `json:"cv_data"`
	AfData     string          `json:"af_data"`
}

// YearlySalesList calls the KAMIS endpoint yearlySalesList (boardno=4).
// See docs/kamis/endpoints/yearly_sales_list.md.
func (c *Client) YearlySalesList(ctx context.Context, req YearlySalesListRequest) (*YearlySalesListResponse, error) {
	q := url.Values{}
	if req.YYYY != "" {
		q.Set("p_yyyy", req.YYYY)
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
	if req.ItemCategoryCode != "" {
		q.Set("p_itemcategorycode", req.ItemCategoryCode)
	}
	if req.ConvertKgYN != "" {
		q.Set("p_convert_kg_yn", req.ConvertKgYN)
	}

	var resp YearlySalesListResponse
	if err := c.do(ctx, "yearlySalesList", q, &resp); err != nil {
		return nil, fmt.Errorf("kamis: yearlySalesList: %w", err)
	}
	if apiErr := apiErrorFromData(resp.Price); apiErr != nil {
		return nil, apiErr
	}
	return &resp, nil
}
