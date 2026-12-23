package crypto

import "testing"

func TestBoxSealOpen(t *testing.T) {
	b, err := NewBox("super-secret-encryption-key-32-chars")
	if err != nil {
		t.Fatalf("NewBox error: %v", err)
	}

	plain := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.sample.token"
	sealed, err := b.Seal(plain)
	if err != nil {
		t.Fatalf("Seal error: %v", err)
	}
	if sealed == plain {
		t.Fatalf("sealed text should not match plaintext")
	}

	got, err := b.Open(sealed)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	if got != plain {
		t.Fatalf("got %q, want %q", got, plain)
	}

	// Wrong key must fail
	b2, _ := NewBox("another-secret-key-different-value")
	if _, err := b2.Open(sealed); err == nil {
		t.Fatalf("expected error with wrong key, got nil")
	}
}
