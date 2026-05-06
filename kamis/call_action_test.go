package kamis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestCallAction_Success(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "productInfo")
		assert(t, q.Get("p_cert_key"), "ckey")
		assert(t, q.Get("p_returntype"), "json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"data":      "000",
			"itemname":  "쌀",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{
		CertKey:    "ckey",
		CertID:     "cid",
		BaseURL:    ts.URL + "/service/price/xml.do",
		ReturnType: "json",
		Timeout:    2 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	raw, err := c.CallAction(context.Background(), "productInfo", url.Values{})
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if len(raw) == 0 {
		t.Fatal("expected non-empty raw response")
	}
}

func TestCallAction_QueryAndErrorMapping(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "recentlyPriceTrendList")
		assert(t, q.Get("p_cert_key"), "ckey")
		assert(t, q.Get("p_cert_id"), "cid")
		assert(t, q.Get("p_returntype"), "json")
		assert(t, q.Get("p_productno"), "212")

		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"data":      "Wrong Parameters.",
		})
	}))
	defer ts.Close()

	c, err := NewClient(Config{
		CertKey:    "ckey",
		CertID:     "cid",
		BaseURL:    ts.URL + "/service/price/xml.do",
		ReturnType: "json",
		Timeout:    2 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	raw, err := c.CallAction(context.Background(), "recentlyPriceTrendList", url.Values{
		"p_productno": []string{"212"},
	})
	if err == nil {
		t.Fatalf("expected error, got nil raw=%s", string(raw))
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	assert(t, apiErr.Code, "200")
}

