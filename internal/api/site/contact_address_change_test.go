package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// A member who changes a Contact's email in the editor leaves the new address with the opt-outs of
// the old one, recorded as the old address's were made (ADR 0265, ADR 0270).
func TestSiteContactsUpdateCarriesTheOptOutsToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageOptedOutBroadcastsID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Email = "moved@vantage.test"

	contact, err := vera.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "moved@vantage.test", contact.Email)
	carried, err := scoped.New(env.DB, fixtures.VantageID).Unsubscribe().Query().Where(unsubscribe.Destination("moved@vantage.test")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendingsource.KindBroadcasts, carried.SendingSource)
	assert.Equal(t, new(unsubscribevia.Manual), carried.Via)
}

// ADR 0274, ADR 0428: a Member who replaces the address of a Contact who confirmed, in a Workspace
// that sends marketing email only to a Verified address, moves the consent to the new address, which gets
// marketing once it is verified.
func TestSiteContactsUpdateCarriesTheConsentAndNotTheVerification(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.SqConfirmerID), ContactID: eid(fixtures.ContactSqConfirmerConfirmedID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Email = "moved@sqconfirmer.test"

	contact, err := owner.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, contact.EmailVerification.Null)
	workspace := scoped.New(env.DB, fixtures.SqConfirmerID)
	carried, err := workspace.Confirmation().Query().Where(confirmation.Destination("moved@sqconfirmer.test")).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, carried, "the consent follows the person")
	next, err := eligibility.New().Check(t.Context(), workspace, eligibility.CheckInput{
		Channel: channels.Email, Destination: "moved@sqconfirmer.test", Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, next)
	// The carried Confirmation is history: no Automation is evaluated for it and no webhook is queued.
	evaluated, delivered := consumedEvents(t, env)
	assert.Equal(t, []string{"contact.field_changed"}, lo.Uniq(evaluated))
	assert.Equal(t, []string{"audit.entry", "contact.field_changed"}, lo.Uniq(delivered))
}

// The control of the test above: an ordinary Confirmation, the person's own click on the link in the
// confirmation email, does queue the evaluation of the Automations and the webhook delivery.
func TestSitePublicConfirmationsPerformQueuesTheAutomationAndTheWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: lee.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	evaluated, delivered := consumedEvents(t, env)
	confirmed := []string{"email.resubscribed", "email.confirmed", "email.verified"}
	assert.Equal(t, confirmed, evaluated)
	assert.Equal(t, confirmed, delivered)
}

// consumedEvents are the names of the events queued for the Automations and for the webhook endpoints.
func consumedEvents(t *testing.T, env *testhelper.TestEnv) (evaluated, delivered []string) {
	t.Helper()
	evaluated = lo.Map(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(row *ent.Event, _ int) string { return row.Action })
	delivered = lo.Map(env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()), func(e events.Envelope, _ int) string { return e.Name })
	return evaluated, delivered
}
