package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProductInfo_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "productInfo")
		assert(t, q.Get("p_itemcategorycode"), "100")
		assert(t, q.Get("p_itemcode"), "111")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition":        "ok",
			"data":             "000",
			"itemcategorycode": "100",
			"itemname":         "쌀",
			"kindname":         "일미",
			"wholesale_unit":   "20kg",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.ProductInfo(context.Background(), ProductInfoRequest{ItemCategoryCode: "100", ItemCode: "111"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.ItemName, "쌀")
	assert(t, out.WholesaleUnit, "20kg")
}

func TestProductInfo_NoData(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "001"})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.ProductInfo(context.Background(), ProductInfoRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "001" {
		t.Fatalf("expected APIError code=001, got: %v", err)
	}
}

func TestProductInfo_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "data": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.ProductInfo(context.Background(), ProductInfoRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestProductInfo_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.ProductInfo(context.Background(), ProductInfoRequest{})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
