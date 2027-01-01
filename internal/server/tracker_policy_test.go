package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTrackerConsentSettingChangesOnlyTheOwnersWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	params := siteapi.SiteWorkspacesSetTrackerConsentParams{WorkspaceID: acme}
	acmeConfig := applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}}).String()
	globexConfig := applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.GlobexCollectKey}}).String()

	view, err := owner.SiteWorkspacesGetTrackerConsent(t.Context(), siteapi.SiteWorkspacesGetTrackerConsentParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.False(t, view.RequireTrackerConsent)

	// test writes: enabling the Workspace default is the change observed by the public policy request
	view, err = owner.SiteWorkspacesSetTrackerConsent(t.Context(), &siteapi.SiteSetTrackerConsentInput{RequireTrackerConsent: true}, params)
	require.NoError(t, err)
	assert.True(t, view.RequireTrackerConsent)
	enabled := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+acmeConfig, nil))
	require.Equal(t, http.StatusOK, enabled.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":true,"sites":[],"forms":[]}`, enabled.Body.String())
	other := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+globexConfig, nil))
	require.Equal(t, http.StatusOK, other.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":false,"sites":[],"forms":[]}`, other.Body.String())

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: refusing the policy change to an ordinary Member is part of the policy access under test
	_, err = member.SiteWorkspacesSetTrackerConsent(t.Context(), &siteapi.SiteSetTrackerConsentInput{RequireTrackerConsent: false}, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// test writes: disabling the Workspace default must change the public policy and validator
	view, err = owner.SiteWorkspacesSetTrackerConsent(t.Context(), &siteapi.SiteSetTrackerConsentInput{RequireTrackerConsent: false}, params)
	require.NoError(t, err)
	assert.False(t, view.RequireTrackerConsent)
	disabled := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+acmeConfig, nil))
	require.Equal(t, http.StatusOK, disabled.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":false,"sites":[],"forms":[]}`, disabled.Body.String())
	assert.NotEqual(t, enabled.Header().Get("ETag"), disabled.Header().Get("ETag"))
}

// The tracker hands a Visitor over between the Workspace's sites (ADR 0431), so an Owner lists them for it
// also while the Link identity tokens are off.
func TestTheTrackerReadsTheSitesListedWithTheTokensOff(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	config := applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}}).On(origin.Origin(env.AppURL))

	// test writes: listing the sites is the change observed by the public request
	_, err := owner.SiteWorkspacesSetLinkIdentity(t.Context(),
		&siteapi.SiteSetLinkIdentityInput{LinkIdentityEnabled: false, LinkIdentityHosts: []siteapi.ListedHostname{"acme.example", "acme-app.example"}},
		siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	read := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, config, nil))

	require.Equal(t, http.StatusOK, read.Code)
	var got formsapi.FormConfig
	require.NoError(t, got.UnmarshalJSON(read.Body.Bytes()))
	assert.Equal(t, formsapi.FormConfig{Sites: []string{"acme.example", "acme-app.example"}, Forms: []formsapi.PublishedForm{}}, got)
}
