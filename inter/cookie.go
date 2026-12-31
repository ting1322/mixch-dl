//go:build !android

package inter

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/browserutils/kooky"
	_ "github.com/browserutils/kooky/browser/all" // register cookie store finders!
)

func importCookie(client *http.Client, baseurl string) {
	// uses registered finders to find cookie store files in default locations
	// applies the passed filters "Valid", "DomainHasSuffix()" and "Name()" in order to the cookies
	burl, err := url.Parse(baseurl)
	if err != nil {
		LogMsg(false, fmt.Sprintf("setting cookie, parse base url with error: %v", err))
		return
	}
	cookies := kooky.TraverseCookies(context.TODO(), kooky.Valid, kooky.DomainHasSuffix(burl.Host))
	if skipped := applyBrowserCookies(client.Jar, burl, cookies); skipped > 0 {
		// Do not log raw errors: some may include cookie data.
		LogMsg(false, fmt.Sprintf("browser cookie import: skipped %d failed or nil entries", skipped))
	}
}

// applyBrowserCookies preserves valid entries even if a browser store fails.
func applyBrowserCookies(jar http.CookieJar, burl *url.URL, cookies kooky.CookieSeq) int {
	hcookies := make([]*http.Cookie, 0, 10)
	skipped := 0
	for cookie, err := range cookies {
		if err != nil || cookie == nil {
			skipped++
			continue
		}
		hcookies = append(hcookies, &cookie.Cookie)
	}
	jar.SetCookies(burl, hcookies)
	return skipped
}
