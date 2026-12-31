package site_test

import (
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// queuedEmails are the addresses queued events name, in the order they were published.
func queuedEmails(messages []testhelper.QueuedMessage) []any {
	return lo.Map(messages, func(m testhelper.QueuedMessage, _ int) any { return m.Data["email"] })
}

// jobRowIDs are the ids of queued jobs, in their order.
func jobRowIDs(rows []*rivertype.JobRow) []int64 {
	return lo.Map(rows, func(row *rivertype.JobRow, _ int) int64 { return row.ID })
}

// confirmLinkToken is the token of the confirmation link in a message.
var confirmLinkToken = regexp.MustCompile(`/e/confirm/([A-Za-z0-9_\-.]+)`)

// A Member sends a Contact the confirmation email from its page in the frontend (ADR 0013).
func TestAMemberSendsAConfirmationRequestFromTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.SiteActor(t, fixtures.SqMemberEmail).SiteConfirmationRequestsCreate(t.Context(),
		siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactSqConfirmerAliceID)})
	require.NoError(t, err)
	assert.Equal(t, &siteapi.ConfirmationRequestResult{Outcome: siteapi.ConfirmationRequestOutcomeSent}, res)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	assert.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, recipients)
	// SqConfirmer writes no button label or closing line: the English defaults go out (ADR 0381).
	const closing = "If you did not ask for this, ignore this email: nothing happens, and you will not receive email from " + fixtures.SqConfirmerName + "."
	assert.Contains(t, mail[0].HTML, ">Confirm my address</a>")
	assert.Contains(t, mail[0].HTML, closing)
	assert.Contains(t, mail[0].Text, "Confirm my address")
	assert.Contains(t, mail[0].Text, closing)
}

// The button label and closing line a Workspace saves are the ones its confirmation email carries.
func TestAConfirmationEmailCarriesTheSavedButtonLabelAndClosingLine(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	// test writes: saving the two texts is under test with the email that goes out with them.
	_, err := setUpConfirmationEmailIn(t, owner, fixtures.SqConfirmerID, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: "hello@codebasics.dev", ButtonLabel: siteapi.NewOptString("Yes, sign me up ☃"), Closing: siteapi.NewOptString("Not you, Zoé? Do nothing."),
	})
	require.NoError(t, err)

	_, err = owner.SiteConfirmationRequestsCreate(t.Context(),
		siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactSqConfirmerAliceID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, recipients)
	require.Regexp(t, confirmLinkToken, mail[0].HTML)
	assert.Contains(t, mail[0].HTML, ">Yes, sign me up ☃</a>")
	assert.Contains(t, mail[0].HTML, "Not you, Zoé? Do nothing.")
	assert.Contains(t, mail[0].Text, "Yes, sign me up ☃")
	assert.Contains(t, mail[0].Text, "Not you, Zoé? Do nothing.")
}

func TestAQueuedConfirmationRenewalDoesNotFollowTheContactToANewAddress(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	member := env.SiteActor(t, fixtures.SqMemberEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	contactID := testhelper.EID[siteapi.EntityID](fixtures.ContactSqConfirmerAliceID)

	// test writes: send a real confirmation email and renew its link after expiry.
	_, err := member.SiteConfirmationRequestsCreate(ctx, siteapi.SiteConfirmationRequestsCreateParams{
		WorkspaceID: workspaceID, ContactID: contactID,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, testhelper.MailRecipients(mail))
	token, err := lo.Nth(confirmLinkToken.FindStringSubmatch(mail[0].HTML), 1)
	require.NoError(t, err, "the first email carries a confirmation link")

	clock.Advance(8 * 24 * time.Hour)
	renewed, err := env.SiteAnonymous(t).SitePublicConfirmationsCreateRenewal(ctx, siteapi.SitePublicConfirmationsCreateRenewalParams{Token: token})
	require.NoError(t, err)
	require.Equal(t, siteapi.ConfirmationRequestOutcomeSent, renewed.Outcome)

	// test writes: the address change after the person's request is the transition under test.
	body := testhelper.SiteContactEdit(ctx, t, member, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = "changed@example.com"
	})
	_, err = member.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceID: workspaceID, ContactID: contactID})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// The page of an expired link offers a new one, a request the person makes: an opt-out of
// everything does not stop it, and confirming the new link lifts that opt-out and records the
// Confirmation (ADR 0013). The page is in the Workspace's brand, read now.
func TestTheRenewalOfAnExpiredLinkReachesAnAddressThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)
	expired := env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: fixtures.ContactSqConfirmerLeftEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLeftID,
	})

	page, err := anon.SitePublicConfirmationsRead(ctx, siteapi.SitePublicConfirmationsReadParams{Token: expired})
	require.NoError(t, err)
	assert.True(t, page.Expired)
	assert.Equal(t, fixtures.SqConfirmerName, page.WorkspaceName)
	assert.Equal(t, "#0a7d5a", page.Brand.AccentColor, "SqConfirmer's Brand kit")

	renewed, err := anon.SitePublicConfirmationsCreateRenewal(ctx, siteapi.SitePublicConfirmationsCreateRenewalParams{Token: expired})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConfirmationRequestOutcomeSent, renewed.Outcome)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, recipients, "the opt-out of everything does not stop the person's request")
	link := confirmLinkToken.FindStringSubmatch(mail[0].HTML)
	token, err := lo.Nth(link, 1)
	require.NoError(t, err, "the mail carries a confirmation link")

	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)
	d, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.SqConfirmerID), eligibility.CheckInput{
		Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	resubscribed := env.QueuedMessages(t, systemevent.EmailResubscribed)
	confirmed := env.QueuedMessages(t, systemevent.EmailConfirmed)
	assert.True(t, d.Eligible, "the opt-out is lifted")
	assert.Equal(t, []any{fixtures.ContactSqConfirmerLeftEmail}, queuedEmails(resubscribed))
	assert.Equal(t, []any{fixtures.ContactSqConfirmerLeftEmail}, queuedEmails(confirmed))
}

// The page of an expired link answers "confirmed" only when nothing is left to confirm (ADR 0428): the
// person whose address is not verified gets a new link though they consented before.
func TestTheRenewalReachesAConfirmedAddressThatIsNotVerified(t *testing.T) {
	cases := map[string]struct {
		contact    int64
		address    string
		outcome    siteapi.ConfirmationRequestOutcome
		recipients []string
	}{
		"not verified": {
			fixtures.ContactSqConfirmerUnverifiedID, fixtures.ContactSqConfirmerUnverifiedEmail,
			siteapi.ConfirmationRequestOutcomeSent, []string{fixtures.ContactSqConfirmerUnverifiedEmail},
		},
		"verified": {
			fixtures.ContactSqConfirmerConfirmedID, fixtures.ContactSqConfirmerConfirmedEmail,
			siteapi.ConfirmationRequestOutcomeAlreadyConfirmed, []string{},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := env.ExpiredConfirmToken(t, linktarget.Confirmation{Destination: tc.address, WorkspaceID: fixtures.SqConfirmerID, ContactID: tc.contact})

			renewed, err := env.SiteAnonymous(t).SitePublicConfirmationsCreateRenewal(t.Context(), siteapi.SitePublicConfirmationsCreateRenewalParams{Token: token})
			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

			assert.Equal(t, tc.outcome, renewed.Outcome)
			assert.Equal(t, tc.recipients, testhelper.MailRecipients(env.CustomerMail.Messages()))
		})
	}
}

// The person's request says nothing about an address: one the link's Contact no longer has, a
// suppressed one, and one over its limit are answered as accepted, and get no email.
func TestTheRenewalSaysNothingAboutTheAddress(t *testing.T) {
	cases := map[string]linktarget.Confirmation{
		"no longer the contact's": {
			Destination: "someone.else@example.com", WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID,
		},
		"suppressed": {Destination: fixtures.ContactSqConfirmerBouncedEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerBouncedID},
		// Rae's address has had the three confirmation emails of the day (fixtures).
		"over its limit": {Destination: fixtures.ContactSqConfirmerRaeEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerRaeID},
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())

			token := env.ExpiredConfirmToken(t, target)

			renewed, err := env.SiteAnonymous(t).SitePublicConfirmationsCreateRenewal(t.Context(), siteapi.SitePublicConfirmationsCreateRenewalParams{Token: token})
			require.NoError(t, err)
			after := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
			assert.Equal(t, siteapi.ConfirmationRequestOutcomeSent, renewed.Outcome)
			assert.Equal(t, jobRowIDs(before), jobRowIDs(after), "nothing more is queued")
		})
	}
}

// A token that is no link of ours is a 400 on the page.
func TestTheConfirmationPageOfAnInvalidToken(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SitePublicConfirmationsRead(t.Context(), siteapi.SitePublicConfirmationsReadParams{Token: "garbage"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
