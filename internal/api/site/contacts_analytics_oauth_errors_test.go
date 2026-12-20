package site_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

func TestSiteContactsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	alice := idStr(fixtures.ContactAliceID)
	missing := idStr(99999)

	// Create: foreign workspace, then a duplicate alias key is a field-level 409.
	_, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("new@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(fixtures.ContactAliceEmail)}, siteapi.SiteContactsCreateParams{WorkspaceId: acme})
	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.FieldDetails(conflict.Errors), "/email")

	// Get.
	_, err = c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: foreign, ContactId: alice})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: acme, ContactId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	g4, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: acme, ContactId: alice})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, g4.Email)

	// Update.
	// Alice's form, renamed, sent where no such Contact is.
	rename := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.FirstName = "Renamed"
	})
	_, err = c.SiteContactsUpdate(ctx, rename, siteapi.SiteContactsUpdateParams{WorkspaceId: foreign, ContactId: alice})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteContactsUpdate(ctx, rename, siteapi.SiteContactsUpdateParams{WorkspaceId: acme, ContactId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	taken := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactBobID, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = fixtures.ContactAliceEmail
	})
	_, err = c.SiteContactsUpdate(ctx, taken, siteapi.SiteContactsUpdateParams{WorkspaceId: acme, ContactId: idStr(fixtures.ContactBobID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict, "bob cannot take alice's email")
	bob, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactBobEmail, bob.Email.String())

	// Delete.
	err = c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceId: foreign, ContactId: alice})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceId: acme, ContactId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stillThere, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, stillThere)
}

func TestSiteAnalyticsRangesAndEmptyWorkspace(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	ctx := t.Context()
	loc, err := timezone.Location(env.DB.Workspace.GetX(ctx, fixtures.GlobexID).Timezone)
	require.NoError(t, err)

	// Globex has no delivery rows: every rate is 0 (zero denominators), and the
	// series is zero-filled for the whole window.
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	for _, tc := range []struct {
		r    siteapi.SiteAnalyticsRange
		days int
	}{
		{siteapi.SiteAnalyticsRange7d, 7},
		{siteapi.SiteAnalyticsRange30d, 30},
		{siteapi.SiteAnalyticsRange90d, 90},
	} {
		res, err := jane.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), Range: siteapi.NewOptSiteAnalyticsRange(tc.r),
		})
		require.NoError(t, err)
		report := res
		dates := lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.Date })
		assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), tc.days), dates, string(tc.r))
		// Globex's one marketing email (a usage fixture, sent an hour ago) is in every cohort, unengaged.
		assert.Equal(t, int32(1), report.Current.Cohort.Tracked)
		assert.Zero(t, report.Current.Opened.Value)
		assert.Zero(t, report.Current.OpenRate.Value)
		assert.Zero(t, report.Current.Cohort.ClickRate)
		assert.Zero(t, report.Current.ClickToOpenRate.Value)
	}

	// No range given defaults to 7 days.
	def, err := jane.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)
	defaultDates := lo.Map(def.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), 7), defaultDates)
}

func TestSiteOAuthConsentErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	const clientID, redirect = "fixture-client", "https://connector.example/callback"
	const verifier = "0123456789012345678901234567890123456789012"

	// Describe: unknown client 404, unregistered redirect 400, no usable scope 400.
	_, err := owner.SiteOAuthDescribe(ctx, siteapi.SiteOAuthDescribeParams{ClientId: "nope", RedirectUri: redirect})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = owner.SiteOAuthDescribe(ctx, siteapi.SiteOAuthDescribeParams{ClientId: clientID, RedirectUri: "https://evil.example/cb"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = owner.SiteOAuthDescribe(ctx, siteapi.SiteOAuthDescribeParams{ClientId: clientID, RedirectUri: redirect, Scope: siteapi.NewOptString("bogus")})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// Without a scope every grantable scope is offered; the send scopes list stays empty, not null.
	d4, err := owner.SiteOAuthDescribe(ctx, siteapi.SiteOAuthDescribeParams{ClientId: clientID, RedirectUri: redirect})
	require.NoError(t, err)
	req := d4
	assert.NotEmpty(t, req.Scopes)
	assert.NotNil(t, req.SendScopes)
	assert.Empty(t, req.SendScopes)
	assert.NotNil(t, req.SetupScopes)
	assert.Empty(t, req.SetupScopes)

	in := func() *siteapi.SiteOAuthDecisionInput {
		return &siteapi.SiteOAuthDecisionInput{
			ClientId: clientID, RedirectUri: redirect, WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Approve: true,
			CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier),
		}
	}

	// Decide: foreign workspace, unknown client, bad redirect, bad PKCE, bad scope.
	foreignIn := in()
	foreignIn.WorkspaceId = testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	_, err = owner.SiteOAuthDecide(ctx, foreignIn)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	unknown := in()
	unknown.ClientId = "nope"
	_, err = owner.SiteOAuthDecide(ctx, unknown)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	badRedirect := in()
	badRedirect.RedirectUri = "https://evil.example/cb"
	_, err = owner.SiteOAuthDecide(ctx, badRedirect)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	badPKCE := in()
	badPKCE.CodeChallenge = "short"
	_, err = owner.SiteOAuthDecide(ctx, badPKCE)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	badScope := in()
	badScope.Scope = siteapi.NewOptString("bogus")
	_, err = owner.SiteOAuthDecide(ctx, badScope)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	codes, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.WorkspaceID(fixtures.AcmeID), oauthcode.IDNEQ(fixtures.OAuthCodeAcmeID)).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, codes, "rejected decisions mint no code")

	// A denial redirects with access_denied and mints no code.
	deny := in()
	deny.Approve = false
	deny.State = siteapi.NewOptString("st")
	e6, err := owner.SiteOAuthDecide(ctx, deny)
	require.NoError(t, err)
	denied := e6
	u, err := url.Parse(denied.RedirectUrl)
	require.NoError(t, err)
	assert.Equal(t, "access_denied", u.Query().Get("error"))
	assert.Equal(t, "st", u.Query().Get("state"))

	// A plain member may not connect an application.
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = member.SiteOAuthDecide(ctx, in())
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
