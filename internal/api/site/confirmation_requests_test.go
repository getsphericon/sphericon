package site_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// queuedEmails are the addresses queued events name, in the order they were published.
func queuedEmails(messages []testhelper.QueuedMessage) []any {
	return lo.Map(messages, func(m testhelper.QueuedMessage, _ int) any { return m.Data["email"] })
}

// confirmLinkToken is the token of the confirmation link in a message.
var confirmLinkToken = regexp.MustCompile(`/e/confirm/([A-Za-z0-9_\-.]+)`)

// A Member sends a Contact the confirmation email from its page in the frontend (ADR 0013). SqConfirmer writes
// no button label or closing line: the English defaults go out (ADR 0381).
func TestAMemberSendsAConfirmationRequestFromTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SqMemberEmail)
	params := siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: eid(fixtures.SqConfirmerID), ContactID: eid(fixtures.ContactSqConfirmerAliceID)}

	request, err := member.SiteConfirmationRequestsCreate(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConfirmationRequestOutcomeSent, request.Outcome)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, recipients)
	const closing = "If you did not ask for this, ignore this email: nothing happens, and you will not receive email from " + fixtures.SqConfirmerName + "."
	assert.Contains(t, mail[0].HTML, ">Confirm my address</a>")
	assert.Contains(t, mail[0].HTML, closing)
	assert.Contains(t, mail[0].Text, "Confirm my address")
	assert.Contains(t, mail[0].Text, closing)
}

// The button label and closing line a Workspace saved are the ones its confirmation email carries.
func TestAConfirmationEmailCarriesTheSavedButtonLabelAndClosingLine(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: eid(fixtures.GreenlightID), ContactID: eid(fixtures.ContactGreenlightZoeID)}

	_, err := fern.SiteConfirmationRequestsCreate(t.Context(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactGreenlightZoeEmail}, recipients)
	assert.Regexp(t, confirmLinkToken, mail[0].HTML)
	assert.Contains(t, mail[0].HTML, ">Yes, sign me up ☃</a>")
	assert.Contains(t, mail[0].HTML, "Not you, Zoé? Do nothing.")
	assert.Contains(t, mail[0].Text, "Yes, sign me up ☃")
	assert.Contains(t, mail[0].Text, "Not you, Zoé? Do nothing.")
}

// The page of an expired link is in the Workspace's brand, read now.
func TestThePageOfAnExpiredLinkIsInTheWorkspacesBrand(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsReadParams{Token: env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: fixtures.ContactSqConfirmerLeftEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLeftID,
	})}

	page, err := person.SitePublicConfirmationsRead(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, page.Expired)
	assert.Equal(t, fixtures.SqConfirmerName, page.WorkspaceName)
	assert.Equal(t, "#0a7d5a", page.Brand.AccentColor, "SqConfirmer's Brand kit")
}

// The page of an expired link offers a new one, a request the person makes: an opt-out of everything does not
// stop it (ADR 0013). It answers "confirmed" only when nothing is left to confirm (ADR 0428): the person whose
// address is not verified gets a new link though they consented before.
func TestTheRenewalOfAnExpiredLink(t *testing.T) {
	for name, tc := range map[string]struct {
		contact    int64
		address    string
		outcome    siteapi.ConfirmationRequestOutcome
		recipients []string
	}{
		"left everything": {
			fixtures.ContactSqConfirmerLeftID, fixtures.ContactSqConfirmerLeftEmail,
			siteapi.ConfirmationRequestOutcomeSent, []string{fixtures.ContactSqConfirmerLeftEmail},
		},
		"confirmed and not verified": {
			fixtures.ContactSqConfirmerUnverifiedID, fixtures.ContactSqConfirmerUnverifiedEmail,
			siteapi.ConfirmationRequestOutcomeSent, []string{fixtures.ContactSqConfirmerUnverifiedEmail},
		},
		"confirmed and verified": {
			fixtures.ContactSqConfirmerConfirmedID, fixtures.ContactSqConfirmerConfirmedEmail,
			siteapi.ConfirmationRequestOutcomeAlreadyConfirmed, []string{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			person := env.SiteAnonymous(t)
			params := siteapi.SitePublicConfirmationsCreateRenewalParams{Token: env.ExpiredConfirmToken(t, linktarget.Confirmation{
				Destination: tc.address, WorkspaceID: fixtures.SqConfirmerID, ContactID: tc.contact,
			})}

			renewed, err := person.SitePublicConfirmationsCreateRenewal(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.outcome, renewed.Outcome)
			env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
			recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
			assert.Equal(t, tc.recipients, recipients)
		})
	}
}

// The person's request says nothing about an address: one the link's Contact no longer has, a suppressed one,
// and one over its limit are answered as accepted, and get no email. Only a Suppression stops a person's
// request, so the reason the next one gives is the Suppression's for the suppressed address alone.
func TestTheRenewalSaysNothingAboutTheAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		link   linktarget.Confirmation
		reason skipreason.Reason
	}{
		"no longer the contact's": {
			link: linktarget.Confirmation{Destination: "someone.else@example.com", WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID},
		},
		"suppressed": {
			link:   linktarget.Confirmation{Destination: fixtures.ContactSqConfirmerBouncedEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerBouncedID},
			reason: skipreason.Suppressed,
		},
		// Rae's address has had the three confirmation emails of the day (fixtures).
		"over its limit": {
			link: linktarget.Confirmation{Destination: fixtures.ContactSqConfirmerRaeEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerRaeID},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			person := env.SiteAnonymous(t)
			params := siteapi.SitePublicConfirmationsCreateRenewalParams{Token: env.ExpiredConfirmToken(t, tc.link)}

			renewed, err := person.SitePublicConfirmationsCreateRenewal(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConfirmationRequestOutcomeSent, renewed.Outcome)
			queued := env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind())
			assert.Empty(t, queued)
			decision, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.SqConfirmerID), eligibility.CheckInput{
				Channel: channels.Email, Destination: tc.link.Destination, Mode: eligibility.ConfirmationByPerson(),
			})
			require.NoError(t, err)
			assert.Equal(t, tc.reason, decision.Reason)
		})
	}
}

// A token that is no link of ours is a 400 on the page.
func TestTheConfirmationPageOfAnInvalidToken(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)

	_, err := person.SitePublicConfirmationsRead(t.Context(), siteapi.SitePublicConfirmationsReadParams{Token: "garbage"})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
