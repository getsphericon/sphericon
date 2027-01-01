package external_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Two of Acme's Contacts: one whose address its server verified, one nothing verified.
const (
	verifiedAddress   = fixtures.ContactPaymentFailedEmail
	unverifiedAddress = fixtures.ContactTexterEmail
)

// setVerifiedAddressRule sets Acme's verified address rule, on in the fixtures as in a new Workspace, as
// its owner does in the frontend.
func setVerifiedAddressRule(t *testing.T, env *testhelper.TestEnv, on bool) {
	t.Helper()
	// test writes: the callers are about a write with the rule off, or the rule turned on under way
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesSetVerifiedAddressRule(t.Context(),
		&siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: on},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// mailedOf are the two addresses the fake sender took mail for.
func mailedOf(env *testhelper.TestEnv) []string {
	return lo.Intersect([]string{verifiedAddress, unverifiedAddress}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// completeCourse records the Event that enrolls both Contacts in the fixture Automation that mails
// whoever completed a course, works what it queues and returns how each of the two was mailed.
func completeCourse(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	// test writes: the Events enroll the two Contacts, and each caller asserts what the step did.
	err := testhelper.RecordEvents(t.Context(), env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{Action: "course_completed", Email: externalapi.NewOptNilEmailAddress(verifiedAddress)},
			{Action: "course_completed", Email: externalapi.NewOptNilEmailAddress(unverifiedAddress)},
		},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, unfencedSteps(env))
	sent := env.Unscoped.OutboundMessage.Query().Where(
		outboundmessage.AutomationID(fixtures.AutomationCourseCompletionID),
		outboundmessage.DestinationIn(verifiedAddress, unverifiedAddress),
	).AllX(t.Context())
	return lo.Map(sent, func(m *ent.OutboundMessage, _ int) string {
		return fmt.Sprint(m.Destination, " ", m.DeliveryState, " ", lo.FromPtr(m.SkippedReason))
	})
}

// With the rule on an Automation skips an address nobody verified, with a reason of its own (ADR 0428).
func TestAnAutomationSkipsAnUnverifiedAddressWithTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	messages := completeCourse(t, env)

	assert.ElementsMatch(t, []string{verifiedAddress + " sent ", unverifiedAddress + " skipped address_not_verified"}, messages)
	assert.Equal(t, []string{verifiedAddress}, mailedOf(env))
}

// With the rule off nobody is held back for it: Reach has turned it off, and no address of its is verified.
func TestAnAutomationMailsAnUnverifiedAddressWithTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Event enrolls the Contact in the Automation whose send is under test
	err := testhelper.RecordEvents(t.Context(), env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, apitokens.ScopeEventsWrite)), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "active_reach", Email: externalapi.NewOptNilEmailAddress(fixtures.ContactReachProEmail)}},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, unfencedSteps(env))

	assert.Equal(t, []string{fixtures.ContactReachProEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// With the rule on a Broadcast's audience leaves an unverified address out.
func TestABroadcastLeavesAnUnverifiedAddressOutWithTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Broadcast's send is the operation under test
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastDraftID)
	require.NoError(t, err)

	assert.Equal(t, []string{verifiedAddress}, mailedOf(env))
}

func TestABroadcastMailsAnUnverifiedAddressWithTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Broadcast's send is the operation under test
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastReachProDraftID)
	require.NoError(t, err)

	assert.Equal(t, []string{fixtures.ContactReachProEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// The send asks again: the rule turned on after a Broadcast froze its recipients skips the unverified
// one, with the reason.
//
// request sequence: the rule turned on between the freeze of the recipients and their delivery is
// the rule under test. A queued delivery is a job of the queue, which no fixture holds.
func TestABroadcastUnderWaySkipsAnUnverifiedAddressOnceTheRuleIsOn(t *testing.T) {
	env := testhelper.Setup(t)
	const id = int64(fixtures.BroadcastDraftID)
	setVerifiedAddressRule(t, env, false)
	// test writes: the Send whose recipients are frozen before the rule is turned on
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSend(t.Context(),
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, id))},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	env.PlanQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env))
	setVerifiedAddressRule(t, env, true)

	env.DeliverQueuedBroadcasts(t)

	skipped := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(id), outboundmessage.Destination(unverifiedAddress)).OnlyX(t.Context())
	assert.Equal(t, new(skipreason.AddressNotVerified), skipped.SkippedReason)
	assert.Equal(t, []string{verifiedAddress}, mailedOf(env))
}

// A transactional email needs no Verified address.
func TestATransactionalEmailReachesAnUnverifiedAddressWithTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the transactional send is the operation under test
	_, err := env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: unverifiedAddress,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	assert.Equal(t, []string{unverifiedAddress}, mailedOf(env))
}
