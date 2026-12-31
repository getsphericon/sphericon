package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A member who changes a Contact's email in the editor leaves the new address with the opt-outs of
// the old one, which the Contact's consent read names as the old address's were made (ADR 0265, ADR 0270).
func TestChangingAContactsEmailInTheEditorCarriesItsOptOutsToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	ctx := t.Context()
	id := int64(fixtures.VantageOptedOutBroadcastsID)
	form := testhelper.SiteContactEdit(ctx, t, c, fixtures.VantageID, id, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = "moved@vantage.test"
	})

	_, err := c.SiteContactsUpdate(ctx, form, siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VantageID), ContactID: idStr(id)})
	require.NoError(t, err)

	email := siteChannelOf(t, c, vantageConsentParams(id), siteapi.ChannelStateChannelEmail)
	assert.Equal(t, siteapi.ChannelStateOptedOut, email.State)
	vias := lo.Map(email.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via })
	assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaManual)}, vias)
}

// ADR 0274, ADR 0428: a Member who replaces the address of a Contact who confirmed, in a Workspace
// that sends marketing email only to a Verified address, moves the consent to the new address, which gets
// marketing once it is verified.
func TestChangingAConfirmedContactsEmailInTheEditorCarriesTheConsentAndNotTheVerification(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	ctx := t.Context()
	id := int64(fixtures.ContactSqConfirmerConfirmedID)
	s := env.DB.Scoped(fixtures.SqConfirmerID)
	check := eligibility.CheckInput{Channel: channels.Email, Destination: "moved@sqconfirmer.test", Mode: eligibility.Marketing(sendingsource.Broadcasts())}
	before, err := eligibility.New().Check(ctx, s, check)
	require.NoError(t, err)
	require.Equal(t, skipreason.AddressNotVerified, before.Reason)
	form := testhelper.SiteContactEdit(ctx, t, c, fixtures.SqConfirmerID, id, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = "moved@sqconfirmer.test"
	})

	// test writes: the editor's save that replaces the address is the operation under test
	_, err = c.SiteContactsUpdate(ctx, form, siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID), ContactID: idStr(id)})
	require.NoError(t, err)

	after, err := eligibility.New().Check(ctx, s, check)
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, after)
	carried, err := s.Confirmation().Query().Where(confirmation.Destination("moved@sqconfirmer.test")).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, carried, "the consent follows the person")
	// The carried Confirmation is history: no Automation is evaluated for it and no webhook is queued.
	for _, row := range env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.EmailConfirmed, row.Action, "no Automation starts")
	}
	for _, queued := range env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.EmailConfirmed, queued.Name, "no webhook endpoint receives it")
	}
}

// The control of the test above: an ordinary Confirmation, the person's own click on the link in the
// confirmation email, does queue the evaluation of the Automations and the webhook delivery.
func TestAnOrdinaryConfirmationQueuesItsAutomationAndItsWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)
	expired := env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: fixtures.ContactSqConfirmerLeftEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLeftID,
	})
	_, err := anon.SitePublicConfirmationsCreateRenewal(ctx, siteapi.SitePublicConfirmationsCreateRenewalParams{Token: expired})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	token := confirmLinkToken.FindStringSubmatch(env.CustomerMail.Messages()[0].HTML)[1]

	// test writes: the person's click on the confirmation link is the operation under test
	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)

	evaluated := lo.Map(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(row *ent.Event, _ int) any { return row.Action })
	assert.Contains(t, evaluated, any(systemevent.EmailConfirmed), "the Automations are evaluated for it")
	delivered := lo.Map(env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()), func(e events.Envelope, _ int) string { return e.Name })
	assert.Contains(t, delivered, systemevent.EmailConfirmed, "the webhook endpoint receives it")
}
