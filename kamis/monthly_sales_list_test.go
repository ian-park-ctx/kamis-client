package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMonthlySalesList_Success(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "monthlySalesList")
		assert(t, q.Get("p_yyyy"), "2015")
		assert(t, q.Get("p_itemcategorycode"), "100")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"price":     "000",
			"m1":        "48000",
			"m6":        "52000",
			"yearavg":   "50000",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	out, err := c.MonthlySalesList(context.Background(), MonthlySalesListRequest{YYYY: "2015", ItemCategoryCode: "100"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assert(t, out.M1, "48000")
	assert(t, out.YearAvg, "50000")
}

func TestMonthlySalesList_WrongParameters(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"condition": "ok", "price": "Wrong Parameters."})
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.MonthlySalesList(context.Background(), MonthlySalesListRequest{})
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "200" {
		t.Fatalf("expected APIError code=200, got: %v", err)
	}
}

func TestMonthlySalesList_HTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()
	c, err := NewClient(Config{CertKey: "ckey", CertID: "cid", BaseURL: ts.URL + "/service/price/xml.do", ReturnType: "json", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = c.MonthlySalesList(context.Background(), MonthlySalesListRequest{YYYY: "2015"})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}
