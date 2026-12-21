package external_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// trackingOf is the Engagement tracking observation of an email address on /api, at the given
// time (none when zero): a grant or a refusal by the operation it is sent to.
// recordTracking records an Engagement tracking observation through the operation its state names: a
// grant or a refusal.
func recordTracking(ctx context.Context, c *externalapi.Client, state externalapi.EngagementTrackingState, in *externalapi.RecordEngagementTrackingInput) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	if state == externalapi.EngagementTrackingStateGranted {
		// test writes: the grant is the operation the callers of this file check
		return c.EngagementTrackingGrantsCreate(ctx, in, externalapi.EngagementTrackingGrantsCreateParams{})
	}
	// test writes: the refusal is the operation the callers of this file check
	return c.EngagementTrackingRefusalsCreate(ctx, in, externalapi.EngagementTrackingRefusalsCreateParams{})
}

func trackingOf(address string, at time.Time) *externalapi.RecordEngagementTrackingInput {
	in := &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: address,
	}
	if !at.IsZero() {
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	}
	return in
}

// emailTracking is the Engagement tracking consent of a Contact's email address, read through /api.
func emailTracking(t *testing.T, c *externalapi.Client, contactID int64) externalapi.EngagementTrackingConsent {
	t.Helper()
	return trackingOn(t, c, contactID, externalapi.EngagementTrackingChannelEmail)
}

// trackingOn is the Engagement tracking consent of a Contact's one Destination on channel, read
// through /api.
func trackingOn(t *testing.T, c *externalapi.Client, contactID int64, channel externalapi.EngagementTrackingChannel) externalapi.EngagementTrackingConsent {
	t.Helper()
	read := consentOf(t, c, contactID)
	tracking := lo.FlatMap(read.Channels, func(ch externalapi.ChannelConsent, _ int) []externalapi.EngagementTrackingConsent {
		return ch.EngagementTracking
	})
	on := lo.Filter(tracking, func(d externalapi.EngagementTrackingConsent, _ int) bool { return d.Channel == channel })
	require.NotEmptyf(t, on, "a Destination on %s", channel)
	destinations := lo.Map(on, func(d externalapi.EngagementTrackingConsent, _ int) string { return d.Destination })
	require.Equalf(t, []string{on[0].Destination}, destinations, "only one Destination on %s", channel)
	return on[0]
}

// activity is the Events of action in a Contact's history, as a member reads it on the Contact card.
func activity(t *testing.T, env *testhelper.TestEnv, contactID int64, action string) []siteapi.SiteEventResource {
	t.Helper()
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](contactID)), Action: siteapi.NewOptString(action),
	})
	require.NoError(t, err)
	return list.Items
}

var trackingAt = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

// A refusal recorded through /api is the Contact's consent, imported, and its Event is in
// the Contact's history (ADR 0120).
func TestARefusalOfTrackingRecordedThroughTheAPIIsTheContactsConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)

	recordedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, time.Time{}))

	require.NoError(t, err)
	recorded := recordedAnswer.Response
	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, recorded.Outcome)
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, fixtures.ContactAliceEmail, read.Destination)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, read.State)
	assert.Equal(t, externalapi.EngagementTrackingProvenanceImported, read.Provenance.Value)
	assert.Equal(t, externalapi.EngagementTrackingDecisionDontTrack, read.Effective)
	denied := activity(t, env, fixtures.ContactAliceID, systemevent.EmailEngagementTrackingDenied)
	deniedEmails := lo.Map(denied, func(e siteapi.SiteEventResource, _ int) string { return e.Email.Value })
	require.Equal(t, []string{fixtures.ContactAliceEmail}, deniedEmails)
}

// A Destination with nothing recorded reads as the default, which tracks until the Workspace
// changes it.
func TestADestinationWithNoConsentReadsAsTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	read := emailTracking(t, c, fixtures.ContactAliceID)

	assert.Equal(t, externalapi.EngagementTrackingReadingDefault, read.State)
	assert.True(t, read.Provenance.Null)
	assert.Equal(t, externalapi.EngagementTrackingDecisionTrack, read.Effective)
}

// Only the person lifts a refusal (ADR 0121): a grant over a standing denied is a conflict, and a
// refusal over a grant applies.
func TestAGrantOverARefusalIsAConflictAndARefusalOverAGrantApplies(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	grantedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)
	granted := grantedAnswer.Response

	deniedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, trackingAt.Add(time.Hour)))
	require.NoError(t, err)
	denied := deniedAnswer.Response
	_, regrant := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt.Add(2*time.Hour)))

	assert.Equal(t, externalapi.EngagementTrackingReadingGranted, granted.Consent.State)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, denied.Consent.State)
	refused := testhelper.ExternalRefusal(t, regrant, http.StatusConflict)
	assert.Contains(t, refused.Detail.Value, "only the person can lift a refusal")
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, read.State)
}

// An observation older than the one that set the consent changes nothing, and joins the Contact's
// history as superseded (ADR 0154).
func TestAnObservationOlderThanTheStandingOneChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)

	lateAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, trackingAt.Add(-time.Hour)))

	require.NoError(t, err)
	late := lateAnswer.Response
	assert.Equal(t, externalapi.EngagementTrackingOutcomeSuperseded, late.Outcome)
	assert.Equal(t, externalapi.EngagementTrackingReadingGranted, late.Consent.State)
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, externalapi.EngagementTrackingReadingGranted, read.State)
	history := activity(t, env, fixtures.ContactAliceID, systemevent.ContactConsentSuperseded)
	observedAt := lo.Map(history, func(e siteapi.SiteEventResource, _ int) time.Time { return time.Time(e.OccurredAt).UTC() })
	require.Equal(t, []time.Time{trackingAt.Add(-time.Hour)}, observedAt)
	assert.JSONEq(t, `"tracking_denied"`, string(history[0].Properties.Value["observation"]))
	denied := activity(t, env, fixtures.ContactAliceID, systemevent.EmailEngagementTrackingDenied)
	assert.Empty(t, denied)
}

// Of a grant and a refusal of the same moment, the refusal stands, whichever came first.
func TestAGrantAndARefusalOfTheSameMomentLeaveTheRefusal(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)

	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)
	tieAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)
	tie := tieAnswer.Response
	_, regrant := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))

	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, tie.Outcome)
	testhelper.ExternalRefusal(t, regrant, http.StatusConflict)
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, read.State)
}

// The consent is refused for a Destination that is none of its Channel's (a number without its
// country code), for a time to come, and without contacts:write.
func TestAnObservationIsRefusedForABadDestinationInTheFutureOrWithoutContactsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	onSMS := trackingOf("4155550810", time.Time{})
	onSMS.Channel = externalapi.EngagementTrackingChannelSMS
	future := trackingOf(fixtures.ContactAliceEmail, time.Now().Add(24*time.Hour))
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, sms := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, onSMS)
	_, later := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, future)
	_, unscoped := recordTracking(t.Context(), reader, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, time.Time{}))

	testhelper.ExternalRefusal(t, sms, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, later, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, unscoped, http.StatusForbidden)
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, externalapi.EngagementTrackingReadingDefault, read.State)
}

// A contact upsert item may carry the consent of its email address; one that carries it without
// an email fails alone.
func TestABatchUpsertRecordsTheTrackingConsentOfItsItems(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	refusal := externalapi.NewOptContactEngagementTrackingInput(externalapi.ContactEngagementTrackingInput{
		Email: externalapi.NewOptEngagementTrackingObservationInput(externalapi.EngagementTrackingObservationInput{State: externalapi.EngagementTrackingStateDenied}),
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("tracking-no@example.com"), EngagementTracking: refusal},
		{Phone: externalapi.NewOptNilString("+14155550832"), EngagementTracking: refusal},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })
	assert.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed}, statuses)
	assert.Equal(t, "the contact has no email", out.Results[1].Error.Value.Detail.Or(""))
	read := emailTracking(t, c, testhelper.Key(out.Results[0].ContactId.Value))
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, read.State)
	assert.Equal(t, externalapi.EngagementTrackingProvenanceImported, read.Provenance.Value)
}

// recordedThenRecreated records state for a new Contact of address, erases the Contact, creates it
// again and reads its consent.
func recordedThenRecreated(t *testing.T, c *externalapi.Client, address string, state externalapi.EngagementTrackingState) externalapi.EngagementTrackingReading {
	t.Helper()
	// test writes: recording a decision, deleting the Contact and creating it again through /api is the operation under test: the caller asserts the refusal an erasure keeps and the grant it drops
	first, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	// test writes: recording a decision, deleting the Contact and creating it again through /api is the operation under test: the caller asserts the refusal an erasure keeps and the grant it drops
	_, err = recordTracking(t.Context(), c, state, trackingOf(address, trackingAt))
	require.NoError(t, err)
	// test writes: recording a decision, deleting the Contact and creating it again through /api is the operation under test: the caller asserts the refusal an erasure keeps and the grant it drops
	require.NoError(t, c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactId: first.Response.ID}))
	// test writes: recording a decision, deleting the Contact and creating it again through /api is the operation under test: the caller asserts the refusal an erasure keeps and the grant it drops
	again, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	return emailTracking(t, c, testhelper.Key(again.Response.ID)).State
}

// Erasure keeps a refusal, so an address imported again is still not tracked, and drops a grant,
// so it follows the default again (ADR 0120, as an Unsubscribe and a Confirmation).
func TestErasureKeepsARefusalOfTrackingAndDropsAGrant(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead, apitokens.ScopeContactsErase)

	refused := recordedThenRecreated(t, c, "tracking-erased-no@example.com", externalapi.EngagementTrackingStateDenied)
	granted := recordedThenRecreated(t, c, "tracking-erased-yes@example.com", externalapi.EngagementTrackingStateGranted)

	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, refused)
	assert.Equal(t, externalapi.EngagementTrackingReadingDefault, granted)
}

// Erasure drops the time of an erased grant, even where the address's opt-out keeps its stamp: a
// refusal of the address made again that occurred before the grant applies, since nothing of the
// grant stands.
func TestARefusalAfterErasureIsNotSupersededByTheErasedGrant(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead, apitokens.ScopeContactsErase)
	address := "tracking-erased-grant@example.com"
	first, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(address, trackingAt))
	require.NoError(t, err)
	_, err = c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: address, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	require.NoError(t, c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactId: first.Response.ID}))

	refusedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(address, trackingAt.Add(-time.Hour)))

	require.NoError(t, err)
	refused := refusedAnswer.Response
	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, refused.Outcome)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, refused.Consent.State)
}

// A replayed observation, the same state of the same moment, changes nothing and records nothing:
// a sync that sends the consent on every run fills no history.
func TestARepeatedObservationRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)

	againAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))

	require.NoError(t, err)
	again := againAnswer.Response
	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, again.Outcome)
	history := activity(t, env, fixtures.ContactAliceID, systemevent.ContactConsentSuperseded)
	assert.Empty(t, history)
	granted := activity(t, env, fixtures.ContactAliceID, systemevent.EmailEngagementTrackingGranted)
	grantedEmails := lo.Map(granted, func(e siteapi.SiteEventResource, _ int) string { return e.Email.Value })
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, grantedEmails)
}

// An older observation that agrees with the consent standing changes nothing either: it only joins
// the Contact's history as superseded (ADR 0154), once however often a sync replays it.
func TestAnOlderObservationOfTheStandingStateOnlyJoinsTheHistory(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)

	lateAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt.Add(-time.Hour)))
	require.NoError(t, err)
	late := lateAnswer.Response
	replayedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(fixtures.ContactAliceEmail, trackingAt.Add(-time.Hour)))
	require.NoError(t, err)
	replayed := replayedAnswer.Response

	assert.Equal(t, externalapi.EngagementTrackingOutcomeSuperseded, late.Outcome)
	assert.Equal(t, externalapi.EngagementTrackingOutcomeSuperseded, replayed.Outcome)
	history := activity(t, env, fixtures.ContactAliceID, systemevent.ContactConsentSuperseded)
	observedAt := lo.Map(history, func(e siteapi.SiteEventResource, _ int) time.Time { return time.Time(e.OccurredAt).UTC() })
	require.Equal(t, []time.Time{trackingAt.Add(-time.Hour)}, observedAt)
	assert.JSONEq(t, `"tracking_granted"`, string(history[0].Properties.Value["observation"]))
}

// eventsOfAddress is the Events of Acme that name address, as a member finds them by it.
func eventsOfAddress(t *testing.T, env *testhelper.TestEnv, address string) []siteapi.SiteEventResource {
	t.Helper()
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Email: siteapi.NewOptString(address),
	})
	require.NoError(t, err)
	return list.Items
}

// The consent of an address recorded before any Contact held it is the Contact's once one does:
// its Erasure deletes the grant's Event and keeps the refusal's without the address.
func TestErasureReachesTheTrackingEventsOfAnAddressRecordedBeforeItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead, apitokens.ScopeContactsErase)
	refusing, granting := "tracking-early-no@example.com", "tracking-early-yes@example.com"
	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(refusing, trackingAt))
	require.NoError(t, err)
	_, err = recordTracking(t.Context(), c, externalapi.EngagementTrackingStateGranted, trackingOf(granting, trackingAt))
	require.NoError(t, err)
	refusalEvents := eventsOfAddress(t, env, refusing)
	refusalActions := lo.Map(refusalEvents, func(e siteapi.SiteEventResource, _ int) string { return e.Action })
	assert.Equal(t, []string{systemevent.EmailEngagementTrackingDenied}, refusalActions)
	grantEvents := eventsOfAddress(t, env, granting)
	grantActions := lo.Map(grantEvents, func(e siteapi.SiteEventResource, _ int) string { return e.Action })
	assert.Equal(t, []string{systemevent.EmailEngagementTrackingGranted}, grantActions)
	_, err = c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(refusing))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(granting))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	require.NoError(t, c.ContactErasuresCreate(t.Context(), &externalapi.ContactErasureInput{Email: externalapi.NewOptEmailAddress(externalapi.EmailAddress(refusing))}, externalapi.ContactErasuresCreateParams{}))
	require.NoError(t, c.ContactErasuresCreate(t.Context(), &externalapi.ContactErasureInput{Email: externalapi.NewOptEmailAddress(externalapi.EmailAddress(granting))}, externalapi.ContactErasuresCreateParams{}))

	refusalEventsAfter := eventsOfAddress(t, env, refusing)
	assert.Empty(t, refusalEventsAfter)
	grantEventsAfter := eventsOfAddress(t, env, granting)
	assert.Empty(t, grantEventsAfter)
}

// A refusal dated after now (a client clock ahead of ours) is not bounced: it applies as of now.
func TestARefusalDatedInTheFutureAppliesAsOfNow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)

	refusedAnswer, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, time.Now().Add(time.Hour)))

	require.NoError(t, err)
	refused := refusedAnswer.Response
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, refused.Consent.State)
	denied := activity(t, env, fixtures.ContactAliceID, systemevent.EmailEngagementTrackingDenied)
	deniedEmails := lo.Map(denied, func(e siteapi.SiteEventResource, _ int) string { return e.Email.Value })
	require.Equal(t, []string{fixtures.ContactAliceEmail}, deniedEmails)
	assert.False(t, time.Time(denied[0].OccurredAt).After(time.Now()), "dated now, not in the future")
}

// A batch item that grants over a standing refusal fails alone, with the refusal's words.
func TestABatchItemGrantingOverARefusalFails(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	_, err := recordTracking(t.Context(), c, externalapi.EngagementTrackingStateDenied, trackingOf(fixtures.ContactAliceEmail, trackingAt))
	require.NoError(t, err)
	grant := externalapi.NewOptContactEngagementTrackingInput(externalapi.ContactEngagementTrackingInput{
		Email: externalapi.NewOptEngagementTrackingObservationInput(externalapi.EngagementTrackingObservationInput{State: externalapi.EngagementTrackingStateGranted}),
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail), EngagementTracking: grant},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, out.Results[0].Status)
	assert.Contains(t, out.Results[0].Error.Value.Detail.Or(""), "only the person can lift a refusal")
	read := emailTracking(t, c, fixtures.ContactAliceID)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, read.State)
}
