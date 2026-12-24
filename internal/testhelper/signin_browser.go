package testhelper

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// RedirectBrowser is one browser talking to the server by plain requests (and the JSON posts of a
// page it landed on): it keeps cookies like a
// browser does and never follows a redirect on its own, so a test reads each Location and
// carries it to the next hop (the provider, then back), as the person's browser does.
type RedirectBrowser struct {
	env *TestEnv
	jar http.CookieJar
}

// Reply is what the server answered one GET, with its body already read.
type Reply struct {
	StatusCode int
	Header     http.Header
	Body       string
	cookies    []*http.Cookie
}

// Cookies are the cookies the response set.
func (r Reply) Cookies() []*http.Cookie { return r.cookies }

// NewRedirectBrowser is a browser with no cookies.
func (env *TestEnv) NewRedirectBrowser(t *testing.T) *RedirectBrowser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	return &RedirectBrowser{env: env, jar: jar}
}

// Get sends a GET for a path (with its query) to the server, as this browser.
func (b *RedirectBrowser) Get(t *testing.T, target string) Reply {
	t.Helper()
	return b.send(t, http.MethodGet, target)
}

// DeleteJSON sends a DELETE with a JSON body to the server, as this browser.
func (b *RedirectBrowser) DeleteJSON(t *testing.T, target, body string) Reply {
	t.Helper()
	return b.sendBody(t, http.MethodDelete, target, strings.NewReader(body))
}

// PostJSON sends a POST with a JSON body to the server, as this browser: the SPA's request from a
// page the browser landed on.
func (b *RedirectBrowser) PostJSON(t *testing.T, target, body string) Reply {
	t.Helper()
	return b.sendBody(t, http.MethodPost, target, strings.NewReader(body))
}

func (b *RedirectBrowser) send(t *testing.T, method, target string) Reply {
	t.Helper()
	return b.sendBody(t, method, target, nil)
}

func (b *RedirectBrowser) sendBody(t *testing.T, method, target string, body io.Reader) Reply {
	t.Helper()
	u, err := url.Parse(target)
	require.NoError(t, err)
	cookieURL := url.URL{Scheme: "https", Host: "app.test", Path: u.Path}
	req := httptest.NewRequestWithContext(t.Context(), method, target, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range b.jar.Cookies(&cookieURL) {
		req.AddCookie(c)
	}
	rec := b.env.Serve(req)
	resp := rec.Result()
	answer, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	b.jar.SetCookies(&cookieURL, resp.Cookies())
	return Reply{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(answer), cookies: resp.Cookies()}
}

// AnswerPending is what the person does when the provider callback lands on the screen of a
// pending sign-up (ADR 0062): the fixture Instance asks Sign-up items, so a new person's callback
// holds the sign-up pending, and the person answers the required acceptance there, which creates
// the User and starts the session. It returns the redirect the page then goes to (the page the
// flow began from, else "/"), as the callback itself answers when nothing is asked. A reply that
// is not that screen's redirect comes back unchanged, and a test of the screen reads the callback's
// own reply instead.
func (b *RedirectBrowser) AnswerPending(t *testing.T, callback Reply) Reply {
	t.Helper()
	if callback.StatusCode != http.StatusFound {
		return callback
	}
	next, err := url.Parse(callback.Header.Get("Location"))
	require.NoError(t, err)
	if next.Path != "/sign-up/pending" {
		return callback
	}
	body, err := json.Marshal(map[string]any{
		"token":       next.Query().Get("token"),
		"signupItems": RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	done := b.PostJSON(t, "/site/pending-sign-up/accept", string(body))
	require.Equal(t, http.StatusNoContent, done.StatusCode, done.Body)
	location := next.Query().Get("redirect")
	if location == "" {
		location = "/"
	}
	header := http.Header{"Location": {location}, "Set-Cookie": done.Header.Values("Set-Cookie")}
	return Reply{StatusCode: http.StatusFound, Header: header, cookies: done.cookies}
}
