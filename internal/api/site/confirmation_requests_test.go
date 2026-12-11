package site_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

// A Member sends a Contact the confirmation email from its page in the console (ADR 0013).
func TestAMemberSendsAConfirmationRequestFromTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	env.SetUpAcmeConfirmationEmail(t)

	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteConfirmationRequestsCreate(t.Context(),
		siteapi.SiteConfirmationRequestsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteConfirmationRequestsCreateAccepted{Status: siteapi.ConfirmationRequestStatusAccepted}, res)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, recipients)
}

// The page of an expired link offers a new one, a request the person makes: an opt-out of
// everything does not stop it, and confirming the new link lifts that opt-out and records the
// Confirmation (ADR 0013). The page is in the Workspace's brand, read now.
func TestTheRenewalOfAnExpiredLinkReachesAnAddressThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.SetUpAcmeConfirmationEmail(t)
	env.UnsubscribeFromEverything(ctx, fixtures.ContactAliceEmail)
	anon := env.SiteAnonymous(t)
	expired := env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})

	page, err := anon.SitePublicConfirmationsRead(ctx, siteapi.SitePublicConfirmationsReadParams{Token: expired})
	require.NoError(t, err)
	assert.True(t, page.Expired)
	assert.Equal(t, fixtures.AcmeName, page.WorkspaceName)
	assert.Equal(t, "#1a73e8", page.Brand.AccentColor, "Acme's Brand kit")

	renewed, err := anon.SitePublicConfirmationsRenew(ctx, siteapi.SitePublicConfirmationsRenewParams{Token: expired})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConfirmationRequestStatusAccepted, renewed.Status)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, recipients, "the opt-out of everything does not stop the person's request")
	link := confirmLinkToken.FindStringSubmatch(mail[0].HTML)
	token, err := lo.Nth(link, 1)
	require.NoError(t, err, "the mail carries a confirmation link")

	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)
	d, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	resubscribed := env.QueuedMessages(t, systemevent.EmailResubscribed)
	confirmed := env.QueuedMessages(t, systemevent.MarketingConfirmed)
	assert.True(t, d.Eligible, "the opt-out is lifted")
	assert.Equal(t, []any{fixtures.ContactAliceEmail}, queuedEmails(resubscribed))
	assert.Equal(t, []any{fixtures.ContactAliceEmail}, queuedEmails(confirmed))
}

// The person's request says nothing about an address: one the link's Contact no longer has, a
// suppressed one, and one over its limit are answered as accepted, and get no email.
func TestTheRenewalSaysNothingAboutTheAddress(t *testing.T) {
	cases := map[string]struct {
		before func(t *testing.T, env *testhelper.TestEnv)
		target linktarget.Confirmation
	}{
		"no longer the contact's": {func(*testing.T, *testhelper.TestEnv) {}, linktarget.Confirmation{
			Destination: "someone.else@example.com", WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		}},
		"suppressed": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			env.SuppressDestination(t.Context(), fixtures.ContactAliceEmail)
		}, linktarget.Confirmation{Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID}},
		"over its limit": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			for range 3 {
				_, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteConfirmationRequestsCreate(t.Context(),
					siteapi.SiteConfirmationRequestsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)})
				require.NoError(t, err)
			}
		}, linktarget.Confirmation{Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.SetUpAcmeConfirmationEmail(t)
			tc.before(t, env)
			before := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())

			token := env.ExpiredConfirmToken(t, tc.target)

			renewed, err := env.SiteAnonymous(t).SitePublicConfirmationsRenew(t.Context(), siteapi.SitePublicConfirmationsRenewParams{Token: token})
			require.NoError(t, err)
			after := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
			assert.Equal(t, siteapi.ConfirmationRequestStatusAccepted, renewed.Status)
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
