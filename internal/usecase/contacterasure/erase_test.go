package contacterasure_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/frequencycount"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Initech Workspace holds the fixture Contact that carries a row in every table that can
// depend on one (ContactErasable) and a bystander next to it (ContactBystander).

// erase erases what id names in the Workspace, as an API token asks for it.
func erase(t *testing.T, env *testhelper.TestEnv, workspaceID int64, id contacterasure.Identifier) error {
	t.Helper()
	// test writes: Erase is the operation under test: every caller asserts what it erases, keeps or refuses
	return testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), env.DB.Scoped(workspaceID), id, apiRequester)
}

// eraseErasable erases ContactErasable by its id.
func eraseErasable(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{ContactID: fixtures.ContactErasableID})
	require.NoError(t, err)
}

func contactExists(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.Unscoped.Contact.Query().Where(contact.ID(id)).ExistX(t.Context())
}

func eventExists(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.Unscoped.Event.Query().Where(event.ID(id)).ExistX(t.Context())
}

// sha256Hex is how a consumer of the Erasures stream names an address or a number: the lowercase
// hex of its SHA-256.
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestAnErasureRemovesThePersonsDataAndKeepsTheFactsAnonymous(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// An Enrollment's copy of the Event it began on (#752) is of the Contact's runs alone.
	copies := env.Unscoped.AutomationRun.Query().Where(automationrun.WorkspaceID(fixtures.InitechID), automationrun.EventPropertiesNotNil())
	require.True(t, copies.Clone().ExistX(ctx), "the erasable run holds a copy of its triggering Event")
	// The Enrollment's Step records, read as the automations module shows them (ADR 0124).
	enrollment := func() (*ent.AutomationRun, error) {
		return testhelper.Module[*automations.Module](env).Enrollment(ctx, env.DB.Scoped(fixtures.InitechID), fixtures.AutomationInitechID, fixtures.AutomationRunErasableID)
	}
	kept, err := enrollment()
	require.NoError(t, err)
	require.NotEmpty(t, kept.Edges.StepRecords, "the erasable run keeps a record of the Step it stands on")
	// A Wait for event's copy of the Event it arrived on (ADR 0136) is of the Contact's runs alone.
	awaited := env.Unscoped.AutomationStepRecord.Query().Where(automationsteprecord.WorkspaceID(fixtures.InitechID), automationsteprecord.AwaitedEventIDNotNil())
	require.True(t, awaited.Clone().ExistX(ctx), "the erasable run keeps a copy of the Event a Wait for event arrived on")
	// An HTTP step's kept response (ADR 0161) is of the Contact's runs alone.
	responses := env.Unscoped.AutomationStepRecord.Query().Where(automationsteprecord.WorkspaceID(fixtures.InitechID), automationsteprecord.HTTPStatusNotNil())
	require.True(t, responses.Clone().ExistX(ctx), "the erasable run keeps the response an HTTP step received")

	eraseErasable(t, env)

	erasedExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.False(t, erasedExists)
	assert.False(t, copies.Clone().ExistX(ctx), "no copy of the triggering Event's properties is left")
	// Removed outright: its Visitors, Tag links, Confirmation and runs.
	assert.False(t, env.Unscoped.Visitor.Query().Where(visitor.VisitorID(fixtures.VisitorErasableVisitorID)).ExistX(ctx), "visitors")
	linked := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagInitechID)).QueryContacts().IDsX(ctx)
	assert.Equal(t, []int64{fixtures.ContactBystanderID}, linked, "the tag stays, only the bystander keeps it")
	assert.False(t, env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationErasableID)).ExistX(ctx), "confirmation")
	assert.False(t, env.Unscoped.AutomationRun.Query().Where(automationrun.ID(fixtures.AutomationRunErasableID)).ExistX(ctx), "automation runs")
	_, err = enrollment()
	require.ErrorIs(t, err, automations.ErrEnrollmentNotFound, "the run goes, and its Step records with it")
	assert.False(t, awaited.Clone().ExistX(ctx), "no copy of an awaited Event is left")
	assert.False(t, responses.Clone().ExistX(ctx), "no response an HTTP step kept is left")

	// Events: customer-tracked and email.confirmed are deleted ...
	for _, id := range []int64{
		fixtures.EventErasableCustomID, fixtures.EventErasableAnonymousID, fixtures.EventErasableConfirmedID,
	} {
		exists := eventExists(t, env, id)
		assert.Falsef(t, exists, "event %d is deleted", id)
	}
	// ... every reserved system Event stays as an anonymous row.
	for _, id := range []int64{
		fixtures.EventErasableSentID, fixtures.EventErasableOpenedID, fixtures.EventErasableClickedID,
		fixtures.EventErasableBouncedID, fixtures.EventErasableComplainedID, fixtures.EventErasableUnsubscribedID,
		fixtures.EventErasableCreatedID, fixtures.EventErasableDeliveredID, fixtures.EventErasableDelayedID,
		fixtures.EventErasableDroppedID,
	} {
		e := env.Unscoped.Event.GetX(ctx, id)
		assert.Nilf(t, e.ContactID, "event %d contact_id", id)
		assert.Nilf(t, e.VisitorID, "event %d visitor_id", id)
		assert.Nilf(t, e.Email, "event %d email", id)
		assert.Nilf(t, e.Phone, "event %d phone", id)
		assert.Emptyf(t, e.SubjectID, "event %d subject_id", id)
		assert.NotNilf(t, e.OccurredAt, "event %d keeps its time", id)
	}
	// Only the non-personal delivery facts the rates are computed from survive.
	assert.Equal(t, map[string]any{"channel": "email", "surface": "broadcast", "sendingDomain": fixtures.SendingDomainInitechDomain}, env.Unscoped.Event.GetX(ctx, fixtures.EventErasableSentID).Properties)
	assert.Equal(t, map[string]any{"sendingDomain": fixtures.SendingDomainInitechDomain, "bounceKind": "hard"}, env.Unscoped.Event.GetX(ctx, fixtures.EventErasableBouncedID).Properties)
	clicked := env.Unscoped.Event.GetX(ctx, fixtures.EventErasableClickedID)
	assert.Equal(t, map[string]any{"channel": "email", "machine": false}, clicked.Properties, "the clicked URL is gone")
	assert.Nil(t, clicked.URL, "and so is its column")
	assert.Nil(t, clicked.BroadcastID, "the provenance goes with the properties")
	assert.Nil(t, env.Unscoped.Event.GetX(ctx, fixtures.EventErasableOpenedID).BroadcastID)
	assert.Empty(t, env.Unscoped.Event.GetX(ctx, fixtures.EventErasableCreatedID).Properties)

	// The refusal survives by Destination, detached from the Contact.
	unsub := env.Unscoped.Unsubscribe.GetX(ctx, fixtures.UnsubscribeErasableID)
	assert.Equal(t, fixtures.ContactErasableEmail, unsub.Destination)
	assert.Nil(t, unsub.ContactID)
	supp := env.Unscoped.Suppression.GetX(ctx, fixtures.SuppressionErasableID)
	assert.Equal(t, fixtures.ContactErasableEmail, supp.Destination)
	assert.Nil(t, supp.ContactID)
	// A lifted Suppression is no refusal to honour any more: Erasure deletes it.
	lifted := env.Unscoped.Suppression.Query().Where(suppression.ID(fixtures.SuppressionErasableLiftedID)).ExistX(ctx)
	assert.False(t, lifted, "the lifted Suppression of the Contact is deleted")

	// Delivery records stay as rows that no longer name anyone.
	for _, id := range []int64{fixtures.OutboundMessageErasableBroadcastID, fixtures.OutboundMessageErasableTransactionalID} {
		m := env.Unscoped.OutboundMessage.GetX(ctx, id)
		assert.Emptyf(t, m.Destination, "message %d destination", id)
		assert.Nilf(t, m.ContactID, "message %d contact_id", id)
		assert.Nilf(t, m.Subject, "message %d subject: what the Contact received goes with the Contact", id)
		assert.Equal(t, outboundmessage.DeliveryStateSent, m.DeliveryState)
	}
	assert.Zero(t, env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientErasableID).ContactID)
	// The Enrollment is deleted; the message it sent keeps its Automation and loses the run.
	sent := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageErasableAutomationID)
	assert.Nil(t, sent.AutomationRunID)
	assert.EqualValues(t, fixtures.AutomationInitechID, *sent.AutomationID)
}

func TestAnErasureLeavesOtherContactsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	eraseErasable(t, env)

	b := env.Unscoped.Contact.GetX(ctx, fixtures.ContactBystanderID)
	assert.Equal(t, fixtures.ContactBystanderEmail, b.Email.String())
	for _, id := range []int64{fixtures.EventBystanderCustomID, fixtures.EventBystanderSentID} {
		e := env.Unscoped.Event.GetX(ctx, id)
		assert.EqualValues(t, fixtures.ContactBystanderID, *e.ContactID)
		assert.Equal(t, fixtures.ContactBystanderEmail, e.Email.String())
	}
	assert.Equal(t, fixtures.ContactBystanderEmail, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageBystanderID).Destination)
	assert.EqualValues(t, fixtures.ContactBystanderID, env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientBystanderID).ContactID)
}

// A failure of the last step, deleting the Contact, comes after every other step wrote: the whole
// Erasure rolls back with it, the work it cancelled included.
func TestAnErasureIsAllOrNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	errDown := errors.New("storage down")
	isContact := func(_ context.Context, m ent.Mutation) bool { return m.Type() == ent.TypeContact }
	deletesAContact := hook.And(isContact, hook.HasOp(ent.OpDelete|ent.OpDeleteOne))
	env.DB.Use(hook.If(hook.FixedError(errDown), deletesAContact))
	env.EnqueueJob(t, jobs.EvaluateTriggerArgs{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, Action: "x", OccurredAt: time.Now(), SourceID: "evt-1"})
	env.EnqueueJob(t, jobs.EvaluateRulesArgs{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, Action: "rule_initech", SourceID: "evt-1"})
	env.EnqueueJob(t, automations.RunHTTPStepArgs{WorkspaceID: fixtures.InitechID, RunID: fixtures.AutomationRunErasableID})

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{ContactID: fixtures.ContactErasableID})

	require.ErrorIs(t, err, errDown)
	erasableExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.True(t, erasableExists)
	sent := env.Unscoped.Event.GetX(ctx, fixtures.EventErasableSentID)
	assert.EqualValues(t, fixtures.ContactErasableID, *sent.ContactID)
	assert.Equal(t, fixtures.ContactErasableEmail, sent.Email.String())
	customExists := eventExists(t, env, fixtures.EventErasableCustomID)
	assert.True(t, customExists)
	confirmedExists := eventExists(t, env, fixtures.EventErasableConfirmedID)
	assert.True(t, confirmedExists)
	assert.Equal(t, fixtures.ContactErasableEmail, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageErasableBroadcastID).Destination)
	assert.NotNil(t, env.Unscoped.Unsubscribe.GetX(ctx, fixtures.UnsubscribeErasableID).ContactID)
	assert.True(t, env.Unscoped.Visitor.Query().Where(visitor.VisitorID(fixtures.VisitorErasableVisitorID)).ExistX(ctx))
	assert.True(t, env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationErasableID)).ExistX(ctx))
	suppressionIDs := env.Unscoped.Suppression.Query().Where(suppression.ContactID(fixtures.ContactErasableID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.SuppressionErasableID, fixtures.SuppressionErasableLiftedID}, suppressionIDs, "the active and the lifted Suppression")
	assert.True(t, env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(fixtures.BroadcastRecipientErasablePendingID)).ExistX(ctx), "the unsent recipient")
	assert.Equal(t, sendstate.SendStateSending, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastInitechSendingSoloID).SendState, "the Broadcast is not settled")
	assert.True(t, env.Unscoped.AutomationRun.Query().Where(automationrun.ID(fixtures.AutomationRunErasableID)).ExistX(ctx), "the Enrollment")
	assert.True(t, env.Unscoped.RuleFiring.Query().Where(rulefiring.ContactID(fixtures.ContactErasableID)).ExistX(ctx), "the Rule firing")
	unsubscribeIDs := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ContactID(fixtures.ContactErasableID)).IDsX(ctx)
	assert.Equal(t, []int64{fixtures.UnsubscribeErasableID}, unsubscribeIDs)
	triggers := argIDs(env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind()), "contact_id")
	assert.Equal(t, []int64{fixtures.ContactErasableID}, triggers, "the queued trigger evaluation")
	ruleEvaluations := argIDs(env.JobsOf(t, jobkind.RuleEvaluate.Kind), "contact_id")
	assert.Equal(t, []int64{fixtures.ContactErasableID}, ruleEvaluations, "the queued Rule evaluation")
	httpSteps := argIDs(env.JobsOf(t, jobkind.HTTPStep.Kind), "run_id")
	assert.Equal(t, []int64{fixtures.AutomationRunErasableID}, httpSteps, "the queued HTTP step call")
	signals := env.QueuedEnvelopes(t, systemevent.ContactErased)
	assert.Empty(t, signals, "no signal")
}

// An identifier that resolves to nothing in the Workspace erases nothing and says so, whatever
// another Workspace holds under it.
func TestAnErasureOfWhatTheWorkspaceDoesNotHoldIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	email := func(s string) contacterasure.Identifier { return contacterasure.Identifier{Email: &s} }
	visitorID := func(s string) contacterasure.Identifier { return contacterasure.Identifier{VisitorID: &s} }

	unknownID := erase(t, env, fixtures.InitechID, contacterasure.Identifier{ContactID: 999999})
	unknownEmail := erase(t, env, fixtures.InitechID, email("nobody@initech.test"))
	unknownVisitor := erase(t, env, fixtures.InitechID, visitorID("vis-nobody"))
	foreignID := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactErasableID})
	foreignEmail := erase(t, env, fixtures.AcmeID, email(fixtures.ContactErasableEmail))
	foreignVisitor := erase(t, env, fixtures.AcmeID, visitorID(fixtures.VisitorErasableVisitorID))
	foreignAnonymous := erase(t, env, fixtures.AcmeID, visitorID(fixtures.VisitorAnonymousVisitorID))

	require.ErrorIs(t, unknownID, contacterasure.ErrContactNotFound)
	require.ErrorIs(t, unknownEmail, contacterasure.ErrNothingFound)
	require.ErrorIs(t, unknownVisitor, contacterasure.ErrNothingFound)
	require.ErrorIs(t, foreignID, contacterasure.ErrContactNotFound)
	require.ErrorIs(t, foreignEmail, contacterasure.ErrNothingFound)
	require.ErrorIs(t, foreignVisitor, contacterasure.ErrNothingFound)
	require.ErrorIs(t, foreignAnonymous, contacterasure.ErrNothingFound)
	erasableExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.True(t, erasableExists)
	assert.Equal(t, fixtures.ContactErasableEmail, env.Unscoped.Event.GetX(ctx, fixtures.EventErasableSentID).Email.String())
	anonymousExists := eventExists(t, env, fixtures.EventAnonymousVisitorID)
	assert.True(t, anonymousExists)
	signals := env.QueuedEnvelopes(t, systemevent.ContactErased)
	assert.Empty(t, signals, "a refused Erasure emits nothing")
}

// An address erases its Contact by the rules of an id, whatever its padding and case.
func TestAnErasureByAnAddressErasesItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	address := " Erin@Initech.TEST "

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{Email: &address})
	require.NoError(t, err)

	erasableExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.False(t, erasableExists)
	customExists := eventExists(t, env, fixtures.EventErasableCustomID)
	assert.False(t, customExists)
	sent := env.Unscoped.Event.GetX(ctx, fixtures.EventErasableSentID)
	assert.Nil(t, sent.ContactID)
	assert.Nil(t, sent.Email)
	unsub := env.Unscoped.Unsubscribe.GetX(ctx, fixtures.UnsubscribeErasableID)
	assert.Equal(t, fixtures.ContactErasableEmail, unsub.Destination)
	assert.Nil(t, unsub.ContactID)
	assert.Empty(t, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageErasableTransactionalID).Destination)
	assert.Equal(t, fixtures.ContactBystanderEmail, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageBystanderID).Destination)
}

// An address with delivery records and no Contact is a subject of its own: its records stay for the
// totals and no longer name it.
func TestAnErasureByAnAddressWithoutAContactAnonymizesItsDeliveryRecords(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	address := fixtures.OutboundMessageStrangerDestination

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{Email: &address})
	require.NoError(t, err)

	m := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageStrangerID)
	assert.Empty(t, m.Destination)
	assert.Equal(t, outboundmessage.DeliveryStateSent, m.DeliveryState, "the row stays for the totals")
	assert.Equal(t, fixtures.ContactBystanderEmail, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageBystanderID).Destination)
}

// An address held only by a Captured message is a subject, and its Erasure takes that message and
// no other.
func TestAnErasureByAnAddressHeldOnlyByACapturedMessageDeletesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	address := fixtures.CapturedMessageGlobexWelcomeRecipient

	err := erase(t, env, fixtures.GlobexID, contacterasure.Identifier{Email: &address})
	require.NoError(t, err)

	assert.False(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(fixtures.CapturedMessageGlobexWelcomeID)).ExistX(ctx))
	assert.True(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(fixtures.CapturedMessageGlobexNewsletterID)).ExistX(ctx), "another address's message stays")
}

// The Captured messages addressed to a Contact go with it, also those kept by an archived Test inbox,
// and another Workspace's messages stay.
func TestAnErasureOfAContactDeletesTheCapturedMessagesToItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acmeBefore := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.AcmeID)).IDsX(ctx)
	require.Equal(t, []int64{fixtures.CapturedMessageAcmeArchivedInboxID}, acmeBefore, "the archived Test inbox holds a message to the Contact")

	err := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactExportSubjectID})
	require.NoError(t, err)

	acme := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.AcmeID)).IDsX(ctx)
	assert.Empty(t, acme, "the archived Test inbox's message to the Contact goes")
	globex := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, globex)
}

// A visitor id of an anonymous Visitor names that Visitor and its Events; a Contact's device stays.
func TestAnErasureByAnAnonymousVisitorDeletesItAndItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := fixtures.VisitorAnonymousVisitorID

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{VisitorID: &id})
	require.NoError(t, err)

	assert.False(t, env.Unscoped.Visitor.Query().Where(visitor.ID(fixtures.VisitorAnonymousID)).ExistX(ctx))
	anonymousExists := eventExists(t, env, fixtures.EventAnonymousVisitorID)
	assert.False(t, anonymousExists)
	assert.True(t, env.Unscoped.Visitor.Query().Where(visitor.VisitorID(fixtures.VisitorErasableVisitorID)).ExistX(ctx), "a Contact's device is untouched")
	erasableExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.True(t, erasableExists)
}

// A visitor bound to a Contact erases that Contact, by the same rules as by id.
func TestAnErasureByAVisitorOfAContactErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	id := fixtures.VisitorErasableVisitorID

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{VisitorID: &id})
	require.NoError(t, err)

	erasableExists := contactExists(t, env, fixtures.ContactErasableID)
	assert.False(t, erasableExists)
	anonymousExists := eventExists(t, env, fixtures.EventErasableAnonymousID)
	assert.False(t, anonymousExists)
}

// The short links of the Contact's messages go: following one would record a click of the person.
// Fixtures: TrackedLinkAcme is a link of Liam's welcome message.
func TestAnErasureDeletesTheShortLinksOfTheContactsMessages(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactLiamID})
	require.NoError(t, err)

	assert.False(t, env.Unscoped.TrackedLink.Query().Where(trackedlink.ID(fixtures.TrackedLinkAcmeID)).ExistX(ctx))
	assert.True(t, env.Unscoped.TrackedLink.Query().Where(trackedlink.ID(fixtures.TrackedLinkGlobexID)).ExistX(ctx), "another Workspace's link stays")
	m := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageWelcomeID)
	assert.Empty(t, m.Destination, "the message stays as an anonymous row")
	assert.Nil(t, m.ContactID)
}

// The places the Contact's messages took under the Frequency cap go, so the count of its Destinations
// restarts (ADR 0178); a bystander's stay. Fixtures: FrequencyCountErasable is the place of
// ContactErasable's Broadcast message, FrequencyCountBystander that of ContactBystander's.
func TestAnErasureDeletesTheCountOfTheContactsDestinations(t *testing.T) {
	env := testhelper.Setup(t)

	eraseErasable(t, env)

	erased := frequencyCountRows(t, env, fixtures.InitechID, channels.Email, fixtures.FrequencyCountErasableDestination)
	assert.Empty(t, erased)
	bystander := frequencyCountRows(t, env, fixtures.InitechID, channels.Email, fixtures.FrequencyCountBystanderDestination)
	assert.Equal(t, []int64{fixtures.FrequencyCountBystanderID}, bystander, "a bystander's count stays")
}

// The count of an erased Contact's number restarts too. Fixtures: FrequencyCountTexter is the place
// of the text to ContactTexter.
func TestAnErasureDeletesTheCountOfTheContactsNumber(t *testing.T) {
	env := testhelper.Setup(t)
	before := frequencyCountRows(t, env, fixtures.AcmeID, channels.SMS, fixtures.FrequencyCountTexterDestination)
	require.Equal(t, []int64{fixtures.FrequencyCountTexterID}, before, "the number holds its place before the Erasure")

	err := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactTexterID})
	require.NoError(t, err)

	after := frequencyCountRows(t, env, fixtures.AcmeID, channels.SMS, fixtures.FrequencyCountTexterDestination)
	assert.Empty(t, after)
}

// frequencyCountRows selects the ids of the Frequency count rows of the Destination on ch in the Workspace,
// however old.
func frequencyCountRows(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, dest string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.FrequencyCount.Query().
		Where(frequencycount.WorkspaceID(ws), frequencycount.ChannelEQ(ch), frequencycount.Destination(dest)).
		IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// An opt-out of a number keeps refusing it after the Erasure, keyed by the number's hash and never
// by the number (ADR 0021). Fixtures: ContactTexterOptedOut opted out of everything on sms.
func TestAnErasureKeepsTheOptOutOfANumberByItsHash(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactTexterOptedOutID})
	require.NoError(t, err)

	optOut := env.Unscoped.Unsubscribe.GetX(ctx, fixtures.UnsubscribeTexterOptedOutID)
	assert.Equal(t, sha256Hex(fixtures.ContactTexterOptedOutPhone), optOut.Destination)
	assert.Nil(t, optOut.ContactID)
	named := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.Destination(fixtures.ContactTexterOptedOutPhone)).ExistX(ctx)
	assert.False(t, named, "no opt-out names the number")
	assert.False(t, env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationTexterOptedOutID)).ExistX(ctx), "its Confirmation goes")
}

// An Erasure leaves one contact.erased signal (ADR 0021): the message names the Workspace, the
// requester and the identifier kind and carries the customer's subject_id and the hashes of the
// address and the number, never them; the stored Event holds no PII and no Contact reference.
func TestAnErasureEmitsOneContactErasedThatNamesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	eraseErasable(t, env)

	envelopes := env.QueuedEnvelopes(t, systemevent.ContactErased)
	workspaces := lo.Map(envelopes, func(e events.Envelope, _ int) int64 { return e.WorkspaceID })
	require.Equal(t, []int64{fixtures.InitechID}, workspaces, "once per Erasure")
	body := string(envelopes[0].Data)
	assert.NotContains(t, body, fixtures.ContactErasableEmail)
	assert.NotContains(t, body, fixtures.ContactErasablePhone[1:], "nor the number, in any form")
	var data map[string]any
	require.NoError(t, json.Unmarshal(envelopes[0].Data, &data))
	assert.Equal(t, "user-erin-300", data["subjectId"], "the customer's own id, for their downstream erasure")
	assert.Equal(t, "contact_id", data["identifierKind"])
	assert.Equal(t, "api_token", data["requesterKind"])
	assert.EqualValues(t, apiRequester.ID, data["requesterId"])
	assert.Contains(t, body, sha256Hex(fixtures.ContactErasableEmail))
	assert.Contains(t, body, sha256Hex(fixtures.ContactErasablePhone))

	stored := env.Unscoped.Event.Query().Where(event.Action(systemevent.ContactErased)).OnlyX(ctx)
	assert.EqualValues(t, fixtures.InitechID, stored.WorkspaceID)
	assert.Nil(t, stored.ContactID)
	assert.Nil(t, stored.VisitorID)
	assert.Nil(t, stored.Email)
	assert.Nil(t, stored.Phone)
	assert.Empty(t, stored.SubjectID)
	assert.NotNil(t, stored.OccurredAt)
	assert.NotContains(t, stored.Properties, "subjectId")
	assert.Equal(t, "contact_id", stored.Properties["identifierKind"])
	assert.Equal(t, "api_token", stored.Properties["requesterKind"])
}

// A Contact with no subject_id is named downstream by its sphericon id.
func TestAnErasureNamesAContactWithoutASubjectIDByItsID(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{ContactID: fixtures.ContactBystanderID})
	require.NoError(t, err)

	msgs := env.QueuedMessages(t, systemevent.ContactErased)
	subjects := lo.Map(msgs, func(m testhelper.QueuedMessage, _ int) any { return m.Data["subjectId"] })
	assert.Equal(t, []any{testhelper.ID(fixtures.ContactBystanderID)}, subjects, "the fallback subject is the Contact's public id")
}

// An address alone is no subject id: the message names it by its hash only.
func TestAnErasureByAnAddressAloneNeverEchoesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	address := fixtures.OutboundMessageStrangerDestination

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{Email: &address})
	require.NoError(t, err)

	envelopes := env.QueuedEnvelopes(t, systemevent.ContactErased)
	workspaces := lo.Map(envelopes, func(e events.Envelope, _ int) int64 { return e.WorkspaceID })
	require.Equal(t, []int64{fixtures.InitechID}, workspaces, "once per Erasure")
	assert.NotContains(t, string(envelopes[0].Data), fixtures.OutboundMessageStrangerDestination)
	var data map[string]any
	require.NoError(t, json.Unmarshal(envelopes[0].Data, &data))
	assert.Empty(t, data["subjectId"])
	assert.Equal(t, "email", data["identifierKind"])
}

// An active Suppression of a number keeps refusing it after the Erasure, keyed by the number's hash.
// Fixtures: ContactLacunaSuppressed's number is suppressed on sms.
func TestAnErasureKeepsTheSuppressionOfANumberByItsHash(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.LacunaID, contacterasure.Identifier{ContactID: fixtures.ContactLacunaSuppressedID})
	require.NoError(t, err)

	kept := env.Unscoped.Suppression.GetX(ctx, fixtures.SuppressionLacunaSalID)
	assert.Equal(t, sha256Hex(fixtures.ContactLacunaSuppressedPhone), kept.Destination)
	assert.Nil(t, kept.ContactID)
	assert.Nil(t, kept.LiftedAt, "it still refuses")
	named := env.Unscoped.Suppression.Query().Where(suppression.Destination(fixtures.ContactLacunaSuppressedPhone)).ExistX(ctx)
	assert.False(t, named, "no Suppression names the number")
}

// An Erasure removes the Contact's skipped entries (ADR 0127), as the automations module lists
// them, and leaves another Contact's alone.
func TestAnErasureRemovesTheContactsSkippedEntries(t *testing.T) {
	env := testhelper.Setup(t)
	skipped := func(contactID int64) []int64 {
		page, err := testhelper.Module[*automations.Module](env).SkippedEntries(t.Context(), env.DB.Scoped(fixtures.InitechID),
			pagination.Params{Page: 1, PageSize: 10}, automations.SkippedEntriesFilter{AutomationID: fixtures.AutomationInitechID, ContactID: contactID})
		require.NoError(t, err)
		return lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) int64 { return e.ID })
	}
	before := skipped(fixtures.ContactErasableID)

	eraseErasable(t, env)

	assert.Equal(t, []int64{fixtures.SkippedEntryErasableID}, before)
	erased := skipped(fixtures.ContactErasableID)
	assert.Empty(t, erased)
	bystander := skipped(fixtures.ContactBystanderID)
	assert.Equal(t, []int64{fixtures.SkippedEntryBystanderID}, bystander)
}

// An Erasure removes the Enrollments an Enroll step made (ADR 0125) and the entries it skipped, with
// the Contact like any other: Uma's Enrollment in Target, made by Source's Enroll step, and the
// entry SourceSecond's Enroll step skipped, are gone.
func TestAnErasureRemovesWhatTheEnrollStepsOfTheContactMade(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	uma := int64(fixtures.ContactEnrollStepUmaID)
	for _, action := range []string{"en_go", "en_go_second"} {
		// test writes: the Events that enter Uma into the Automations whose Enroll steps make an Enrollment and a skipped entry are the scenario the Erasure removes
		require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
			return pub.Publish(ctx, &events.CollectedEvent{WorkspaceID: fixtures.EnrollStepID, ContactID: uma, Action: action})
		}))
		env.PerformEnqueuedJobs(t)
	}
	target := int64(fixtures.AutomationEnrollTargetID)
	made := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(target), automationrun.ContactID(uma)).ExistX(ctx)
	skipped := func() []int64 {
		page, err := testhelper.Module[*automations.Module](env).SkippedEntries(ctx, env.DB.Scoped(fixtures.EnrollStepID),
			pagination.Params{Page: 1, PageSize: 10}, automations.SkippedEntriesFilter{AutomationID: target, ContactID: uma})
		require.NoError(t, err)
		return lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) int64 { return e.ID })
	}
	before := skipped()
	require.NotEmpty(t, before, "Uma's second entry was skipped")

	err := erase(t, env, fixtures.EnrollStepID, contacterasure.Identifier{ContactID: uma})

	require.NoError(t, err)
	assert.True(t, made, "the Enroll step made an Enrollment")
	remaining := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(target)).AllX(ctx)
	assert.Empty(t, remaining)
	erased := skipped()
	assert.Empty(t, erased)
}

// A message found only by the subject's address (a transactional send that never had a Contact)
// that names an Enrollment of the subject loses the Enrollment with the Contact, as a message found
// by the Contact does: the Enrollment is deleted, and the message stays without it.
func TestAnErasureClearsTheEnrollmentOfAMessageFoundByItsAddressOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the message found by address alone, which names the Enrollment of the Contact erased, is the case under test
	env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageErasableAnonymousID).SetAutomationRunID(fixtures.AutomationRunErasableID).ExecX(ctx)

	eraseErasable(t, env)

	m := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageErasableAnonymousID)
	assert.Nil(t, m.AutomationRunID)
}
