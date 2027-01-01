package sources_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// anonymousID is the anonymousId of the recorded messages of an anonymous person.
const anonymousID = "0f6c2a9e-3b51-4d08-a7c4-e5b19d8f3c70"

// whoseEvents is, for each Event of the actions, "<action> <Contact id or none>", in order, among the
// Events of the Visitor ref names (its id in the namespace of its Event source, or the tracker's).
func whoseEvents(t *testing.T, env *testhelper.TestEnv, ref events.VisitorRef, actions ...string) []string {
	t.Helper()
	return whoseEventsIn(t, env, fixtures.StarkID, fixtures.ContactStarkFullID, ref, actions...)
}

// whoseEventsIn is whoseEvents in a Workspace whose Contact of user-1 is full.
func whoseEventsIn(t *testing.T, env *testhelper.TestEnv, workspaceID, full int64, ref events.VisitorRef, actions ...string) []string {
	t.Helper()
	rows, err := scoped.New(env.DB, workspaceID).Event().Query().
		Where(ref.EventMatch(), event.ActionIn(actions...)).Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, e := range rows {
		out[i] = e.Action + " " + idText(e.ContactID, full)
	}
	return out
}

func idText(id *int64, full int64) string {
	if id == nil {
		return "none"
	}
	return "contact-" + lo.Ternary(*id == full, "full", "other")
}

func segmentVisitor() events.VisitorRef {
	id := int64(fixtures.EventSourceStarkSegmentID)
	return events.VisitorRef{EventSourceID: &id, VisitorID: anonymousID}
}

func TestAnonymousCallsAreRecordedOnTheEventSourcesVisitor(t *testing.T) {
	env := setup(t)

	segmentBatch(t, env, "track_anonymous", "track_anonymous_later", "page_anonymous")

	got := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	seen, err := scoped.New(env.DB, fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, []string{"Pricing Viewed none", "Plan Compared none", "page.view none"}, got)
	assert.Equal(t, []string{"accepted", "accepted", "accepted"}, outcomes)
	assert.Nil(t, seen.ContactID, "the Visitor is anonymous until an identify binds it")
	assert.Equal(t, int64(fixtures.EventSourceStarkSegmentID), *seen.EventSourceID)
}

func TestAnIdentifyWithBothIdsStitchesTheVisitorsEvents(t *testing.T) {
	env := setup(t)

	segmentBatch(t, env, "track_anonymous", "track_anonymous_later", "page_anonymous", "identify_anonymous")

	got := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	assert.Equal(t, []string{"Pricing Viewed contact-full", "Plan Compared contact-full", "page.view contact-full"}, got)
}

// SqTrackerApart's source bound "fixture-bound-device" to its person (fixtures).
func TestACallOfABoundAnonymousIdIsRecordedOnItsContact(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: segmentPath, key: sqTrackerApartKey, body: boundDeviceTrack(t)})

	got := boundDeviceEvents(t, env)
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got)
}

// sqTrackerApartKey is the Key of SqTrackerApart's Segment Event source.
const sqTrackerApartKey = "omes_sqtrackerapt_sq-tracker-apart-secret-0000000000000000"

func boundDeviceTrack(t *testing.T) string {
	t.Helper()
	return testhelper.Document(t, map[string]any{"type": "track", "event": "Pricing Viewed", "anonymousId": "fixture-bound-device", "messageId": "bound-device"})
}

// boundDeviceEvents are whose the Events of "fixture-bound-device" are.
func boundDeviceEvents(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	source := int64(fixtures.EventSourceSqTrackerApartSegmentID)
	return whoseEventsIn(t, env, fixtures.SqTrackerApartID, fixtures.ContactSqTrackerApartPersonID,
		events.VisitorRef{EventSourceID: &source, VisitorID: "fixture-bound-device"}, "Pricing Viewed")
}

func TestATrackerVisitorAndAnEventSourceVisitorOfTheSameIdStayApart(t *testing.T) {
	env := setup(t)
	scope := scoped.New(env.DB, fixtures.SqTrackerApartID)
	whose := func(ref events.VisitorRef, actions ...string) []string {
		return whoseEventsIn(t, env, fixtures.SqTrackerApartID, fixtures.ContactSqTrackerApartPersonID, ref, actions...)
	}
	source := int64(fixtures.EventSourceSqTrackerApartSegmentID)
	sourceVisitor := events.VisitorRef{EventSourceID: &source, VisitorID: anonymousID}
	body := batchOf(t, recorded(t, "segment", "track_anonymous"), recorded(t, "segment", "identify_anonymous"))

	deliverOK(t, env, delivery{path: segmentPath, key: sqTrackerApartKey, body: body})

	tracker, err := scope.Visitor().Query().Where(visitors.Ref{VisitorID: anonymousID}.Match()...).Only(t.Context())
	require.NoError(t, err)
	fromSource, err := scope.Visitor().Query().Where(visitor.VisitorID(anonymousID), visitor.EventSourceIDNotNil()).Only(t.Context())
	require.NoError(t, err)
	trackerEvents := whose(events.VisitorRef{VisitorID: anonymousID}, "Tracker Viewed")
	sourceEvents := whose(sourceVisitor, "Pricing Viewed")
	assert.Equal(t, []string{"Tracker Viewed none"}, trackerEvents, "binding the Event source's Visitor moves no Event of the tracker's")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, sourceEvents)
	assert.Nil(t, tracker.ContactID)
	assert.NotNil(t, fromSource.ContactID)
}

// The RudderStack source already holds an Event of the anonymousId "two-sources-device": the same
// id at the Segment source is another Visitor, and its Identify binds only its own.
func TestTwoEventSourcesKeepTheSameAnonymousIdApart(t *testing.T) {
	env := setup(t)
	body := testhelper.Document(t, map[string]any{"batch": []map[string]any{
		{"type": "track", "messageId": "two-sources-track", "anonymousId": "two-sources-device", "event": "Pricing Viewed"},
		{"type": "identify", "messageId": "two-sources-identify", "anonymousId": "two-sources-device", "userId": "user-1"},
	}})

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	rudder, segment := int64(fixtures.EventSourceStarkRudderStackID), int64(fixtures.EventSourceStarkSegmentID)
	rudderEvents := whoseEvents(t, env, events.VisitorRef{EventSourceID: &rudder, VisitorID: "two-sources-device"}, "Pricing Viewed")
	segmentEvents := whoseEvents(t, env, events.VisitorRef{EventSourceID: &segment, VisitorID: "two-sources-device"}, "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed none"}, rudderEvents)
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, segmentEvents)
}

func TestAClaimIdentifyNeverTakesAVisitorBoundToAnotherContact(t *testing.T) {
	env := setup(t)

	segmentBatch(t, env, "identify_anonymous", "track_anonymous", "identify_anonymous_other_user")

	row, err := scoped.New(env.DB, fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	got := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	ada := starkContact(t, env, "user-ada")
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *row.ContactID)
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got)
	assert.Equal(t, "user-ada", *ada.SubjectID, "the claim still creates its Contact")
}

func TestATrackerIdentifyOfTheSameIdStitchesNoAttemptOfAnEventSource(t *testing.T) {
	env := setup(t)
	scope := scoped.New(env.DB, fixtures.StarkID)
	deliverSegmentOK(t, env, "track_anonymous")

	// test writes: the tracker's bind of the id to a Contact is the operation whose effect on the source's attempt is asserted
	_, err := testhelper.Module[*visitors.Module](env).BindIn(t.Context(), scope, visitors.BindInput{
		Visitor: visitors.Ref{VisitorID: anonymousID}, ContactID: fixtures.ContactStarkFullID})
	require.NoError(t, err)

	rows, err := scope.TrackingAttempt().Query().Where(trackingattempt.VisitorID(anonymousID)).All(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	for _, row := range rows {
		assert.Equal(t, int64(fixtures.EventSourceStarkSegmentID), *row.EventSourceID, "an attempt through an Event source names it")
		assert.Nil(t, row.ContactID, "the tracker's identify of the same id leaves the attempt anonymous")
	}
}

func TestAnIdentifyThroughAnEventSourceStitchesItsAttemptsAndNoTrackerAttempt(t *testing.T) {
	env := setup(t)
	scope := scoped.New(env.DB, fixtures.StarkID)
	// The tracker's own attempt of the same raw id.
	attempts, err := (&trackingattempts.Request{ID: "tracker-1", Source: "browser", Received: time.Now(), Call: trackingcall.Event}).
		Begin(t.Context(), scope, []map[string]any{{"visitorId": anonymousID, "action": "Tracker Viewed"}}, trackingattempts.Result{Outcome: "accepted"})
	require.NoError(t, err)

	segmentBatch(t, env, "track_anonymous", "identify_anonymous")

	tracker, err := scope.TrackingAttempt().Get(t.Context(), attempts[0].ID)
	require.NoError(t, err)
	assert.Nil(t, tracker.ContactID, "the tracker's attempt is not the Event source's Visitor's")
	fromSource, err := scope.TrackingAttempt().Query().Where(trackingattempt.VisitorID(anonymousID), trackingattempt.EventSourceIDNotNil(), trackingattempt.Action("Pricing Viewed")).All(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, fromSource)
	for _, row := range fromSource {
		require.NotNil(t, row.ContactID)
		assert.Equal(t, int64(fixtures.ContactStarkFullID), *row.ContactID)
	}
}

func TestIssuingAKeyAgainKeepsTheVisitorsBindings(t *testing.T) {
	env := setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	scope := scoped.New(env.DB, fixtures.SqTrackerApartID)
	// test writes: revoking the key and issuing it again are the operations whose kept bindings the test asserts
	require.NoError(t, sources.RevokeKey(t.Context(), scope, fixtures.EventSourceSqTrackerApartSegmentDefaultID))
	// test writes: the reissue is the operation whose kept bindings the test asserts
	issued, err := sources.ReissueKey(t.Context(), scope, fixtures.EventSourceSqTrackerApartSegmentDefaultID)
	require.NoError(t, err)

	deliverOK(t, env, delivery{path: segmentPath, key: issued.Key, body: boundDeviceTrack(t)})

	got := boundDeviceEvents(t, env)
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got)
}
