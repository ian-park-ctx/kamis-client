package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPeriodWholesaleProductList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "periodWholesaleProductList")
		assert(t, q.Get("p_startday"), "2024-08-01")
		assert(t, q.Get("p_endday"), "2024-08-09")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition":  "ok",
			"data":       "000",
			"itemname":   "쌀",
			"kindname":   "일미",
			"countyname": "서울",
			"price":      "55000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.PeriodWholesaleProductList(context.Background(), PeriodWholesaleProductListRequest{
		StartDay: "2024-08-01",
		EndDay:   "2024-08-09",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.ItemName, "쌀")
	assert(t, out.Price, "55000")
}

func TestPeriodWholesaleProductList_NoData(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "001"})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodWholesaleProductList(context.Background(), PeriodWholesaleProductListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "001" {
		t.Fatalf("expected APIError code=001, got: %v", err)
	}
}

func TestPeriodWholesaleProductList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodWholesaleProductList(context.Background(), PeriodWholesaleProductListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestPeriodWholesaleProductList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.PeriodWholesaleProductList(context.Background(), PeriodWholesaleProductListRequest{StartDay: "2024-08-01", EndDay: "2024-08-09"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
