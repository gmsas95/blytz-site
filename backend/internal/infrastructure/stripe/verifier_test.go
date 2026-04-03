package stripe

import "testing"

func TestVerifierRequiresSignatureWhenStrict(t *testing.T) {
	v := NewVerifier("whsec_test", true)
	if err := v.Verify([]byte(`{"id":"evt_123"}`), ""); err == nil {
		t.Fatal("expected missing signature error")
	}
}

func TestVerifierAllowsUnsignedPayloadWhenNonStrictAndNoSecret(t *testing.T) {
	v := NewVerifier("", false)
	if err := v.Verify([]byte(`{"id":"evt_123"}`), ""); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
