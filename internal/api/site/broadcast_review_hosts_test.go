package site_test

import (
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// reviewedHost is a host as a review shows it.
type reviewedHost struct {
	Host string
	New  bool
	Uses []siteapi.HostUse
	URL  string
}

func reviewedHosts(r *siteapi.BroadcastReview) []reviewedHost {
	return lo.Map(r.Hosts, func(h siteapi.ReviewHost, _ int) reviewedHost {
		return reviewedHost{Host: h.Host.Value, New: h.New, Uses: h.Uses, URL: h.URL.Value}
	})
}

// newHosts is the hosts of the review marked new.
func newHosts(r *siteapi.BroadcastReview) []string {
	return lo.FilterMap(r.Hosts, func(h siteapi.ReviewHost, _ int) (string, bool) { return h.Host.Value, h.New })
}

// writeBody sets the body of the Acme email Broadcast id in the app, as its Owner.
func writeBody(t *testing.T, env *testhelper.TestEnv, id int64, html string) {
	t.Helper()
	writeContent(t, env, id, func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).Body = html
		testhelper.SiteEmailIn(in).Doc = siteapi.NilEditorDocument{Null: true}
	})
}

var (
	linkUse  = []siteapi.HostUse{siteapi.HostUseLink}
	imageUse = []siteapi.HostUse{siteapi.HostUseImage}
	bothUses = []siteapi.HostUse{siteapi.HostUseLink, siteapi.HostUseImage}
)

// The review lists each host once, by its exact lower-case ASCII name without a port: a subdomain
// of a Known host is new, a Unicode and an ASCII spelling are one host, and a host used by a link
// and an image is listed once as both. A link whose host is a merge tag is listed after the hosts
// with its URL as written, never new; mailto: and tel: links are absent (ADR 0132). Fixture: Acme
// knows acme.com.
func TestTheReviewListsEachHostOnceWithWhatUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastDraftID)
	writeBody(t, env, id, `<p>
		<a href="https://acme.com/a">known</a> <a href="https://ACME.com:443/b">known again</a>
		<a href="https://evil.acme.com/c">a subdomain</a>
		<a href="https://münchen.de/d">unicode</a> <a href="https://xn--mnchen-3ya.de/e">ascii</a>
		<img src="https://cdn.shopfront.io/logo.png"> <a href="https://cdn.shopfront.io/page">both</a>
		<a href="https://{{ shop_host }}/offer">per recipient</a>
		<a href="mailto:help@acme.com">mail</a> <a href="tel:+15550100">call</a>
	</p>`)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "cdn.shopfront.io", New: true, Uses: bothUses},
		{Host: "evil.acme.com", New: true, Uses: linkUse},
		{Host: "xn--mnchen-3ya.de", New: true, Uses: linkUse},
		{URL: "https://{{ shop_host }}/offer", New: false, Uses: linkUse},
	}, got)
}

// The Workspace's Sending and Tracking domains are never new, though no send made them known.
// Fixture: Acme's Sending domain mail.acme.com and its Tracking domain t.acme.com.
func TestTheSendingAndTrackingDomainsAreNeverNew(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastDraftID)
	writeBody(t, env, id, `<p><img src="https://mail.acme.com/logo.png"><a href="https://t.acme.com/r">track</a>`+
		`<a href="https://news.shopfront.io/">new</a></p>`)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.Equal(t, []reviewedHost{
		{Host: "mail.acme.com", New: false, Uses: imageUse},
		{Host: "news.shopfront.io", New: true, Uses: linkUse},
		{Host: "t.acme.com", New: false, Uses: linkUse},
	}, got)
}

// scheduleIn schedules the Acme Broadcast id in the app, as the User with email.
func scheduleIn(t *testing.T, env *testhelper.TestEnv, email string, id int64) {
	t.Helper()
	_, err := env.SiteActor(t, email).SiteBroadcastsSchedule(t.Context(),
		&siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, id)), ScheduledAt: testhelper.SiteLocal(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
}

// unschedule clears the schedule of the Acme Broadcast id, so it can be scheduled again.
func unschedule(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	_, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend).BroadcastsUnschedule(t.Context(), externalapi.BroadcastsUnscheduleParams{ID: externalapi.EntityId(id)})
	require.NoError(t, err)
}

// A Schedule by a User in the app makes the hosts its messages reach known: the next review marks
// none of them new. The URL decided per recipient stays listed, never new. A host already known
// (the fixture's acme.com) is confirmed again without a refusal, and so is every host of a second
// Schedule by another User.
func TestAScheduleInTheAppMakesItsHostsKnown(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastDraftID)
	writeBody(t, env, id, `<p><a href="https://news.shopfront.io/">read</a><img src="https://cdn.shopfront.io/i.png">`+
		`<a href="https://acme.com/">home</a><a href="https://{{ shop_host }}/">yours</a></p>`)
	before := reviewOf(t, env, id)
	require.Equal(t, []string{"cdn.shopfront.io", "news.shopfront.io"}, newHosts(before))

	scheduleIn(t, env, fixtures.OwnerJohnEmail, id)
	unschedule(t, env, id)

	after := reviewOf(t, env, id)
	assert.Empty(t, newHosts(after))
	listed := lo.Map(reviewedHosts(after), func(h reviewedHost, _ int) string { return h.Host + h.URL })
	assert.Equal(t, []string{"acme.com", "cdn.shopfront.io", "news.shopfront.io", "https://{{ shop_host }}/"}, listed)

	scheduleIn(t, env, fixtures.AdminAliceEmail, id)
	again := reviewOf(t, env, id)
	assert.Empty(t, newHosts(again))
}

// The same Schedule through a Connection with mcp:send, a Personal token or the Workspace's API
// token makes no host known (ADR 0132): an agent cannot make its own host familiar.
func TestAScheduleByATokenOrAConnectionMakesNoHostKnown(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend}
	cases := []struct {
		name   string
		bearer func(env *testhelper.TestEnv) string
	}{
		{"a connection with mcp:send", func(env *testhelper.TestEnv) string {
			return env.ConnectionBearer(t, fixtures.OwnerJohnEmail, append(scopes, apitokens.ScopeMcpSend)...)
		}},
		{"a personal token", func(env *testhelper.TestEnv) string {
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, scopes...)
		}},
		{"the workspace's api token", func(env *testhelper.TestEnv) string {
			return env.ScopedBearer(t, scopes...)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			id := int64(fixtures.BroadcastDraftID)
			writeBody(t, env, id, `<p><a href="https://news.shopfront.io/">read</a></p>`)

			_, err := env.ExternalWithToken(t, tc.bearer(env)).BroadcastsSchedule(ctx,
				&externalapi.ScheduleBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, id)), ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
				externalapi.BroadcastsScheduleParams{ID: externalapi.EntityId(id)})
			require.NoError(t, err)

			review := reviewOf(t, env, id)
			assert.Equal(t, []string{"news.shopfront.io"}, newHosts(review))
		})
	}
}

// A Test send, even by a User in the app, makes no host known.
func TestATestSendMakesNoHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastDraftID)
	writeBody(t, env, id, `<p><a href="https://news.shopfront.io/">read</a></p>`)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsTestSend(t.Context(),
		&siteapi.TestSendBroadcastInput{Email: siteapi.NewOptEmailAddress(fixtures.OwnerJohnEmail)},
		siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)

	review := reviewOf(t, env, id)
	assert.Equal(t, []string{"news.shopfront.io"}, newHosts(review))
}

// A Transactional send of a Template that links to a host makes the host known to no review.
// Fixture: Acme's Template with variables, which the Owner makes link to news.shopfront.io.
func TestATransactionalSendMakesNoHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	body := `<p><a href="https://news.shopfront.io/">read</a></p>`
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTemplatesUpdate(ctx,
		&siteapi.SiteUpdateTemplateInput{Body: siteapi.NewOptString(body)},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(fixtures.TemplateWithVariablesID)})
	require.NoError(t, err)
	_, err = env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  externalapi.EntityId(fixtures.TemplateWithVariablesID),
		Destination: "customer@shop.test",
		Variables:   externalapi.NewOptJsonObject(externalapi.JsonObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`1`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{"customer@shop.test"}, recipients)
	id := int64(fixtures.BroadcastDraftID)
	writeBody(t, env, id, body)

	review := reviewOf(t, env, id)
	assert.Equal(t, []string{"news.shopfront.io"}, newHosts(review))
}

// writeContent changes the Acme Broadcast id in the app by edit, as its Owner.
func writeContent(t *testing.T, env *testhelper.TestEnv, id int64, edit func(*siteapi.SiteUpdateBroadcastInput)) {
	t.Helper()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteBroadcastsUpdate(t.Context(), testhelper.SiteEdit(t.Context(), t, c, fixtures.AcmeID, id, edit),
		siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
}

// An SMS Broadcast's review lists the hosts of the links in its text, the new ones marked, and a
// link whose host is a merge tag as decided per recipient with its URL as written. Fixture: Acme
// knows acme.com.
func TestAnSMSReviewListsTheHostsOfItsLinks(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastSmsDraftID)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteSmsBroadcastsUpdate(t.Context(), testhelper.SiteSMSEdit(t.Context(), t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.Content.Text = `Sale today: https://shop.shopfront.io/sale?c={{ contact.id }}. Account: https://ACME.com/me ` +
			`Yours: https://{{ contact.shop }}/offer`
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "shop.shopfront.io", New: true, Uses: linkUse},
		{URL: "https://{{ contact.shop }}/offer", New: false, Uses: linkUse},
	}, got)
}

// A Telegram Broadcast's review lists the hosts of its text's links and of its buttons as links,
// and the host of its image as an image. Fixture: Acme knows acme.com.
func TestATelegramReviewListsItsLinksButtonsAndImage(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastTelegramDraftID)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteTelegramBroadcastsUpdate(t.Context(), testhelper.SiteTelegramEdit(t.Context(), t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateTelegramBroadcastInput) {
		in.Content.Text = `The <a href="https://learn.shopfront.io/sql">SQL course</a> is live, see https://acme.com/news`
		in.Content.ImageUrl = "https://cdn.shopfront.io/cover.png"
		in.Content.Buttons = []siteapi.TelegramButtonInput{{Label: "Enroll", URL: "https://enroll.shopfront.io/sql"}}
	}), siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "enroll.shopfront.io", New: true, Uses: linkUse},
		{Host: "learn.shopfront.io", New: true, Uses: linkUse},
	}, got)
}
