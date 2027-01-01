package hooks_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Sender rejection (ADR 0267) is a bounce in which the receiving side refused the sender or the
// message, not the address. The core decides it from the enhanced status code, whichever Inbound
// adapter reported the bounce, and it suppresses no one.

func feedbackBounce(id, destination, statusCode, reason string, hard bool) string {
	kind := "Transient"
	if hard {
		kind = "Permanent"
	}
	recipient := map[string]any{"emailAddress": destination, "status": statusCode, "diagnosticCode": reason}
	return sesEvent("Bounce", id, map[string]any{"bounce": sesBounceOf(kind, "General", recipient)})
}

// bounceKindsOf are the bounce kinds of the bounces the hook recorded for address.
func bounceKindsOf(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	return lo.Map(failuresFor(t, env, address), func(d sendingevents.MessageDelivery, _ int) string { return string(d.BounceKind) })
}

func TestTheKindOfABounceIsDecidedByItsStatusCode(t *testing.T) {
	for name, tc := range map[string]struct {
		code       string
		hard       bool
		wantKind   string
		suppressed bool
		inBounce   int // hard bounces the Bounce rate counts
	}{
		"5.7.26 hard": {"5.7.26", true, "sender", false, 0},
		"5.7.1 hard":  {"5.7.1", true, "sender", false, 0},
		"5.6.0 hard":  {"5.6.0", true, "sender", false, 0},
		"5.3.4 hard":  {"5.3.4", true, "sender", false, 0},
		"5.2.3 hard":  {"5.2.3", true, "sender", false, 0},
		"5.1.8 hard":  {"5.1.8", true, "sender", false, 0},
		"4.7.0 soft":  {"4.7.0", false, "sender", false, 0},
		"4.6.0 soft":  {"4.6.0", false, "sender", false, 0},
		"4.3.4 soft":  {"4.3.4", false, "sender", false, 0},
		"4.2.3 soft":  {"4.2.3", false, "sender", false, 0},
		"4.1.7 soft":  {"4.1.7", false, "sender", false, 0},
		"5.1.1 hard":  {"5.1.1", true, "hard", true, 1},
		"5.2.1 hard":  {"5.2.1", true, "hard", true, 1},
		"5.4.1 hard":  {"5.4.1", true, "hard", true, 1},
		"5.5.0 hard":  {"5.5.0", true, "hard", true, 1},
		"none hard":   {"", true, "hard", true, 1},
		"4.2.2 soft":  {"4.2.2", false, "soft", false, 0},
		"4.4.0 soft":  {"4.4.0", false, "soft", false, 0},
		"none soft":   {"", false, "soft", false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := setupComplaintRate(t)
			const address = "row@example.com"

			rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, feedbackBounce("evt", address, tc.code, "", tc.hard))

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			clock.Advance(time.Minute) // a rate's window ends before its own instant
			kinds := bounceKindsOf(t, env, address)
			isSuppressed := suppressed(t, env, address)
			rates := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
			assert.Equal(t, []string{tc.wantKind}, kinds)
			assert.Equal(t, tc.suppressed, isSuppressed)
			assert.Equal(t, tc.inBounce, rates.Bounce.Numerator, "only a hard bounce is in the Bounce rate")
		})
	}
}

func TestACodeFoundOnlyInTheDiagnosticDecidesTheKindToo(t *testing.T) {
	env := setupHooks(t)
	body := sesEvent("Bounce", "diagnostic", map[string]any{"bounce": sesBounceOf("Permanent", "General",
		map[string]any{"emailAddress": "gmail@example.com", "diagnosticCode": "550 5.7.26 unauthenticated mail"},
		map[string]any{"emailAddress": "gone@example.com", "diagnosticCode": "550 5.1.1 no such user"})})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	senderKinds := bounceKindsOf(t, env, "gmail@example.com")
	gmailSuppressed := suppressed(t, env, "gmail@example.com")
	goneSuppressed := suppressed(t, env, "gone@example.com")
	assert.Equal(t, []string{"sender"}, senderKinds)
	assert.False(t, gmailSuppressed)
	assert.True(t, goneSuppressed)
}

func TestAPermanentFivePointSevenThroughSESSuppressesNoOne(t *testing.T) {
	env := setupHooks(t)
	body := sesEvent("Bounce", "s1", map[string]any{"bounce": sesBounceOf("Permanent", "General",
		map[string]any{"emailAddress": "ses-sender@example.com", "status": "5.7.26"},
		map[string]any{"emailAddress": "ses-dead@example.com", "status": "5.1.1"},
		sesRecipient("ses-none@example.com"))})

	rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	kinds := bounceKindsOf(t, env, "ses-sender@example.com")
	senderSuppressed := suppressed(t, env, "ses-sender@example.com")
	deadSuppressed := suppressed(t, env, "ses-dead@example.com")
	noneSuppressed := suppressed(t, env, "ses-none@example.com")
	assert.Equal(t, []string{"sender"}, kinds)
	assert.False(t, senderSuppressed)
	assert.True(t, deadSuppressed)
	assert.True(t, noneSuppressed)
}

func TestAPermanentFivePointSevenThroughMailgunSuppressesNoOne(t *testing.T) {
	for _, tc := range []struct {
		name, description, kind string
		suppressed              bool
	}{
		{"a Sender rejection", "550 5.7.26 not authenticated", "sender", false},
		{"a dead address", "550 5.1.1 no such user", "hard", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			data := mailgunData("failed", "m1", "permanent", "mg@example.com", "")
			data["delivery-status"] = map[string]any{"description": tc.description}

			rec := mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, wireJSON(data))

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			kinds := bounceKindsOf(t, env, "mg@example.com")
			isSuppressed := suppressed(t, env, "mg@example.com")
			assert.Equal(t, []string{tc.kind}, kinds)
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

func TestPostmarkBlockedIsASenderRejection(t *testing.T) {
	env := setupHooks(t)
	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, postmarkBody("Bounce", "301", "Blocked", "blocked@example.com"))
	require.Equal(t, http.StatusOK, rec.Code)

	kinds := bounceKindsOf(t, env, "blocked@example.com")
	isSuppressed := suppressed(t, env, "blocked@example.com")
	assert.Equal(t, []string{"sender"}, kinds)
	assert.False(t, isSuppressed)
}

// Relayworks holds four Sender rejections of the address over the last eight days
// (fixtures/events.yml): a fifth suppresses no one and counts into no Soft bounce run.
func TestARepeatedSenderRejectionNeverSuppresses(t *testing.T) {
	for _, tc := range []struct{ code, address string }{
		{"5.7.1", "repeat-571@example.com"},
		{"4.2.3", "repeat-423@example.com"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			env, _ := setupPreviewHooks(t)
			body := wireJSON(map[string]any{"RecordType": "Bounce", "ID": json.Number("404"), "Type": "Unknown", "Email": tc.address, "Details": "552 " + tc.code + " refused"})

			rec := postmarkPost(t, env, fixtures.IntegrationRelayworksPostmarkIngestKey, postmarkUser, postmarkToken, body)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			facts := failuresFor(t, env, tc.address)
			kinds := lo.Map(facts, func(fact sendingevents.MessageDelivery, _ int) string { return string(fact.BounceKind) })
			counted := lo.Map(facts, func(fact sendingevents.MessageDelivery, _ int) bool { return !fact.EmailRunAt.IsZero() })
			reasons := softRunReasons(t, env, tc.address)
			assert.Equal(t, []string{"sender"}, kinds)
			assert.Equal(t, []bool{false}, counted)
			assert.Empty(t, reasons)
		})
	}
}

func TestAPermanentFivePointSevenThroughSESSNSSuppressesNoOne(t *testing.T) {
	signer := newSNSSigner(t)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }), testhelper.WithSNSCertificates(signer))
	message := wireJSON(map[string]any{
		"notificationType": "Bounce", "mail": sesSource,
		"bounce": sesBounceOf("Permanent", "General",
			map[string]any{"emailAddress": "sns-sender@example.com", "status": "5.7.26"},
			map[string]any{"emailAddress": "sns-dead@example.com", "status": "5.1.1"},
			sesRecipient("sns-none@example.com")),
	})

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, signer.notification(t, "sns-5726", message))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	kinds := bounceKindsOf(t, env, "sns-sender@example.com")
	senderSuppressed := suppressed(t, env, "sns-sender@example.com")
	deadSuppressed := suppressed(t, env, "sns-dead@example.com")
	noneSuppressed := suppressed(t, env, "sns-none@example.com")
	assert.Equal(t, []string{"sender"}, kinds)
	assert.False(t, senderSuppressed)
	assert.True(t, deadSuppressed)
	assert.True(t, noneSuppressed)
}

// A Sender rejection is counted over sent beside the Bounce rate, a temporary code and a
// permanent one alike, and leaves the Bounce rate as it was (ADR 0267). The sends are the
// fixtures' (see hooks_degraded_item_test.go): 220 from codebasics.dev and 201 from
// mail.acme.com.
func TestSenderRejectionsRaiseTheirOwnFigureAndLeaveTheBounceRateAlone(t *testing.T) {
	env, clock := setupRejections(t)
	body := rejectionOf(
		rejected([]string{"perm@example.com"}, "5.7.26", ""),
		rejected([]string{"temp@example.com"}, "4.7.0", ""),
		rejected([]string{"dead@example.com"}, "5.1.1", ""))

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	clock.Advance(time.Minute) // a rate's window ends before its own instant
	own := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
	other := ratesOfDomain(t, env, fixtures.SendingDomainVerifiedDomain)
	assert.Equal(t, 2, own.SenderRejection.Numerator)
	assert.Equal(t, 220, own.SenderRejection.Denominator)
	assert.Equal(t, 1, own.Bounce.Numerator, "only the hard bounce is in the Bounce rate")
	assert.Equal(t, 220, own.Bounce.Denominator, "over sent, like the Bounce rate")
	assert.Equal(t, 201, other.SenderRejection.Denominator, "the other domain's own sends")
	assert.Equal(t, 0, other.SenderRejection.Numerator, "a rejection is its own Sending domain's only")
	assert.Equal(t, 0, other.Bounce.Numerator)
}

func TestADomainWithNoSendsHasNoSenderRejectionRate(t *testing.T) {
	env := setupHooks(t)
	sender := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	params := externalapi.SendingDomainRatesListParams{WindowDays: externalapi.NewOptInt32(1)}

	res, err := sender.SendingDomainRatesList(t.Context(), params)

	require.NoError(t, err)
	rates, ok := lo.Find(res.Items, func(r externalapi.SendingDomainRatesResource) bool {
		return r.Domain == fixtures.SendingDomainCodebasicsDomain
	})
	require.True(t, ok)
	assert.Equal(t, int32(0), rates.SenderRejectionRate.Denominator)
	assert.True(t, rates.SenderRejectionRate.Rate.Null)
}

// A Test send leaves no figure: neither its Sender rejection nor its hard bounce moves a rate.
// Its hard bounce still suppresses the address, which does not exist. The Test send's mail echoes
// the metadata the notice carries here (internal/infra/messaging/mime_test.go).
func TestATestSendsBounceMovesNoRate(t *testing.T) {
	for _, tc := range []struct {
		name, details, kind string
		suppressed          bool
	}{
		{"a Sender rejection", "552 5.7.1 refused", "sender", false},
		{"a hard bounce", "550 5.1.1 no such user", "hard", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock := setupPreviewHooks(t)
			body := wireJSON(map[string]any{
				"ID": 43, "RecordType": "Bounce", "Type": "HardBounce", "Email": "preview@example.com", "From": "News <hello@codebasics.dev>",
				"Details": tc.details, "Metadata": map[string]any{"sphericon-origin": "test"},
			})
			before := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)

			rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			clock.Advance(time.Minute) // a rate's window ends before its own instant
			got := failuresFor(t, env, "preview@example.com")
			actions := deliveryActions(got)
			require.Equal(t, []string{systemevent.EmailBounced}, actions)
			assert.Equal(t, "test", string(got[0].Surface))
			assert.Equal(t, tc.kind, string(got[0].BounceKind))
			isSuppressed := suppressed(t, env, "preview@example.com")
			assert.Equal(t, tc.suppressed, isSuppressed)
			after := ratesOfDomain(t, env, fixtures.SendingDomainCodebasicsDomain)
			assert.Equal(t, before.Bounce.Numerator, after.Bounce.Numerator)
			assert.Equal(t, before.SenderRejection.Numerator, after.SenderRejection.Numerator)
		})
	}
}
