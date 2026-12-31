package contactmerge_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/migrate"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

func contactReferences() []string {
	var references []string
	for _, table := range migrate.Tables {
		for _, fk := range table.ForeignKeys {
			if fk.RefTable == migrate.ContactsTable {
				references = append(references, table.Name)
			}
		}
	}
	return references
}
func TestEveryReferenceToAContactHasAMergeDecision(t *testing.T) {
	references := contactReferences()
	assert.ElementsMatch(t, []string{
		// Move history and consent references in place.
		"bindings", "business_event_deliveries", "confirmations", "connection_subscribers", "engagement_tracking_consents", "events", "notifies", "orders", "outbound_messages", "result_credits", "rule_firings", "start_tokens", "suppressions", "tracking_attempts", "unsubscribes", "visitors", "webhook_deliveries", "whatsapp_user_keys",
		// Keep the survivor's fields, join tags and retain the dates' original stamps.
		"contact_dates", "contact_tags",
		// Go with the other Contact: the survivor's are found again from the Events of both.
		"contact_sources",
		// End duplicate active runs, release conflicting occurrence keys and append ordinals.
		"automation_runs", "automation_skipped_entries",
		// Detach the second Recipient of a shared Broadcast.
		"broadcast_recipients",
	}, references)
}

func merge(t *testing.T, env *testhelper.TestEnv, workspaceID, id, other int64) {
	t.Helper()
	uc := testhelper.Module[*contactmerge.UseCase](env)
	s := env.DB.Scoped(workspaceID)
	choice := contactmerge.Choice{OtherID: other}
	preview, err := uc.Preview(t.Context(), s, id, choice)
	require.NoError(t, err)
	userID := int64(fixtures.OwnerJohnID)
	if workspaceID == fixtures.InitechID {
		userID = fixtures.InitechOwnerOlgaID
	}
	// test writes: Merge is the operation under test, checked by every caller.
	err = uc.Merge(t.Context(), s, id, contactmerge.Confirmation{Choice: choice, Token: preview.Token, UserID: userID})
	require.NoError(t, err)
}

func TestAMergeEndsOnlyTheCompetingEnrollmentAndRecordsOneEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the competing enrollments, the order and the merge event are the result under test.
	merge(t, env, fixtures.AcmeID, fixtures.ContactBobID, fixtures.ContactAliceID)
	runs := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJbSplitHoldoutID), automationrun.ContactID(fixtures.ContactBobID)).Order(ent.Asc(automationrun.FieldOrdinal)).AllX(ctx)
	states := lo.Map(runs, func(r *ent.AutomationRun, _ int) runstate.ProgressState { return r.ProgressState })
	require.Equal(t, []runstate.ProgressState{runstate.ProgressStateActive, runstate.ProgressStateExited}, states)
	assert.Equal(t, new(runstate.ExitReasonMerged), runs[1].ExitReason)
	moved := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunHTTPPendingID)
	assert.Equal(t, int64(fixtures.ContactBobID), moved.ContactID)
	assert.Equal(t, runstate.ProgressStateActive, moved.ProgressState)
	orderContact := env.Unscoped.Order.GetX(ctx, fixtures.OrderAcmeID).ContactID
	assert.Equal(t, new(int64(fixtures.ContactBobID)), orderContact)
	queued := testhelper.Queued[*contactevents.ContactMerged](t, env, systemevent.ContactMerged)
	merged := lo.Map(queued, func(e *contactevents.ContactMerged, _ int) int64 { return e.MergedContactID })
	require.Equal(t, []int64{fixtures.ContactAliceID}, merged)
	assert.Equal(t, []string{"email"}, queued[0].DroppedKeys)
	for _, envelope := range env.QueuedEnvelopes(t) {
		assert.Contains(t, []string{events.NameAuditEntry, systemevent.ContactMerged}, envelope.Name)
	}
	saved := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactBobID), event.Action(systemevent.ContactMerged)).OnlyX(ctx)
	assert.Nil(t, saved.Email)
	assert.Nil(t, saved.Phone)
	assert.Equal(t, "email", saved.Properties["droppedKeys"])
}

// The Analytics store deletes the Orders of a Contact that a removal of the kind Contact names, with their Movements,
// which a Merge does not write again.
func TestAMergeRecordsNoErasureOfTheOtherContact(t *testing.T) {
	env := testhelper.Setup(t)
	merge(t, env, fixtures.AcmeID, fixtures.ContactBobID, fixtures.ContactAliceID)

	removals, err := env.Unscoped.AnalyticsRemoval.Query().Where(
		analyticsremoval.WorkspaceID(fixtures.AcmeID), analyticsremoval.SubjectID(fixtures.ContactAliceID),
		analyticsremoval.KindIn(analyticsremovalkind.Contact, analyticsremovalkind.ContactMerged),
	).All(t.Context())
	require.NoError(t, err)
	kinds := lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) analyticsremovalkind.Kind { return r.Kind })
	assert.Equal(t, []analyticsremovalkind.Kind{analyticsremovalkind.ContactMerged}, kinds)
}

func TestAMergeCopiesRefusalsButKeepsProofOnTheOriginalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the opt-out copied onto Bob's address is the result under test.
	merge(t, env, fixtures.AcmeID, fixtures.ContactBobID, fixtures.ContactUnsubscribedEverythingID)
	copied := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.Destination(fixtures.ContactBobEmail), unsubscribe.SendingSourceEQ(sendingsource.KindEverything), unsubscribe.ContactID(fixtures.ContactBobID)).OnlyX(ctx)
	assert.Equal(t, new(unsubscribevia.Merge), copied.Via)
	originalExists := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.Destination(fixtures.ContactUnsubscribedEverythingEmail), unsubscribe.ContactID(fixtures.ContactBobID)).ExistX(ctx)
	assert.True(t, originalExists)
	// test writes: a second merge brings a Confirmation and the messages that it allowed.
	merge(t, env, fixtures.AcmeID, fixtures.ContactBobID, fixtures.ContactLiamID)
	proof := env.Unscoped.Confirmation.GetX(ctx, fixtures.ConfirmationLiamID)
	assert.Equal(t, new(int64(fixtures.ContactBobID)), proof.ContactID)
	assert.Equal(t, fixtures.ContactLiamEmail, proof.Destination)
	proofCopied := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(fixtures.ContactBobEmail)).ExistX(ctx)
	assert.False(t, proofCopied)
	messageContact := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageWelcomeID).ContactID
	assert.Equal(t, new(int64(fixtures.ContactBobID)), messageContact)
}

func TestSharedBroadcastRecipientsKeepBothDeliveries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	audience := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastSentID))
	before := audience.Clone().IDsX(ctx)
	// test writes: the unchanged audience and the detached second Recipient are the result under test.
	merge(t, env, fixtures.AcmeID, fixtures.ContactEmmaID, fixtures.ContactLiamID)
	after := audience.Clone().IDsX(ctx)
	assert.ElementsMatch(t, before, after)
	detached := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientSentID).ContactID
	assert.Zero(t, detached)
	remaining := audience.Clone().Where(broadcastrecipient.ContactID(fixtures.ContactEmmaID)).OnlyX(ctx)
	assert.Equal(t, int64(fixtures.ContactEmmaID), remaining.ContactID)
}

func TestAMergeRefusesAnInvalidPairAndAnOutdatedChoice(t *testing.T) {
	env := testhelper.Setup(t)
	uc := testhelper.Module[*contactmerge.UseCase](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	_, err := uc.Preview(ctx, s, fixtures.ContactAliceID, contactmerge.Choice{OtherID: fixtures.ContactAliceID})
	require.ErrorIs(t, err, contactmerge.ErrInvalidPair)
	_, err = uc.Preview(ctx, s, fixtures.ContactAliceID, contactmerge.Choice{OtherID: fixtures.ContactInitechRaeID})
	require.ErrorIs(t, err, contactmerge.ErrContactNotFound)
	choice := contactmerge.Choice{OtherID: fixtures.ContactBobID}
	preview, err := uc.Preview(ctx, s, fixtures.ContactAliceID, choice)
	require.NoError(t, err)
	choice.TakeEmail = true
	err = uc.Merge(ctx, s, fixtures.ContactAliceID, contactmerge.Confirmation{Choice: choice, Token: preview.Token, UserID: fixtures.OwnerJohnID})
	require.ErrorIs(t, err, contactmerge.ErrChanged)
	bobExists := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactBobID)).ExistX(ctx)
	assert.True(t, bobExists)
}

func TestAMergeCarriesADenialWithoutTrackingEvents(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: both denials and the absence of tracking events are the result under test.
	merge(t, env, fixtures.InitechID, fixtures.ContactBystanderID, fixtures.ContactRefuserID)
	rows := env.Unscoped.EngagementTrackingConsent.Query()
	kept := rows.Clone().Where(engagementtrackingconsent.Destination(fixtures.ContactBystanderEmail)).OnlyX(t.Context())
	assert.Equal(t, trackingconsent.Denied, kept.State)
	assert.Equal(t, provenance.Merge, kept.Provenance)
	dropped := rows.Clone().Where(engagementtrackingconsent.Destination(fixtures.ContactRefuserEmail)).OnlyX(t.Context())
	assert.Equal(t, trackingconsent.Denied, dropped.State)
	for _, envelope := range env.QueuedEnvelopes(t) {
		assert.Contains(t, []string{events.NameAuditEntry, systemevent.ContactMerged}, envelope.Name)
	}
}
