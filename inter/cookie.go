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
	hcookies := make([]*http.Cookie, 0, 10)
	for cookie := range cookies {

		hcookies = append(hcookies, &cookie.Cookie)
	}
	client.Jar.SetCookies(burl, hcookies)
}
