package urlshortener

import (
	"testing"
)

func newS() *URLShortener { return NewURLShortener() }

func TestShortenLen(t *testing.T) {
	code, _ := newS().Shorten("https://example.com")
	if len(code) != codeLen {
		t.Fatalf("expected len %d, got %d", codeLen, len(code))
	}
}

func TestShortenCharset(t *testing.T) {
	code, _ := newS().Shorten("https://example.com")
	for _, c := range code {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			t.Fatalf("invalid character in code: %c", c)
		}
	}
}

func TestShortenIdempotent(t *testing.T) {
	s := newS()
	a, _ := s.Shorten("https://example.com")
	b, _ := s.Shorten("https://example.com")
	if a != b {
		t.Fatal("same url should return same code")
	}
}

func TestShortenDifferentURLs(t *testing.T) {
	s := newS()
	a, _ := s.Shorten("https://example.com")
	b, _ := s.Shorten("https://different.com")
	if a == b {
		t.Fatal("different urls should return different codes")
	}
}

func TestResolve(t *testing.T) {
	s := newS()
	url := "https://go.dev"
	code, _ := s.Shorten(url)
	got, err := s.Resolve(code)
	if err != nil || got != url {
		t.Fatalf("expected %q, got %q, err %v", url, got, err)
	}
}

func TestResolveNotFound(t *testing.T) {
	_, err := newS().Resolve("xxxxxx")
	if err == nil {
		t.Fatal("expected error for unknown code")
	}
}

func TestDelete(t *testing.T) {
	s := newS()
	code, _ := s.Shorten("https://delete.me")
	s.Delete(code)
	_, err := s.Resolve(code)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestShortenEmpty(t *testing.T) {
	_, err := newS().Shorten("")
	if err == nil {
		t.Fatal("expected error for empty url")
	}
}
