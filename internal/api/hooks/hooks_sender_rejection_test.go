package hooks_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Sender rejection (ADR 0267) is a bounce in which the receiving side refused the sender or the
// message, not the address. The core decides it from the enhanced status code, whichever Inbound
// adapter reported the bounce, and it suppresses no one.

func genericBounce(id, destination, statusCode, reason string, hard bool) string {
	body := `{"id":"` + id + `","destination":"` + destination + `","kind":"bounce","hard":` + strconv.FormatBool(hard) + `,"sending_domain":"codebasics.dev"`
	if statusCode != "" {
		body += `,"status_code":"` + statusCode + `"`
	}
	if reason != "" {
		body += `,"reason":"` + reason + `"`
	}
	return body + `}`
}

// bounceKindsOf are the bounce kinds of the bounces recorded for address, as the Events list of
// /site shows them.
func bounceKindsOf(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Email: siteapi.NewOptString(address), Action: siteapi.NewOptString(systemevent.EmailBounced),
	})
	require.NoError(t, err)
	return lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) string {
		var kind string
		require.NoError(t, json.Unmarshal(e.Properties.Value[systemevent.BounceKindProperty], &kind))
		return kind
	})
}

// isListedSuppressed is whether the Suppressions list of /site names address.
func isListedSuppressed(t *testing.T, env *testhelper.TestEnv, address string) bool {
	t.Helper()
	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return lo.ContainsBy(page.Items, func(s siteapi.SiteSuppressionResource) bool { return s.Destination == address })
}

func TestTheKindOfABounceIsDecidedByItsStatusCode(t *testing.T) {
	for name, tc := range map[string]struct {
		code       string
		hard       bool
		wantKind   string
		suppressed bool
		inBounce   int64 // hard bounces the Bounce rate counts
	}{
		"5.7.26 hard": {"5.7.26", true, systemevent.BounceKindSender, false, 0},
		"5.7.1 hard":  {"5.7.1", true, systemevent.BounceKindSender, false, 0},
		"5.6.0 hard":  {"5.6.0", true, systemevent.BounceKindSender, false, 0},
		"5.3.4 hard":  {"5.3.4", true, systemevent.BounceKindSender, false, 0},
		"5.2.3 hard":  {"5.2.3", true, systemevent.BounceKindSender, false, 0},
		"5.1.8 hard":  {"5.1.8", true, systemevent.BounceKindSender, false, 0},
		"4.7.0 soft":  {"4.7.0", false, systemevent.BounceKindSender, false, 0},
		"4.6.0 soft":  {"4.6.0", false, systemevent.BounceKindSender, false, 0},
		"4.3.4 soft":  {"4.3.4", false, systemevent.BounceKindSender, false, 0},
		"4.2.3 soft":  {"4.2.3", false, systemevent.BounceKindSender, false, 0},
		"4.1.7 soft":  {"4.1.7", false, systemevent.BounceKindSender, false, 0},
		"5.1.1 hard":  {"5.1.1", true, systemevent.BounceKindHard, true, 1},
		"5.2.1 hard":  {"5.2.1", true, systemevent.BounceKindHard, true, 1},
		"5.4.1 hard":  {"5.4.1", true, systemevent.BounceKindHard, true, 1},
		"5.5.0 hard":  {"5.5.0", true, systemevent.BounceKindHard, true, 1},
		"none hard":   {"", true, systemevent.BounceKindHard, true, 1},
		"4.2.2 soft":  {"4.2.2", false, systemevent.BounceKindSoft, false, 0},
		"4.4.0 soft":  {"4.4.0", false, systemevent.BounceKindSoft, false, 0},
		"none soft":   {"", false, systemevent.BounceKindSoft, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := setupComplaintRate(t, 1)
			const address = "row@example.com"
			rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg", genericBounce("evt", address, tc.code, "", tc.hard))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

			clock.Advance(time.Minute) // a rate's window ends before its own instant
			kinds := bounceKindsOf(t, env, address)
			isSuppressed := isListedSuppressed(t, env, address)
			hardBounces := apiCodebasicsRates(t, env).BounceRate.Numerator
			assert.Equal(t, []string{tc.wantKind}, kinds)
			assert.Equal(t, tc.suppressed, isSuppressed)
			assert.Equal(t, tc.inBounce, int64(hardBounces), "only a hard bounce is in the Bounce rate")
		})
	}
}

func TestACodeFoundOnlyInTheDiagnosticDecidesTheKindToo(t *testing.T) {
	env := setupHooks(t)
	body := `[` + genericBounce("a", "gmail@example.com", "", "550 5.7.26 unauthenticated mail", true) + `,` +
		genericBounce("b", "gone@example.com", "", "550 5.1.1 no such user", true) + `]`
	rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg", body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	senderKinds := bounceKindsOf(t, env, "gmail@example.com")
	gmailSuppressed := isListedSuppressed(t, env, "gmail@example.com")
	goneSuppressed := isListedSuppressed(t, env, "gone@example.com")
	assert.Equal(t, []string{systemevent.BounceKindSender}, senderKinds)
	assert.False(t, gmailSuppressed)
	assert.True(t, goneSuppressed)
}

func TestAPermanentFivePointSevenThroughSESAndMailgunSuppressesNoOne(t *testing.T) {
	env := setupHooks(t)
	sesBounce := func(recipient, status string) string {
		return `,"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"` + recipient + `"` + status + `}]}`
	}
	post := func(code int, want int) { require.Equal(t, want, code) }
	post(postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw",
		sesEvent("Bounce", "s1", sesBounce("ses-sender@example.com", `,"status":"5.7.26"`))).Code, http.StatusOK)
	post(postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw",
		sesEvent("Bounce", "s2", sesBounce("ses-dead@example.com", `,"status":"5.1.1"`))).Code, http.StatusOK)
	post(postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw",
		sesEvent("Bounce", "s3", sesBounce("ses-none@example.com", ""))).Code, http.StatusOK)
	mailgun := func(id, recipient, description string) string {
		return strings.Replace(mailgunEvent("failed", id, "permanent", recipient), `"domain"`, `"delivery-status":{"description":"`+description+`"},"domain"`, 1)
	}
	post(mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, mailgun("m1", "mg-sender@example.com", "550 5.7.26 not authenticated")).Code, http.StatusOK)
	post(mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, mailgun("m2", "mg-dead@example.com", "550 5.1.1 no such user")).Code, http.StatusOK)

	for address, want := range map[string]bool{
		"ses-sender@example.com": false, "ses-dead@example.com": true, "ses-none@example.com": true,
		"mg-sender@example.com": false, "mg-dead@example.com": true,
	} {
		isSuppressed := isListedSuppressed(t, env, address)
		assert.Equal(t, want, isSuppressed, address)
	}
	sesKinds := bounceKindsOf(t, env, "ses-sender@example.com")
	mailgunKinds := bounceKindsOf(t, env, "mg-sender@example.com")
	assert.Equal(t, []string{systemevent.BounceKindSender}, sesKinds)
	assert.Equal(t, []string{systemevent.BounceKindSender}, mailgunKinds)
}

func TestPostmarkBlockedIsASenderRejection(t *testing.T) {
	env := setupHooks(t)
	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, postmarkBody("Bounce", "301", "Blocked", "blocked@example.com"))
	require.Equal(t, http.StatusOK, rec.Code)

	kinds := bounceKindsOf(t, env, "blocked@example.com")
	isSuppressed := isListedSuppressed(t, env, "blocked@example.com")
	assert.Equal(t, []string{systemevent.BounceKindSender}, kinds)
	assert.False(t, isSuppressed)
}

func TestARepeatedSenderRejectionNeverSuppresses(t *testing.T) {
	for _, code := range []string{"5.7.1", "4.2.3"} {
		t.Run(code, func(t *testing.T) {
			clock := testhelper.NewClock(hookClock)
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			const address = "repeat@example.com"
			for i := range 5 {
				id := strconv.Itoa(400 + i)
				body := `{"RecordType":"Bounce","ID":` + id + `,"Type":"Unknown","Email":"` + address + `","Details":"552 ` + code + ` refused"}`
				rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
				clock.Advance(48 * time.Hour)
			}
			kinds := bounceKindsOf(t, env, address)
			isSuppressed := isListedSuppressed(t, env, address)
			assert.Equal(t, lo.Times(5, func(int) string { return systemevent.BounceKindSender }), kinds)
			assert.False(t, isSuppressed)
		})
	}
}

func TestAPermanentFivePointSevenThroughSESSNSSuppressesNoOne(t *testing.T) {
	signer := newSNSSigner(t)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }), testhelper.WithSNSCertificates(signer))
	message := `{"notificationType":"Bounce","mail":{"source":"hello@codebasics.dev"},"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[` +
		`{"emailAddress":"sns-sender@example.com","status":"5.7.26"},{"emailAddress":"sns-dead@example.com","status":"5.1.1"},{"emailAddress":"sns-none@example.com"}]}}`

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, signer.notification(t, "sns-5726", message))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	kinds := bounceKindsOf(t, env, "sns-sender@example.com")
	senderSuppressed := isListedSuppressed(t, env, "sns-sender@example.com")
	deadSuppressed := isListedSuppressed(t, env, "sns-dead@example.com")
	noneSuppressed := isListedSuppressed(t, env, "sns-none@example.com")
	assert.Equal(t, []string{systemevent.BounceKindSender}, kinds)
	assert.False(t, senderSuppressed)
	assert.True(t, deadSuppressed)
	assert.True(t, noneSuppressed)
}

// A Sender rejection is counted over sent beside the Bounce rate, a temporary one and a permanent
// one alike, and leaves the Bounce rate as it was (ADR 0267). The sends are the fixtures' (see
// hooks_degraded_item_test.go): 220 from codebasics.dev and 201 from mail.acme.com.
func TestSenderRejectionsRaiseTheirOwnFigureOnSiteAndAPIAndLeaveTheBounceRateAlone(t *testing.T) {
	env, clock := setupRejections(t)
	body := `[` + genericBounce("p", "perm@example.com", "5.7.26", "", true) + `,` +
		genericBounce("t", "temp@example.com", "4.7.0", "", false) + `,` +
		genericBounce("h", "dead@example.com", "5.1.1", "", true) + `]`
	postGeneric(t, env, clock, body)
	clock.Advance(time.Minute) // a rate's window ends before its own instant

	api := apiCodebasicsRates(t, env)
	site := siteCodebasicsRates(t, env)
	otherAPI := apiRatesOf(t, env, fixtures.SendingDomainVerifiedDomain)
	otherSite := siteRatesOf(t, env, fixtures.SendingDomainVerifiedDomain)

	assert.EqualValues(t, 2, api.SenderRejectionRate.Numerator)
	assert.EqualValues(t, 220, api.SenderRejectionRate.Denominator)
	assert.EqualValues(t, 1, api.BounceRate.Numerator, "only the hard bounce is in the Bounce rate")
	assert.Equal(t, api.SenderRejectionRate.Denominator, api.BounceRate.Denominator, "over sent, like the Bounce rate")
	assert.Equal(t, api.SenderRejectionRate.Numerator, site.SenderRejectionRate.Numerator)
	assert.Equal(t, api.SenderRejectionRate.Denominator, site.SenderRejectionRate.Denominator)
	assert.InDelta(t, api.SenderRejectionRate.Rate.Value, site.SenderRejectionRate.Rate.Value, 1e-12)
	assert.Equal(t, api.SenderRejectionRate.Rate.Null, site.SenderRejectionRate.Rate.Null)
	assert.InDelta(t, 2.0/220, api.SenderRejectionRate.Rate.Value, 1e-9)

	assert.EqualValues(t, 201, otherAPI.SenderRejectionRate.Denominator, "the other domain's own sends")
	assert.Zero(t, otherAPI.SenderRejectionRate.Numerator, "a rejection is its own Sending domain's only")
	assert.Zero(t, otherAPI.BounceRate.Numerator)
	assert.Equal(t, otherAPI.SenderRejectionRate.Denominator, otherSite.SenderRejectionRate.Denominator)
	assert.Zero(t, otherSite.SenderRejectionRate.Numerator)
	assert.Zero(t, otherSite.BounceRate.Numerator)
}

func TestADomainWithNoSendsHasNoSenderRejectionRate(t *testing.T) {
	env := setupHooks(t)

	api := apiCodebasicsRates(t, env)

	assert.Zero(t, api.SenderRejectionRate.Denominator)
	assert.True(t, api.SenderRejectionRate.Rate.Null)
}

// A Test send leaves no figure: neither its Sender rejection nor its hard bounce moves a rate, on
// /site and on /api. Its hard bounce still suppresses the address, which does not exist.
func TestATestSendsBounceMovesNoRate(t *testing.T) {
	for _, tc := range []struct {
		name, details, kind string
		suppressed          bool
	}{
		{"a Sender rejection", "552 5.7.1 refused", systemevent.BounceKindSender, false},
		{"a hard bounce", "550 5.1.1 no such user", systemevent.BounceKindHard, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock := setupPreviewHooks(t)
			siteBefore, apiBefore := siteCodebasicsRates(t, env), apiCodebasicsRates(t, env)
			// test writes: the test send produces the mail whose metadata the Postmark hook is asserted to recognize
			_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsTestSend(t.Context(),
				&siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"},
				siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftOnPostmarkID)})
			require.NoError(t, err)
			sent := env.CustomerMail.Messages()
			recipients := lo.Map(sent, func(mail messaging.EmailMessage, _ int) string { return mail.To })
			require.Equal(t, []string{"preview@example.com"}, recipients)
			wire, err := messaging.BuildMIME(sent[0])
			require.NoError(t, err)
			metadata := wire.GetGenHeader("X-PM-Metadata-Sphericon-Origin")
			require.Equal(t, []string{"test"}, metadata)
			body := `{"ID":43,"RecordType":"Bounce","Type":"HardBounce","Email":"preview@example.com","From":"News <hello@codebasics.dev>","Details":"` + tc.details + `","Metadata":{"sphericon-origin":"` + metadata[0] + `"}}`

			rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			clock.Advance(time.Minute) // a rate's window ends before its own instant

			got := failuresFor(t, env, "preview@example.com")
			actions := deliveryActions(got)
			require.Equal(t, []string{systemevent.EmailBounced}, actions)
			assert.Equal(t, "test", got[0].Surface)
			assert.Equal(t, tc.kind, got[0].BounceKind)
			isSuppressed := isListedSuppressed(t, env, "preview@example.com")
			assert.Equal(t, tc.suppressed, isSuppressed)
			siteAfter, apiAfter := siteCodebasicsRates(t, env), apiCodebasicsRates(t, env)
			assert.Equal(t, siteBefore, siteAfter)
			assert.Equal(t, apiBefore, apiAfter)
		})
	}
}
