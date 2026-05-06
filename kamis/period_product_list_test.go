package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPeriodProductList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "periodProductList")
		assert(t, q.Get("p_startday"), "2022-10-01")
		assert(t, q.Get("p_endday"), "2022-12-01")
		assert(t, q.Get("p_productclscode"), "02")
		assert(t, q.Get("p_itemcategorycode"), "200")
		assert(t, q.Get("p_itemcode"), "212")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"data":      "000",
			"itemname":  "쌀",
			"kindname":  "일미",
			"regday":    "2022-10-05",
			"price":     "55000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.PeriodProductList(context.Background(), PeriodProductListRequest{
		StartDay:         "2022-10-01",
		EndDay:           "2022-12-01",
		ProductClsCode:   "02",
		ItemCategoryCode: "200",
		ItemCode:         "212",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.ItemName, "쌀")
	assert(t, out.Price, "55000")
}

func TestPeriodProductList_MissingStartDay(t *testing.T) {
	t.Parallel()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodProductList(context.Background(), PeriodProductListRequest{EndDay: "2022-12-01"})
	if err == nil {
		t.Fatal("expected error for missing StartDay")
	}
}

func TestPeriodProductList_MissingEndDay(t *testing.T) {
	t.Parallel()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodProductList(context.Background(), PeriodProductListRequest{StartDay: "2022-10-01"})
	if err == nil {
		t.Fatal("expected error for missing EndDay")
	}
}

func TestPeriodProductList_NoData(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "001"})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodProductList(context.Background(), PeriodProductListRequest{StartDay: "2022-10-01", EndDay: "2022-12-01"})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "001" {
		t.Fatalf("expected APIError code=001, got: %v", err)
	}
}

func TestPeriodProductList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodProductList(context.Background(), PeriodProductListRequest{StartDay: "2022-10-01", EndDay: "2022-12-01"})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestPeriodProductList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodProductList(context.Background(), PeriodProductListRequest{StartDay: "2022-10-01", EndDay: "2022-12-01"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
