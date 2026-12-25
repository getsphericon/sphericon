package workspaceoversight_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type harness struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
}

func newHarness(t *testing.T, opts ...testhelper.Option) *harness {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	return &harness{env: eetest.Setup(t, append([]testhelper.Option{testhelper.WithClock(c.Now)}, opts...)...), clock: c}
}

// newHarnessInHoldWindow is newHarness with the clock inside the window of the fixture Staff holds,
// when Acme's three are active (testhelper.StaffHoldWindowAgo).
func newHarnessInHoldWindow(t *testing.T, opts ...testhelper.Option) *harness {
	t.Helper()
	h := newHarness(t, opts...)
	h.clock.Set(h.env.FixturesNow().Add(-testhelper.StaffHoldWindowAgo))
	return h
}

// signedIn is the session cookie of an enrolled Staff member for the console calls under test: the
// Instance's issuer signs it on the harness clock, with no login (a session is a signed token, no row).
func (h *harness) signedIn(t *testing.T, email string) *http.Cookie {
	t.Helper()
	return h.env.StaffSessionFor(t, email)
}

func get(t *testing.T, h http.Handler, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
