//go:build e2e

package e2e

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// browserAgent is a person's browser, not Go's default agent: that one is machine engagement
// (ADR 0053).
const browserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"

// openLink is a person opening a link from an email: a browser's GET, which must answer the
// redirect status, and the Location it is sent on to, resolved as a browser resolves it. The
// Location is not requested: it is a page of the SPA or a site of the sender, neither of which
// the suite serves.
func (w *Workspace) openLink(link string, status int) *url.URL {
	w.t.Helper()
	got, location := w.browse(noRedirects, link)
	require.Equal(w.t, status, got, "GET %s", link)
	require.NotNil(w.t, location, "GET %s names where it goes", link)
	return location
}

// noRedirects answers with the first response instead of following where it redirects.
var noRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// browse is a person's browser loading link through client. It returns the status of the
// response client ends on and, when it names one, the Location it sends the browser on to.
func (w *Workspace) browse(client *http.Client, link string) (status int, location *url.URL) {
	w.t.Helper()
	req, err := http.NewRequestWithContext(w.t.Context(), http.MethodGet, link, http.NoBody)
	require.NoError(w.t, err)
	req.Header.Set("User-Agent", browserAgent)
	res, err := client.Do(req)
	require.NoError(w.t, err)
	drain(w.t, res)
	location, err = res.Location()
	if errors.Is(err, http.ErrNoLocation) {
		return res.StatusCode, nil
	}
	require.NoError(w.t, err)
	return res.StatusCode, location
}

// drain reads the response's body to the end and closes it.
func drain(tb testing.TB, res *http.Response) {
	tb.Helper()
	_, err := io.Copy(io.Discard, res.Body)
	require.NoError(tb, err)
	require.NoError(tb, res.Body.Close())
}

// linkedPageToken is the recipient pressing the link to linkPath in the email: it answers 303 to
// the app's page at pagePath, and the token that page reads from its own address is returned.
func (w *Workspace) linkedPageToken(msg Message, linkPath, pagePath string) string {
	w.t.Helper()
	link := msg.Link(linkPath)
	require.NotEmpty(w.t, link, "the email %q carries a link to %s", msg.Subject, linkPath)
	return w.pageToken(w.openLink(link, http.StatusSeeOther), pagePath)
}

// pageToken is the token a page of the app reads from its own address: the page must be the
// app's, at path, and carry a token.
func (w *Workspace) pageToken(page *url.URL, path string) string {
	w.t.Helper()
	app, err := url.Parse(w.env.BaseURL)
	require.NoError(w.t, err)
	appOrigin := app.Scheme + "://" + app.Host
	pageOrigin := page.Scheme + "://" + page.Host
	require.Equal(w.t, appOrigin, pageOrigin, "the page %s is on the app", page)
	require.Equal(w.t, path, page.Path, "the link lands on the %s page", path)
	token := page.Query().Get("token")
	require.NotEmpty(w.t, token, "the page %s carries a token", page)
	return token
}

// anonymousSite is the SPA's API as a visitor who is not signed in calls it: the recipient of an
// email, on a page reached from a link in it.
func (w *Workspace) anonymousSite() *siteapi.Client {
	w.t.Helper()
	return w.siteAs("")
}

// siteAs is the SPA's API under the session cookie, none when it is empty.
func (w *Workspace) siteAs(cookie string) *siteapi.Client {
	w.t.Helper()
	return newSite(w.t, w.env.BaseURL, cookie)
}

// newSite is the SPA's API at the app's baseURL under the session cookie, none when it is empty.
func newSite(tb testing.TB, baseURL, cookie string) *siteapi.Client {
	tb.Helper()
	site, err := siteapi.NewClient(baseURL+"/site", cookieSource(cookie))
	require.NoError(tb, err)
	return site
}
