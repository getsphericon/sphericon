package tlsask_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func ask(t *testing.T, h http.Handler, domain string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At(paths.TLSAsk).With(url.Values{"domain": {domain}}).String(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}

func TestTLSAskAnswersForVerifiedTrackingHostsOnly(t *testing.T) {
	for _, license := range []struct {
		name string
		opts []testhelper.Option
	}{{"licensed", nil}, {"unlicensed", []testhelper.Option{testhelper.WithoutLicense()}}} {
		t.Run(license.name, func(t *testing.T) {
			env := testhelper.Setup(t, license.opts...)
			for _, c := range []struct {
				domain string
				want   int
				why    string
			}{
				{fixtures.TrackingDomainDNSVerifiedHost, http.StatusOK, ""},
				{fixtures.TrackingDomainServingHost, http.StatusOK, ""},
				{fixtures.TrackingDomainRetiredHost, http.StatusOK, "a retired host is still served"},
				{strings.ToUpper(fixtures.TrackingDomainServingHost) + ".", http.StatusOK, ""},
				{fixtures.TrackingDomainReplacementHost, http.StatusNotFound, ""},
				{"t.unknown.example", http.StatusNotFound, ""},
				{"umbrella.test", http.StatusNotFound, "the bare domain is not the tracking host"},
				{"", http.StatusNotFound, ""},
				{"evil/" + fixtures.TrackingDomainServingHost, http.StatusNotFound, ""},
			} {
				status := ask(t, env.Internal, c.domain)
				assert.Equal(t, c.want, status, "%q %s", c.domain, c.why)
			}
		})
	}
}

// The public mux's catch-all answers unknown paths alike, so the ask must answer
// exactly like one, even for a host that would be answered 200 on the internal listener.
func TestTLSAskIsNotOnThePublicMux(t *testing.T) {
	env := testhelper.Setup(t)
	host := fixtures.TrackingDomainServingHost

	serve := func(target string) *httptest.ResponseRecorder {
		w := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
		return w
	}
	asked, unknown := serve(applink.At(paths.TLSAsk).With(url.Values{"domain": {host}}).String()), serve("/definitely-unknown")
	assert.Equal(t, unknown.Code, asked.Code)
	assert.Equal(t, unknown.Body.String(), asked.Body.String())
}

// A pending-deletion Workspace's tracking hosts are refused, so the edge stops issuing
// certificates for them (ADR 0043); restoring brings them back.
func TestTLSAskRefusesTheHostsOfADeletedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	host := fixtures.TrackingDomainFadingServingHost
	live := ask(t, env.Internal, host)
	require.Equal(t, http.StatusOK, live)

	env.DeleteFading(t) // test writes: the live-to-deleted transition is what the test checks
	deleted := ask(t, env.Internal, host)
	assert.Equal(t, http.StatusNotFound, deleted)

	// test writes: the restore is what brings the hosts back, which the test checks
	env.RestoreFading(t)
	restored := ask(t, env.Internal, host)
	assert.Equal(t, http.StatusOK, restored)
}

// A Tracking domain that goes is refused at once, so the edge stops issuing certificates for it.
func TestTLSAskRefusesAHostThatWent(t *testing.T) {
	env := testhelper.Setup(t)
	host := fixtures.TrackingDomainRetiredHost
	live := ask(t, env.Internal, host)
	require.Equal(t, http.StatusOK, live)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the deletion is what the test checks, the same host asks 200 before it and 404 after
		return scoped.New(tx, fixtures.UmbrellaID).TrackingDomain().
			DeleteOneID(fixtures.TrackingDomainRetiredID).Exec(t.Context())
	})
	gone := ask(t, env.Internal, host)
	assert.Equal(t, http.StatusNotFound, gone)
}
