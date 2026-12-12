package sources_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventsource"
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
// Events of the Visitor whose Event key is key.
func whoseEvents(t *testing.T, env *testhelper.TestEnv, key string, actions ...string) []string {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.StarkID).Event().Query().
		Where(event.VisitorID(key), event.ActionIn(actions...)).Order(ent.Asc(event.FieldID)).All(t.Context())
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

func segmentVisitorKey() string {
	id := int64(fixtures.EventSourceStarkSegmentID)
	return events.VisitorKey(&id, anonymousID)
}

func TestAnonymousCallsAreRecordedOnTheEventSourcesVisitorAndAnIdentifyWithBothIdsStitchesThem(t *testing.T) {
	env := setup(t)
	for _, name := range []string{"track_anonymous", "track_anonymous_later", "page_anonymous"} {
		rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", name)})
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	before := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed", "Plan Compared", "page.view")
	seen, err := env.DB.Scoped(fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	outcomes := attemptOutcomes(t, env, "segment")

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	after := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed", "Plan Compared", "page.view")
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
	got1 := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed")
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
	got2 := whoseEvents(t, env, anonymousID, "Tracker Viewed")
	assert.Equal(t, []string{"Tracker Viewed none"}, got2, "binding the Event source's Visitor moves no Event of the tracker's")
	got3 := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed")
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
	got4 := whoseEvents(t, env, events.VisitorKey(&rudder, anonymousID), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed none"}, got4)
	got5 := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed")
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
	got6 := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got6)
	ada := starkContact(t, env, "user-ada")
	assert.Equal(t, "user-ada", *ada.SubjectID, "the claim still creates its Contact")
}

func TestRemovingAndRestoringAnEventSourceKeepsItsVisitorsBindings(t *testing.T) {
	env := setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	scoped := env.DB.Scoped(fixtures.StarkID)
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_anonymous")})
	_, err := sources.Archive(t.Context(), scoped, fixtures.EventSourceStarkSegmentID)
	require.NoError(t, err)
	issued, err := sources.Create(t.Context(), scoped, eventsource.PlatformSegment)
	require.NoError(t, err)

	rec := deliver(t, env, delivery{path: segmentPath, key: issued.Key, body: recorded(t, "segment", "track_anonymous")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got7 := whoseEvents(t, env, segmentVisitorKey(), "Pricing Viewed")
	assert.Equal(t, []string{"Pricing Viewed contact-full"}, got7)
	only, err := scoped.Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *only.ContactID)
}
