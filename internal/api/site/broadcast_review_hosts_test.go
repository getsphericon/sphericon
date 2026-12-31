package site_test

import (
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/knownhost"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// reviewedHost is a host as a review shows it.
type reviewedHost struct {
	Host string
	New  bool
	Uses []siteapi.HostUse
	URL  string
}

func reviewedHosts(r *siteapi.SiteBroadcastReview) []reviewedHost {
	return lo.Map(r.Hosts, func(h siteapi.ReviewHost, _ int) reviewedHost {
		return reviewedHost{Host: h.Host.Value, New: h.New, Uses: h.Uses, URL: h.URL.Value}
	})
}

// newHosts is the hosts of the review marked new.
func newHosts(r *siteapi.SiteBroadcastReview) []string {
	return lo.FilterMap(r.Hosts, func(h siteapi.ReviewHost, _ int) (string, bool) { return h.Host.Value, h.New })
}

var (
	linkUse  = []siteapi.HostUse{siteapi.HostUseLink}
	imageUse = []siteapi.HostUse{siteapi.HostUseImage}
	bothUses = []siteapi.HostUse{siteapi.HostUseLink, siteapi.HostUseImage}
)

// knownHosts is the hosts a send confirmed for Acme, which no answer of a send shows.
func knownHosts(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	hosts, err := env.DB.Scoped(fixtures.AcmeID).KnownHost().Query().Select(knownhost.FieldHost).Strings(t.Context())
	require.NoError(t, err)
	return hosts
}

// writeContent gives the Acme draft id the content, in the shape of its Channel.
func writeContent(t *testing.T, env *testhelper.TestEnv, id int64, content broadcasts.ContentPatch) {
	t.Helper()
	// test writes: the content is what the review under test lists the hosts of
	_, err := testhelper.Module[*broadcasts.Module](env).UpdateOn(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		broadcasts.OnChannel{Channel: content.Channel(), ID: id}, broadcasts.UpdateInput{Content: content})
	require.NoError(t, err)
}

// The review lists each host once, by its exact lower-case ASCII name without a port: a subdomain
// of a Known host is new, a Unicode and an ASCII spelling are one host, and a host used by a link
// and an image is listed once as both. A link whose host is a merge tag is listed after the hosts
// with its URL as written, never new; mailto: and tel: links are absent (ADR 0132). Fixture: Acme
// knows acme.com.
func TestTheReviewListsEachHostOnceWithWhatUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewListID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "cdn.shopfront.io", New: true, Uses: bothUses},
		{Host: "evil.acme.com", New: true, Uses: linkUse},
		{Host: "xn--mnchen-3ya.de", New: true, Uses: linkUse},
		{URL: "https://{{ shop_host }}/offer", New: false, Uses: linkUse},
	}, reviewedHosts(review))
}

// The Workspace's Sending and Tracking domains are never new, though no send made them known.
// Fixture: Acme's Sending domain mail.acme.com and its Tracking domain t.acme.com.
func TestTheSendingAndTrackingDomainsAreNeverNew(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewDomainsID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []reviewedHost{
		{Host: "mail.acme.com", New: false, Uses: imageUse},
		{Host: "news.shopfront.io", New: true, Uses: linkUse},
		{Host: "t.acme.com", New: false, Uses: linkUse},
	}, reviewedHosts(review))
}

// Until a User schedules it, the hosts Acme never sent to are new in the review.
func TestTheReviewMarksTheHostsOfAnUnscheduledDraftNew(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewScheduleID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"cdn.shopfront.io", "news.shopfront.io"}, newHosts(review))
}

// A Schedule by a User in the app makes the hosts its messages reach known. A host already known (the
// fixture's acme.com) is confirmed again without a refusal.
func TestAScheduleInTheAppMakesItsHostsKnown(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewScheduleID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	known := knownHosts(t, env)
	assert.Contains(t, known, "acme.com")
	assert.Contains(t, known, "cdn.shopfront.io")
	assert.Contains(t, known, "news.shopfront.io")
}

// Every host of a second Schedule, by another User, is known already: it is confirmed again without a
// refusal.
func TestASecondScheduleOfKnownHostsIsNotRefused(t *testing.T) {
	env := testhelper.Setup(t)
	scheduleAs(t, env, johnInApp, fixtures.BroadcastReviewScheduleID)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewScheduleAgainID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	scheduled, err := alice.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}

// The next review marks none of the hosts new, of the scheduled Broadcast and of another to the same
// hosts. The URL decided per recipient stays listed, never new.
func TestTheReviewAfterAScheduleInTheAppMarksItsHostsKnown(t *testing.T) {
	for name, id := range map[string]int64{"the same Broadcast": fixtures.BroadcastReviewScheduleID, "another Broadcast": fixtures.BroadcastReviewScheduleAgainID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			scheduleAs(t, env, johnInApp, fixtures.BroadcastReviewScheduleID)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			review, err := john.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			assert.Empty(t, newHosts(review))
			listed := lo.Map(reviewedHosts(review), func(h reviewedHost, _ int) string { return h.Host + h.URL })
			assert.Equal(t, []string{"acme.com", "cdn.shopfront.io", "news.shopfront.io", "https://{{ shop_host }}/"}, listed)
		})
	}
}

// The same Schedule through an Agent connection with mcp:send, a Personal token or the Workspace's API
// token makes no host known (ADR 0132): an agent cannot make its own host familiar.
func TestAScheduleByATokenOrAnAgentConnectionMakesNoHostKnown(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend}
	for name, bearer := range map[string]func(t *testing.T, env *testhelper.TestEnv) string{
		"an agent connection with mcp:send": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend, apitokens.ScopeMcpSend)
		},
		"a personal token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, scopes...)
		},
		"the workspace's api token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, scopes...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			client := env.ExternalOverMCP(t, bearer(t, env))
			params := externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastReviewNewsID)}
			form := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}

			// test writes: the external schedule call is the operation under test: which hosts it makes known
			scheduled, err := client.EmailBroadcastsSchedule(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState)
			known := knownHosts(t, env)
			assert.NotContains(t, known, "news.shopfront.io")
		})
	}
}

// A Test send, even by a User in the app, makes no host known.
func TestATestSendMakesNoHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewNewsID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJohnEmail}

	_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
	known := knownHosts(t, env)
	assert.NotContains(t, known, "news.shopfront.io")
}

// A Transactional send of a Template that links to a host makes the host known to no review.
// Fixture: Acme's Receipt template for the review tests, whose stored body links to news.shopfront.io.
func TestATransactionalSendMakesNoHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	form := &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateReviewHostsID),
		Destination: "customer@shop.test",
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`1`)}),
	}

	// test writes: the transactional send is the operation under test: it must make no host known
	_, err := client.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, []string{"customer@shop.test"}, testhelper.MailRecipients(env.CustomerMail.Messages()))
	known := knownHosts(t, env)
	assert.NotContains(t, known, "news.shopfront.io")
}

// An SMS Broadcast's review lists the hosts of the links in its text, the new ones marked, and a
// link whose host is a merge tag as decided per recipient with its URL as written. Fixture: Acme
// knows acme.com.
func TestAnSMSReviewListsTheHostsOfItsLinks(t *testing.T) {
	env := testhelper.Setup(t)
	writeContent(t, env, fixtures.BroadcastSmsDraftID, broadcasts.SMSContentPatch{
		Text: patch.Set(`Sale today: https://shop.shopfront.io/sale?c={{ contact.id }}. Account: https://ACME.com/me ` +
			`Yours: https://{{ contact.shop }}/offer`),
	})
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "shop.shopfront.io", New: true, Uses: linkUse},
		{URL: "https://{{ contact.shop }}/offer", New: false, Uses: linkUse},
	}, reviewedHosts(review))
}

// A Telegram Broadcast's review lists the hosts of its text's links and of its buttons as links,
// and the host of its image as an image. Fixture: Acme knows acme.com.
func TestATelegramReviewListsItsLinksButtonsAndImage(t *testing.T) {
	env := testhelper.Setup(t)
	writeContent(t, env, fixtures.BroadcastTelegramDraftID, broadcasts.TelegramContentPatch{
		Text:     patch.Set(`The <a href="https://learn.shopfront.io/sql">SQL course</a> is live, see https://acme.com/news`),
		ImageURL: patch.Set("https://cdn.shopfront.io/cover.png"),
		Buttons:  patch.Set([]telegram.Button{{Label: "Enroll", URL: "https://enroll.shopfront.io/sql"}}),
	})
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: linkUse},
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "enroll.shopfront.io", New: true, Uses: linkUse},
		{Host: "learn.shopfront.io", New: true, Uses: linkUse},
	}, reviewedHosts(review))
}
