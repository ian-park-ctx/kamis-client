package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNaturePriceList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "NaturePriceList")
		assert(t, q.Get("p_regday"), "2019-11-28")
		assert(t, q.Get("p_itemcategorycode"), "100")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition":  "ok",
			"price":      "000",
			"countyname": "서울",
			"unit":       "1kg",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.NaturePriceList(context.Background(), NaturePriceListRequest{Regday: "2019-11-28", ItemCategoryCode: "100"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.CountyName, "서울")
}

func TestNaturePriceList_NoData(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "001"})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.NaturePriceList(context.Background(), NaturePriceListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "001" {
		t.Fatalf("expected APIError code=001, got: %v", err)
	}
}

func TestNaturePriceList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.NaturePriceList(context.Background(), NaturePriceListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestNaturePriceList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.NaturePriceList(context.Background(), NaturePriceListRequest{})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
