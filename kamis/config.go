package kamis

import "time"

// Config contains settings required to call KAMIS Open-API.
type Config struct {
	// CertKey corresponds to p_cert_key (인증Key).
	CertKey string

	// CertID corresponds to p_cert_id (요청자id).
	CertID string

	// BaseURL is the full URL (scheme+host+path) for the KAMIS service.
	// Default (if empty): http://www.kamis.or.kr/service/price/xml.do
	BaseURL string

	// ReturnType corresponds to p_returntype.
	// Common values documented by KAMIS: json, xml.
	// Default (if empty): json
	ReturnType string

	// Timeout bounds request time. Default (if zero): 15s
	Timeout time.Duration
}

