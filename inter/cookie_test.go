//go:build !android

package inter

import (
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"testing"

	"github.com/browserutils/kooky"
)

func TestApplyBrowserCookiesSkipsFailedEntries(t *testing.T) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	target, err := url.Parse("https://example.test/")
	if err != nil {
		t.Fatal(err)
	}

	mockCookie := func(name string) *kooky.Cookie {
		return &kooky.Cookie{Cookie: http.Cookie{Name: name, Value: "test-only", Path: "/"}}
	}
	readErr := errors.New("mock browser read failure")
	entries := []struct {
		cookie *kooky.Cookie
		err    error
	}{
		{mockCookie("before"), nil},
		{nil, readErr},
		{nil, nil},
		{mockCookie("failed"), readErr},
		{mockCookie("after"), nil},
	}
	seq := kooky.CookieSeq(func(yield func(*kooky.Cookie, error) bool) {
		for _, entry := range entries {
			if !yield(entry.cookie, entry.err) {
				return
			}
		}
	})

	if skipped := applyBrowserCookies(jar, target, seq); skipped != 3 {
		t.Fatalf("skipped %d entries; want 3", skipped)
	}
	got := make(map[string]string)
	for _, cookie := range jar.Cookies(target) {
		got[cookie.Name] = cookie.Value
	}
	if len(got) != 2 || got["before"] != "test-only" || got["after"] != "test-only" {
		t.Fatalf("unexpected imported cookies: %v", got)
	}
}
