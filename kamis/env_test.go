package kamis

import "testing"

func TestNewClientFromEnv(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		t.Setenv("KAMIS_CERT_KEY", "testkey")
		t.Setenv("KAMIS_CERT_ID", "testid")
		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c == nil {
			t.Fatal("expected non-nil client")
		}
	})
	t.Run("missing_key", func(t *testing.T) {
		t.Setenv("KAMIS_CERT_KEY", "")
		t.Setenv("KAMIS_CERT_ID", "testid")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for empty KAMIS_CERT_KEY")
		}
	})
	t.Run("missing_id", func(t *testing.T) {
		t.Setenv("KAMIS_CERT_KEY", "testkey")
		t.Setenv("KAMIS_CERT_ID", "")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for empty KAMIS_CERT_ID")
		}
	})
}
