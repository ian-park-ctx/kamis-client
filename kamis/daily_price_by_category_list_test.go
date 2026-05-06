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

func TestDailyPriceByCategoryList_Success(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert(t, q.Get("action"), "dailyPriceByCategoryList")
		assert(t, q.Get("p_cert_key"), "ckey")
		assert(t, q.Get("p_cert_id"), "cid")
		assert(t, q.Get("p_returntype"), "json")
		assert(t, q.Get("p_product_cls_code"), "02")
		assert(t, q.Get("p_item_category_code"), "200")
		assert(t, q.Get("p_country_code"), "1101")
		assert(t, q.Get("p_regday"), "2015-10-01")
		assert(t, q.Get("p_convert_kg_yn"), "N")

		resp := map[string]any{
			"condition": "ok",
			"data":      "Success.",
			"item_name": "쌀",
			"itemcode":  "111",
			"kind_name": "일미",
			"kindcode":  "01",
			"rank":       "상품",
			"unit":       "20kg",
			"day1":       "2015-10-01",
			"dpr1":       "1000",
			"day2":       "2015-09-30",
			"dpr2":       "900",
			"day3":       "2015-09-24",
			"dpr3":       "800",
			"day4":       "2015-09-17",
			"dpr4":       "700",
			"day5":       "2015-09-01",
			"dpr5":       "600",
			"day6":       "2014-10-01",
			"dpr6":       "500",
			"day7":       "평년",
			"dpr7":       "450",
		}
		_ = json.NewEncoder(w).Encode(resp)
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

	out, err := c.DailyPriceByCategoryList(context.Background(), DailyPriceByCategoryListRequest{
		ProductClsCode: "02",
		ItemCategoryCode: "200",
		CountryCode: "1101",
		Regday: "2015-10-01",
		ConvertKgYN: "N",
	})
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if out.ItemName != "쌀" {
		t.Fatalf("unexpected ItemName: %q", out.ItemName)
	}
	if out.Dpr1 != "1000" {
		t.Fatalf("unexpected Dpr1: %q", out.Dpr1)
	}
}

func TestDailyPriceByCategoryList_NoData(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"condition": "ok",
			"data":      "no data",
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

	_, err = c.DailyPriceByCategoryList(context.Background(), DailyPriceByCategoryListRequest{
		ProductClsCode:   "02",
		ItemCategoryCode: "200",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	assert(t, apiErr.Code, "001")
}

func TestDailyPriceByCategoryList_WrongParameters(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	_, err = c.DailyPriceByCategoryList(context.Background(), DailyPriceByCategoryListRequest{
		ProductClsCode:   "02",
		ItemCategoryCode: "200",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	assert(t, apiErr.Code, "200")
}

func TestDailyPriceByCategoryList_HTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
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

	_, err = c.DailyPriceByCategoryList(context.Background(), DailyPriceByCategoryListRequest{
		ProductClsCode:   "02",
		ItemCategoryCode: "200",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func assert(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("assert failed: got=%q want=%q", got, want)
	}
}

func TestCloneValues_Regression(t *testing.T) {
	t.Parallel()

	v := url.Values{}
	v.Set("a", "1")
	v.Add("a", "2")

	out := cloneValues(v)
	out.Set("a", "3")
	if v.Get("a") != "1" {
		t.Fatalf("expected input to remain unchanged")
	}
}

