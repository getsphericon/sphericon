package external_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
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

// eligibleForABroadcast are the Contacts of SqConfirmer the next email Broadcast reaches.
func eligibleForABroadcast(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	p, err := eligibility.BroadcastAudience(channels.Email, 0, 0, false)
	require.NoError(t, err)
	ids, err := scoped.New(env.DB, fixtures.SqConfirmerID).Contact().Query().Where(p).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// An unconfirmed Contact of a Workspace that sends marketing email only to a Verified address gets
// one confirmation email with its link from the request (ADR 0013). SqConfirmer requires it, with
// its confirmation email set up.
func TestAConfirmationRequestMailsTheConfirmationLink(t *testing.T) {
	env := testhelper.Setup(t)
	c := requester(t, env)

	res, err := c.ConfirmationRequestsCreate(t.Context(), externalapi.ConfirmationRequestsCreateParams{
		ContactID: entityIDString(fixtures.ContactSqConfirmerLateReaderID),
	})

	require.NoError(t, err)
	assert.Equal(t, &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeSent}, res)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerLateReaderEmail}, recipients, "one confirmation email")
	assert.Equal(t, confirmationFrom, mail[0].From.String())
	found := confirmToken.FindStringSubmatch(mail[0].HTML)
	require.NotNil(t, found, "the email carries its confirmation link")
	target, err := env.Tracker.DecodeConfirm(found[1])
	require.NoError(t, err)
	assert.Equal(t, linktarget.Confirmation{
		Destination: fixtures.ContactSqConfirmerLateReaderEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLateReaderID,
	}, target, "the link Confirm is pressed on")
}

// Pressing Confirm on that link records a Confirmation of the double opt-in, and the next Broadcast
// reaches the Contact.
func TestPerformingAConfirmationMakesAnUnconfirmedContactMailable(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: fixtures.ContactSqConfirmerLateReaderEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLateReaderID,
	})
	require.NoError(t, err)
	token := confirmToken.FindStringSubmatch(link)[1]
	before := eligibleForABroadcast(t, env)

	// test writes: pressing Confirm is the operation under test
	err = env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})

	require.NoError(t, err)
	got, err := scoped.New(env.DB, fixtures.SqConfirmerID).Confirmation().Query().
		Where(confirmation.DestinationEQ(fixtures.ContactSqConfirmerLateReaderEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, provenance.DoubleOptIn, got.Provenance)
	after := eligibleForABroadcast(t, env)
	assert.NotContains(t, before, int64(fixtures.ContactSqConfirmerLateReaderID), "unconfirmed")
	assert.Contains(t, after, int64(fixtures.ContactSqConfirmerLateReaderID), "the next Broadcast reaches them")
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
