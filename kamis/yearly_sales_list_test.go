package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestYearlySalesList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "yearlySalesList")
		assert(t, q.Get("p_yyyy"), "2015")
		assert(t, q.Get("p_itemcategorycode"), "100")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"price":     "000",
			"div":       "2015",
			"avg_data":  "50000",
			"max_data":  "60000",
			"min_data":  "40000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.YearlySalesList(context.Background(), YearlySalesListRequest{YYYY: "2015", ItemCategoryCode: "100"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.AvgData, "50000")
	assert(t, out.MaxData, "60000")
}

func TestYearlySalesList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.YearlySalesList(context.Background(), YearlySalesListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestYearlySalesList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.YearlySalesList(context.Background(), YearlySalesListRequest{YYYY: "2015"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
