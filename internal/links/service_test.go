package links

import (
	"regexp"
	"strings"
	"testing"
)

func TestGenerateShortCode(t *testing.T) {
	base62Pattern := regexp.MustCompile(`^[0-9A-Za-z]{7}$`)

	urls := []string{
		"https://example.com",
		"https://example.com/some/long/path?foo=bar&baz=qux",
		"http://localhost:8080/test",
	}

	for _, u := range urls {
		code, err := generateShortCode(u)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", u, err)
		}
		if len(code) != shortCodeLength {
			t.Fatalf("expected length %d for %q, got %d (%q)", shortCodeLength, u, len(code), code)
		}
		if !base62Pattern.MatchString(code) {
			t.Fatalf("expected base62 characters for %q, got %q", u, code)
		}
	}
}

func TestGenerateShortCodeUniqueAcrossCalls(t *testing.T) {
	const testURL = "https://example.com/same-url"

	first, err := generateShortCode(testURL)
	if err != nil {
		t.Fatalf("unexpected error on first call: %v", err)
	}
	second, err := generateShortCode(testURL)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if first == second {
		t.Fatalf("expected different codes for same URL due to random nonce, both got %q", first)
	}
}

func TestEncodeBase62(t *testing.T) {
	if got := encodeBase62(nil); got != "0" {
		t.Fatalf("encodeBase62(nil) = %q, want %q", got, "0")
	}
	if got := encodeBase62(make([]byte, 32)); got != "0" {
		t.Fatalf("encodeBase62(zeros) = %q, want %q", got, "0")
	}
	if got := encodeBase62([]byte{61}); got != "z" {
		t.Fatalf("encodeBase62([]byte{61}) = %q, want %q", got, "z")
	}
	if got := encodeBase62([]byte{62}); got != "10" {
		t.Fatalf("encodeBase62([]byte{62}) = %q, want %q", got, "10")
	}

	// Verify left-padding behavior for small values
	padded := encodeBase62(make([]byte, 32))
	for len(padded) < shortCodeLength {
		padded = "0" + padded
	}
	if padded != strings.Repeat("0", shortCodeLength) {
		t.Fatalf("expected %q, got %q", strings.Repeat("0", shortCodeLength), padded)
	}
}

func TestIsReservedShortCode(t *testing.T) {
	reserved := []string{"v1", "V1", "admin", "Admin", "health", "swagger", "sign-in"}
	for _, code := range reserved {
		if !isReservedShortCode(code) {
			t.Fatalf("expected %q to be reserved", code)
		}
	}

	allowed := []string{"abc1234", "my-link", "v2"}
	for _, code := range allowed {
		if isReservedShortCode(code) {
			t.Fatalf("expected %q not to be reserved", code)
		}
	}
}
