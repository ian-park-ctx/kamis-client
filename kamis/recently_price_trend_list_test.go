package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRecentlyPriceTrendList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "recentlyPriceTrendList")
		assert(t, q.Get("p_productno"), "212")
		assert(t, q.Get("p_regday"), "2015-10-01")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"price":     "000",
			"yyyy":      "2015",
			"mx":        "60000",
			"mn":        "40000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.RecentlyPriceTrendList(context.Background(), RecentlyPriceTrendListRequest{ProductNo: "212", Regday: "2015-10-01"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.Mx, "60000")
	assert(t, out.Mn, "40000")
}

func TestRecentlyPriceTrendList_MissingProductNo(t *testing.T) {
	t.Parallel()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.RecentlyPriceTrendList(context.Background(), RecentlyPriceTrendListRequest{})
	if err == nil {
		t.Fatal("expected error for missing ProductNo")
	}
}

func TestRecentlyPriceTrendList_NoData(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "001"})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.RecentlyPriceTrendList(context.Background(), RecentlyPriceTrendListRequest{ProductNo: "212"})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "001" {
		t.Fatalf("expected APIError code=001, got: %v", err)
	}
}

func TestRecentlyPriceTrendList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.RecentlyPriceTrendList(context.Background(), RecentlyPriceTrendListRequest{ProductNo: "212"})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestRecentlyPriceTrendList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.RecentlyPriceTrendList(context.Background(), RecentlyPriceTrendListRequest{ProductNo: "212"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
