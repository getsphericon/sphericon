package external_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// confirmToken is the token of the confirmation link in a message, as its Confirm button carries it.
var confirmToken = regexp.MustCompile(`/e/confirm/([A-Za-z0-9_\-.]+)`)

// confirmationFrom is the From of SqConfirmer's confirmation email (fixtures/workspaces.yml).
const confirmationFrom = "hello@codebasics.dev"

// requester is a client of SqConfirmer that may ask for confirmation emails.
func requester(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return requesterOf(t, env, fixtures.SqConfirmerID)
}

// requesterOf is a client of the Workspace that may ask for confirmation emails.
func requesterOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeConfirmationsSend, apitokens.ScopeContactsWrite))
}

func askConfirmation(t *testing.T, c *externalapi.Client, contactID int64) (*externalapi.ConfirmationRequestResult, error) {
	t.Helper()
	// test writes: the confirmation request through /api is the operation under test: every caller asserts its answer, its refusal or the mail it sends
	return c.ConfirmationRequestsCreate(t.Context(), externalapi.ConfirmationRequestsCreateParams{ContactID: entityIDString(contactID)})
}

// An unconfirmed Contact of a Workspace that sends marketing email only to a Verified address gets one confirmation email
// from the request; following its link and pressing Confirm records a Confirmation of the double
// opt-in, and the next Broadcast reaches them (ADR 0013). SqConfirmer requires it, with its
// confirmation email set up.
func TestAConfirmationRequestMakesAnUnconfirmedContactMailable(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := requester(t, env)
	const address = fixtures.ContactSqConfirmerLateReaderEmail
	contactID := int64(fixtures.ContactSqConfirmerLateReaderID)
	audience := func() []int64 {
		s := env.DB.Scoped(fixtures.SqConfirmerID)
		p, err := eligibility.BroadcastAudience(channels.Email, 0, 0, false)
		require.NoError(t, err)
		return s.Contact().Query().Where(p).IDsX(ctx)
	}
	before := audience()
	require.NotContains(t, before, contactID, "unconfirmed")

	res, err := askConfirmation(t, c, contactID)
	require.NoError(t, err)
	assert.Equal(t, &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeSent}, res)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{address}, recipients, "one confirmation email")
	assert.Equal(t, confirmationFrom, mail[0].From.String())
	require.Regexp(t, confirmToken, mail[0].HTML, "the email carries its confirmation link")
	link := confirmToken.FindStringSubmatch(mail[0].HTML)
	// test writes: performing the confirmation through its link is the step whose audience effect the test checks
	err = env.SiteAnonymous(t).SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: link[1]})
	require.NoError(t, err)

	got := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.SqConfirmerID), confirmation.DestinationEQ(address)).OnlyX(ctx)
	after := audience()
	assert.Equal(t, provenance.DoubleOptIn, got.Provenance)
	assert.Contains(t, after, contactID, "the next Broadcast reaches them")
}

// A Contact who consented but whose address is not verified can be sent the confirmation email (ADR
// 0428), which verifies it.
func TestAConfirmationRequestReachesAConfirmedAddressThatIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := askConfirmation(t, requester(t, env), fixtures.ContactSqConfirmerUnverifiedID)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	assert.Equal(t, &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeSent}, res)
	assert.Equal(t, []string{fixtures.ContactSqConfirmerUnverifiedEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// A verified address that holds a Confirmation gets no email, and the answer says it is confirmed.
func TestAConfirmationRequestForAConfirmedAddressSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := askConfirmation(t, requester(t, env), fixtures.ContactSqConfirmerConfirmedID)
	require.NoError(t, err)
	queued := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
	assert.Equal(t, &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeAlreadyConfirmed}, res)
	assert.Empty(t, queued)
}

// The Workspace's request is refused for an address that opted out of everything or is suppressed,
// naming which, and while no confirmation email is set up (FormsHeldBack has none); none queues an email.
func TestAConfirmationRequestIsRefused(t *testing.T) {
	cases := map[string]struct {
		workspace int64
		contact   int64
		detail    string
	}{
		"no confirmation email":   {fixtures.FormsHeldBackID, fixtures.ContactFormsHeldBackKnownID, "confirmation email"},
		"opted out of everything": {fixtures.SqConfirmerID, fixtures.ContactSqConfirmerLeftID, "opted out of everything"},
		"suppressed":              {fixtures.SqConfirmerID, fixtures.ContactSqConfirmerBouncedID, "suppressed"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			_, err := askConfirmation(t, requesterOf(t, env, tc.workspace), tc.contact)
			p := testhelper.ExternalRefusal(t, err, http.StatusConflict)
			detail := strings.ToLower(p.Detail.Value)
			queued := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
			assert.Contains(t, detail, tc.detail)
			assert.Empty(t, queued)
		})
	}
}

// At most three confirmation emails reach an address in 24 hours: a fourth request is a 429 with
// Retry-After and queues nothing.
func TestAFourthConfirmationRequestInADayIsRateLimited(t *testing.T) {
	env := testhelper.Setup(t)

	// Rae's address has had its three confirmation emails of the day (fixtures).
	_, err := askConfirmation(t, requester(t, env), fixtures.ContactSqConfirmerRaeID)

	p := testhelper.ExternalRefusal(t, err, http.StatusTooManyRequests)
	queued := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
	assert.Positive(t, p.RetryAfter.Value)
	assert.Empty(t, queued, "no fourth email is queued")
}
