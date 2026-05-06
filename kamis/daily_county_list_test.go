package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDailyCountyList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "dailyCountyList")
		assert(t, q.Get("p_countycode"), "1101")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition":   "ok",
			"price":       "0",
			"county_name": "서울",
			"item_name":   "쌀",
			"dpr1":        "55000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.DailyCountyList(context.Background(), DailyCountyListRequest{CountyCode: "1101"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.CountyName, "서울")
	assert(t, out.Dpr1, "55000")
}

func TestDailyCountyList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.DailyCountyList(context.Background(), DailyCountyListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestDailyCountyList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.DailyCountyList(context.Background(), DailyCountyListRequest{CountyCode: "1101"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
