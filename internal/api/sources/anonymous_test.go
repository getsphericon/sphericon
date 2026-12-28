package sources_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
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
	rows, err := env.DB.Scoped(workspaceID).Event().Query().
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

func TestAnonymousCallsAreRecordedOnTheEventSourcesVisitorAndAnIdentifyWithBothIdsStitchesThem(t *testing.T) {
	env := setup(t)
	for _, name := range []string{"track_anonymous", "track_anonymous_later", "page_anonymous"} {
		deliverSegmentOK(t, env, name)
	}
	before := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	seen, err := env.DB.Scoped(fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	outcomes := attemptOutcomes(t, env, "segment")

	deliverSegmentOK(t, env, "identify_anonymous")

	after := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	assert.Equal(t, []string{"Pricing Viewed none", "Plan Compared none", "page.view none"}, before)
	assert.Equal(t, []string{"accepted", "accepted", "accepted"}, outcomes)
	assert.Nil(t, seen.ContactID, "the Visitor is anonymous until an identify binds it")
	assert.Equal(t, int64(fixtures.EventSourceStarkSegmentID), *seen.EventSourceID)
	assert.Equal(t, []string{"Pricing Viewed contact-full", "Plan Compared contact-full", "page.view contact-full"}, after)
}

func TestACallOfABoundAnonymousIdIsRecordedOnItsContact(t *testing.T) {
	env := setup(t)
	deliverSegment(t, env, "identify_anonymous")

	deliverSegmentOK(t, env, "track_anonymous")
	got1 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got1)
}

func TestATrackerVisitorAndAnEventSourceVisitorOfTheSameIdStayApart(t *testing.T) {
	env := setup(t)
	const workspaceID = fixtures.SqTrackerApartID
	const key = "omes_sqtrackerapt_sq-tracker-apart-secret-0000000000000000"
	scoped := env.DB.Scoped(workspaceID)
	whose := func(ref events.VisitorRef, actions ...string) []string {
		return whoseEventsIn(t, env, workspaceID, fixtures.ContactSqTrackerApartPersonID, ref, actions...)
	}
	source := int64(fixtures.EventSourceSqTrackerApartSegmentID)
	sourceVisitor := events.VisitorRef{EventSourceID: &source, VisitorID: anonymousID}
	deliverOK := func(message string) {
		rec := deliver(t, env, delivery{path: segmentPath, key: key, body: recorded(t, "segment", message)})
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	deliverOK("track_anonymous")

	deliverOK("identify_anonymous")
	tracker, err := scoped.Visitor().Query().Where(visitors.Ref{VisitorID: anonymousID}.Match()...).Only(t.Context())
	require.NoError(t, err)
	fromSource, err := scoped.Visitor().Query().Where(visitor.VisitorID(anonymousID), visitor.EventSourceIDNotNil()).Only(t.Context())
	require.NoError(t, err)
	got2 := whose(events.VisitorRef{VisitorID: anonymousID}, "Tracker Viewed")
	assert.Equal(t, []string{"Tracker Viewed none"}, got2, "binding the Event source's Visitor moves no Event of the tracker's")
	got3 := whose(sourceVisitor, "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got3)
	assert.Nil(t, tracker.ContactID)
	assert.NotNil(t, fromSource.ContactID)
}

func TestTwoEventSourcesKeepTheSameAnonymousIdApart(t *testing.T) {
	env := setup(t)
	track := recorded(t, "segment", "track_anonymous")
	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: track})
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: track})

	deliverSegmentOK(t, env, "identify_anonymous")

	rudder := int64(fixtures.EventSourceStarkRudderStackID)
	got4 := whoseEvents(t, env, events.VisitorRef{EventSourceID: &rudder, VisitorID: anonymousID}, "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed none"}, got4)
	got5 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got5)
}

func TestAClaimIdentifyNeverTakesAVisitorBoundToAnotherContact(t *testing.T) {
	env := setup(t)
	deliverSegment(t, env, "identify_anonymous")
	deliverSegment(t, env, "track_anonymous")

	deliverSegmentOK(t, env, "identify_anonymous_other_user")
	row, err := env.DB.Scoped(fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *row.ContactID)
	got6 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got6)
	ada := starkContact(t, env, "user-ada")
	assert.Equal(t, "user-ada", *ada.SubjectID, "the claim still creates its Contact")
}

func TestATrackerIdentifyOfTheSameIdStitchesNoAttemptOfAnEventSource(t *testing.T) {
	env := setup(t)
	scoped := env.DB.Scoped(fixtures.StarkID)
	deliverSegment(t, env, "track_anonymous")

	// test writes: the tracker's bind of the id to a Contact is the operation whose effect on the source's attempt is asserted
	_, err := testhelper.Module[*visitors.Module](env).BindIn(t.Context(), scoped, visitors.BindInput{
		Visitor: visitors.Ref{VisitorID: anonymousID}, ContactID: fixtures.ContactStarkFullID})
	require.NoError(t, err)

	rows, err := scoped.TrackingAttempt().Query().Where(trackingattempt.VisitorID(anonymousID)).All(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	for _, row := range rows {
		assert.Equal(t, int64(fixtures.EventSourceStarkSegmentID), *row.EventSourceID, "an attempt through an Event source names it")
		assert.Nil(t, row.ContactID, "the tracker's identify of the same id leaves the attempt anonymous")
	}
}

func TestAnIdentifyThroughAnEventSourceStitchesItsAttemptsAndNoTrackerAttempt(t *testing.T) {
	env := setup(t)
	scoped := env.DB.Scoped(fixtures.StarkID)
	deliverSegment(t, env, "track_anonymous")
	// The tracker's own attempt of the same raw id.
	attempts, err := (&trackingattempts.Request{ID: "tracker-1", Source: "browser", Received: time.Now(), Call: trackingcall.Event}).
		Begin(t.Context(), scoped, []map[string]any{{"visitorId": anonymousID, "action": "Tracker Viewed"}}, trackingattempts.Result{Outcome: "accepted"})
	require.NoError(t, err)

	deliverSegmentOK(t, env, "identify_anonymous")
	tracker, err := scoped.TrackingAttempt().Get(t.Context(), attempts[0].ID)
	require.NoError(t, err)
	assert.Nil(t, tracker.ContactID, "the tracker's attempt is not the Event source's Visitor's")
	fromSource, err := scoped.TrackingAttempt().Query().Where(trackingattempt.VisitorID(anonymousID), trackingattempt.EventSourceIDNotNil(), trackingattempt.Action("Pricing Viewed")).All(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, fromSource)
	for _, row := range fromSource {
		require.NotNil(t, row.ContactID)
		assert.Equal(t, int64(fixtures.ContactStarkFullID), *row.ContactID)
	}
}

func TestRevokingTheKeyClosesTheIntakeAndIssuingOneAgainKeepsTheVisitorsBindings(t *testing.T) {
	env := setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	scoped := env.DB.Scoped(fixtures.StarkID)
	deliverSegment(t, env, "identify_anonymous")

	// test writes: revoking the key is the operation that closes the intake, which the test asserts
	require.NoError(t, sources.RevokeKey(t.Context(), scoped, fixtures.EventSourceStarkSegmentDefaultID))
	closed := deliverSegment(t, env, "track_anonymous")
	require.Equal(t, http.StatusUnauthorized, closed.Code, closed.Body.String())

	// test writes: issuing the key again is the operation whose reopened intake and kept bindings the test asserts
	issued, err := sources.ReissueKey(t.Context(), scoped, fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)
	deliverOK(t, env, delivery{path: segmentPath, key: issued.Key, body: recorded(t, "segment", "track_anonymous")})
	got7 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got7)
	only, err := scoped.Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *only.ContactID)
}
