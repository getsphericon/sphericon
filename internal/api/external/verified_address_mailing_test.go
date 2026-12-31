package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

const (
	verifiedAddress   = "verified@addresses.test"
	unverifiedAddress = "unverified@addresses.test"
)

// addVerifiedAndNot adds two Contacts through /api: one its server says is verified, one it says is not.
func addVerifiedAndNot(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	for address, verified := range map[externalapi.EmailAddress]bool{verifiedAddress: true, unverifiedAddress: false} {
		added := upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress(address), EmailVerified: externalapi.NewOptBool(verified)})
		require.Equal(t, externalapi.ContactBatchStatusCreated, added.Status)
	}
}

// requireVerifiedAddress turns Acme's verified address rule on, as its owner does in the console.
func requireVerifiedAddress(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the rule is what the callers' sends are held to
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesSetVerifiedAddressRule(t.Context(),
		&siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: true},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// mailedOf are the two addresses the fake sender took mail for.
func mailedOf(env *testhelper.TestEnv) []string {
	return lo.Intersect([]string{verifiedAddress, unverifiedAddress}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// mailOnCart publishes an Automation that mails whoever left a cart, records the Event of both
// addresses and works what it queues. It returns the Automation.
func mailOnCart(t *testing.T, env whatsAppEnv) externalapi.EntityID {
	t.Helper()
	c := automationClient(t, env)
	a := createAutomation(t.Context(), t, c, testhelper.ExternalTrigger("cart_abandoned"), emailStep(t, "Still there?"))
	err := publishAutomation(t.Context(), c, a)
	require.NoError(t, err)
	// test writes: the Events enroll the two Contacts, and each caller asserts what the step did.
	err = testhelper.RecordEvents(t.Context(), env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(verifiedAddress)},
			{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(unverifiedAddress)},
		},
	})
	require.NoError(t, err)
	runTriggered(t, env)
	return a.ID
}

// draftNews creates an email Broadcast to all of Acme's Contacts.
func draftNews(t *testing.T, env *testhelper.TestEnv) externalapi.EntityID {
	t.Helper()
	// test writes: the Broadcast is what each caller sends
	made, err := testhelper.CreateEmailBroadcast(t.Context(), env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite), &externalapi.CreateEmailBroadcastInput{
		Name: "Spring news", SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{
			Subject: externalapi.NewOptString("Spring"), Doc: testhelper.ParagraphDocument[[]externalapi.EmailBlock]("Spring"),
		}),
	})
	require.NoError(t, err)
	return made.Response.ID
}

// With the rule on an Automation skips an address nobody verified, with a reason of its own (ADR 0428).
func TestAnAutomationSkipsAnUnverifiedAddressWithTheRuleOn(t *testing.T) {
	env := connectWhatsApp(t)
	addVerifiedAndNot(t, env.TestEnv)
	requireVerifiedAddress(t, env.TestEnv)

	messages := messagesOf(t, env, mailOnCart(t, env))

	assert.ElementsMatch(t, []string{"email sent ", "email skipped address_not_verified"}, messages)
	assert.Equal(t, []string{verifiedAddress}, mailedOf(env.TestEnv))
}

// With the rule off nobody is held back for it, one sent with `emailVerified: false` included.
func TestAnAutomationMailsAnUnverifiedAddressWithTheRuleOff(t *testing.T) {
	env := connectWhatsApp(t)
	addVerifiedAndNot(t, env.TestEnv)

	messages := messagesOf(t, env, mailOnCart(t, env))

	assert.Equal(t, []string{"email sent ", "email sent "}, messages)
	assert.ElementsMatch(t, []string{verifiedAddress, unverifiedAddress}, mailedOf(env.TestEnv))
}

// With the rule on a Broadcast's audience leaves an unverified address out.
func TestABroadcastLeavesAnUnverifiedAddressOutWithTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)
	addVerifiedAndNot(t, env)
	requireVerifiedAddress(t, env)

	// test writes: the Broadcast's send is the operation under test
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), testhelper.Key(draftNews(t, env)))
	require.NoError(t, err)

	assert.Equal(t, []string{verifiedAddress}, mailedOf(env))
}

func TestABroadcastMailsAnUnverifiedAddressWithTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)
	addVerifiedAndNot(t, env)

	// test writes: the Broadcast's send is the operation under test
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), testhelper.Key(draftNews(t, env)))
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{verifiedAddress, unverifiedAddress}, mailedOf(env))
}

// The send asks again: the rule turned on after a Broadcast froze its recipients skips the unverified
// one, with the reason.
func TestABroadcastUnderWaySkipsAnUnverifiedAddressOnceTheRuleIsOn(t *testing.T) {
	env := testhelper.Setup(t)
	addVerifiedAndNot(t, env)
	id := draftNews(t, env)
	// test writes: the Send whose recipients are frozen before the rule is turned on
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSend(t.Context(),
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: siteapi.EntityID(id)})
	require.NoError(t, err)
	env.PlanQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env))
	requireVerifiedAddress(t, env)

	env.DeliverQueuedBroadcasts(t)

	skipped := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(testhelper.Key(id)), outboundmessage.Destination(unverifiedAddress)).OnlyX(t.Context())
	assert.Equal(t, new(skipreason.AddressNotVerified), skipped.SkippedReason)
	assert.Equal(t, []string{verifiedAddress}, mailedOf(env))
}

// A transactional email needs no Verified address.
func TestATransactionalEmailReachesAnUnverifiedAddressWithTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)
	addVerifiedAndNot(t, env)
	requireVerifiedAddress(t, env)

	// test writes: the transactional send is the operation under test
	_, err := env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: unverifiedAddress,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	assert.Equal(t, []string{unverifiedAddress}, mailedOf(env))
}
