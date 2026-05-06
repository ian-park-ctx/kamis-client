package kamis

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL  = "http://www.kamis.or.kr/service/price/xml.do"
	defaultReturn   = "json"
	defaultTimeout  = 15 * time.Second
)

// Client is an HTTP client for KAMIS Open-API.
type Client struct {
	cfg        Config
	httpClient *http.Client
}

// NewClient creates a new KAMIS client.
func NewClient(cfg Config) (*Client, error) {
	if cfg.CertKey == "" {
		return nil, errors.New("kamis: CertKey is required (p_cert_key)")
	}
	if cfg.CertID == "" {
		return nil, errors.New("kamis: CertID is required (p_cert_id)")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.ReturnType == "" {
		cfg.ReturnType = defaultReturn
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}

	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

// do performs the HTTP request for a given action and decodes the body into out.
func (c *Client) do(ctx context.Context, action string, query url.Values, out any) error {
	base, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("kamis: invalid BaseURL: %w", err)
	}

	// Always include common query parameters.
	q := cloneValues(query)
	q.Set("action", action)
	q.Set("p_cert_key", c.cfg.CertKey)
	q.Set("p_cert_id", c.cfg.CertID)
	q.Set("p_returntype", c.cfg.ReturnType)

	base.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil {
		return fmt.Errorf("kamis: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("kamis: http request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("kamis: read response body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("kamis: http status=%d body=%q", resp.StatusCode, truncate(body, 1000))
	}

	if out == nil {
		return nil
	}

	switch strings.ToLower(c.cfg.ReturnType) {
	case "json":
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("kamis: json unmarshal failed: %w", err)
		}
	case "xml":
		if err := xml.Unmarshal(body, out); err != nil {
			return fmt.Errorf("kamis: xml unmarshal failed: %w", err)
		}
	default:
		return fmt.Errorf("kamis: unsupported ReturnType=%q", c.cfg.ReturnType)
	}

	return nil
}

func cloneValues(v url.Values) url.Values {
	if v == nil {
		return url.Values{}
	}
	out := make(url.Values, len(v))
	for k, vals := range v {
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}

func truncate(b []byte, n int) string {
	s := string(b)
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// apiErrorFromData tries to map the KAMIS “data/message” field into a logical APIError.
//
// The KAMIS docs are inconsistent about which field contains the error code/message.
// For many endpoints, the docs show `data` as "응답 메세지" and list codes 000/001/200/900.
// This helper uses substring matching and a few common patterns.
func apiErrorFromData(data string) *APIError {
	normalized := strings.TrimSpace(data)
	lower := strings.ToLower(normalized)

	if normalized == "" {
		return nil
	}
	if lower == "000" || lower == "0" || strings.Contains(lower, "success") {
		return nil
	}
	if lower == "001" || lower == "1" || strings.Contains(lower, "no data") {
		return &APIError{Code: "001", Message: normalized}
	}
	if lower == "200" || strings.Contains(lower, "wrong") && strings.Contains(lower, "param") {
		return &APIError{Code: "200", Message: normalized}
	}
	if strings.Contains(lower, "wrong parameters") {
		return &APIError{Code: "200", Message: normalized}
	}
	if lower == "900" || strings.Contains(lower, "unauth") {
		return &APIError{Code: "900", Message: normalized}
	}

	// If it looks like a 3-digit error code, preserve it.
	if code := tryThreeDigitCode(lower); code != "" {
		return &APIError{Code: code, Message: normalized}
	}
	return &APIError{Code: "unknown", Message: normalized}
}

func tryThreeDigitCode(s string) string {
	// Common: "000" / "001" / "200" / "900"
	if len(s) == 3 && allDigits(s) {
		// keep as-is
		return s
	}
	return ""
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// formatInt is a small helper for turning zero values into strings when needed.
func formatInt(i int) string {
	return strconv.Itoa(i)
}

