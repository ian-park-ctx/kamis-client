package kamis

import "os"

// NewClientFromEnv creates a Client using KAMIS_CERT_KEY and KAMIS_CERT_ID environment variables.
func NewClientFromEnv() (*Client, error) {
	return NewClient(Config{
		CertKey: os.Getenv("KAMIS_CERT_KEY"),
		CertID:  os.Getenv("KAMIS_CERT_ID"),
	})
}
