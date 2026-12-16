package hasher

import "testing"

func TestHasher(t *testing.T) {
	h := &Hasher{}

	t.Run("generates a hash that does not expose the password", func(t *testing.T) {
		hash, err := h.GenerateHash("secret123")
		if err != nil {
			t.Fatalf("GenerateHash returned error: %v", err)
		}
		if hash == "" {
			t.Fatal("expected non-empty hash")
		}
		if hash == "secret123" {
			t.Fatal("hash must not equal plaintext password")
		}
	})

	t.Run("compares matching password", func(t *testing.T) {
		hash, err := h.GenerateHash("secret123")
		if err != nil {
			t.Fatalf("GenerateHash returned error: %v", err)
		}
		ok, err := h.CompareHash("secret123", hash)
		if err != nil {
			t.Fatalf("CompareHash returned error: %v", err)
		}
		if !ok {
			t.Fatal("expected password to match hash")
		}
	})

	t.Run("rejects non-matching password", func(t *testing.T) {
		hash, err := h.GenerateHash("secret123")
		if err != nil {
			t.Fatalf("GenerateHash returned error: %v", err)
		}
		ok, err := h.CompareHash("wrong-password", hash)
		if err == nil {
			t.Fatal("expected error for non-matching password")
		}
		if ok {
			t.Fatal("expected ok to be false for non-matching password")
		}
	})

	t.Run("rejects invalid hash", func(t *testing.T) {
		ok, err := h.CompareHash("secret123", "not-a-bcrypt-hash")
		if err == nil {
			t.Fatal("expected error for invalid hash")
		}
		if ok {
			t.Fatal("expected ok to be false for invalid hash")
		}
	})
}
