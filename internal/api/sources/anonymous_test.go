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
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// anonymousID is the anonymousId of the recorded messages of an anonymous person.
const anonymousID = "0f6c2a9e-3b51-4d08-a7c4-e5b19d8f3c70"

// whoseEvents is, for each Event of the actions, "<action> <Contact id or none>", in order, among the
// Events of the Visitor ref names (its id in the namespace of its Event source, or the tracker's).
func whoseEvents(t *testing.T, env *testhelper.TestEnv, ref events.VisitorRef, actions ...string) []string {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.StarkID).Event().Query().
		Where(ref.EventMatch(), event.ActionIn(actions...)).Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, e := range rows {
		out[i] = e.Action + " " + idText(e.ContactID)
	}
	return out
}

func idText(id *int64) string {
	if id == nil {
		return "none"
	}
	return "contact-" + lo.Ternary(*id == fixtures.ContactStarkFullID, "full", "other")
}

func segmentVisitor() events.VisitorRef {
	id := int64(fixtures.EventSourceStarkSegmentID)
	return events.VisitorRef{EventSourceID: &id, VisitorID: anonymousID}
}

func TestAnonymousCallsAreRecordedOnTheEventSourcesVisitorAndAnIdentifyWithBothIdsStitchesThem(t *testing.T) {
	env := setup(t)
	for _, name := range []string{"track_anonymous", "track_anonymous_later", "page_anonymous"} {
		rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", name)})
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	before := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	seen, err := env.DB.Scoped(fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	outcomes := attemptOutcomes(t, env, "segment")

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	after := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed", "Plan Compared", "page.view")
	assert.Equal(t, []string{"Pricing Viewed none", "Plan Compared none", "page.view none"}, before)
	assert.Equal(t, []string{"accepted", "accepted", "accepted"}, outcomes)
	assert.Nil(t, seen.ContactID, "the Visitor is anonymous until an identify binds it")
	assert.Equal(t, int64(fixtures.EventSourceStarkSegmentID), *seen.EventSourceID)
	assert.Equal(t, []string{"Pricing Viewed contact-full", "Plan Compared contact-full", "page.view contact-full"}, after)
}

func TestACallOfABoundAnonymousIdIsRecordedOnItsContact(t *testing.T) {
	env := setup(t)
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got1 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got1)
}

func TestATrackerVisitorAndAnEventSourceVisitorOfTheSameIdStayApart(t *testing.T) {
	env := setup(t)
	scoped := env.DB.Scoped(fixtures.StarkID)
	require.NoError(t, testhelper.Module[*visitors.Module](env).Collect(t.Context(), scoped, []visitors.CollectEventInput{{VisitorID: anonymousID, Action: "Tracker Viewed"}}))
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	tracker, err := scoped.Visitor().Query().Where(visitors.Ref{VisitorID: anonymousID}.Match()...).Only(t.Context())
	require.NoError(t, err)
	fromSource, err := scoped.Visitor().Query().Where(visitor.VisitorID(anonymousID), visitor.EventSourceIDNotNil()).Only(t.Context())
	require.NoError(t, err)
	got2 := whoseEvents(t, env, events.VisitorRef{VisitorID: anonymousID}, "Tracker Viewed")
	assert.Equal(t, []string{"Tracker Viewed none"}, got2, "binding the Event source's Visitor moves no Event of the tracker's")
	got3 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got3)
	assert.Nil(t, tracker.ContactID)
	assert.NotNil(t, fromSource.ContactID)
}

func TestTwoEventSourcesKeepTheSameAnonymousIdApart(t *testing.T) {
	env := setup(t)
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})
	deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "segment", "track_anonymous")})

	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})

	rudder := int64(fixtures.EventSourceStarkRudderStackID)
	got4 := whoseEvents(t, env, events.VisitorRef{EventSourceID: &rudder, VisitorID: anonymousID}, "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed none"}, got4)
	got5 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got5)
}

func TestAClaimIdentifyNeverTakesAVisitorBoundToAnotherContact(t *testing.T) {
	env := setup(t)
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous_other_user")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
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
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})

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
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})
	// The tracker's own attempt of the same raw id.
	attempts, err := (&events.TrackingRequest{ID: "tracker-1", Source: "browser", Received: time.Now()}).
		BeginAttempts(t.Context(), scoped, []map[string]any{{"visitorId": anonymousID, "action": "Tracker Viewed"}}, events.AttemptResult{Outcome: "accepted"})
	require.NoError(t, err)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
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
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})

	require.NoError(t, sources.RevokeKey(t.Context(), scoped, eventsource.PlatformSegment))
	closed := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "track_anonymous")})
	require.Equal(t, http.StatusUnauthorized, closed.Code, closed.Body.String())

	issued, err := sources.IssueKey(t.Context(), scoped, eventsource.PlatformSegment)
	require.NoError(t, err)
	rec := deliver(t, env, delivery{path: segmentPath, key: issued.Key, body: recorded(t, "segment", "track_anonymous")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got7 := whoseEvents(t, env, segmentVisitor(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got7)
	only, err := scoped.Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *only.ContactID)
}
