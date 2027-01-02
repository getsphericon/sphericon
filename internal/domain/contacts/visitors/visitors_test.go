package visitors_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// queuedCollected decodes every CollectedEvent the test published.
func queuedCollected(t *testing.T, env *testhelper.TestEnv) []*events.CollectedEvent {
	t.Helper()
	return testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
}

// collect hands evts to Collect as a tracker's batch sent now, each with an id of its own.
func collect(t *testing.T, env *testhelper.TestEnv, workspaceID int64, evts ...visitors.CollectEventInput) []batch.Item[struct{}] {
	t.Helper()
	for i := range evts {
		evts[i].ClientEventID = lo.CoalesceOrEmpty(evts[i].ClientEventID, "evt-"+strconv.Itoa(i))
	}
	// test writes: the batch is the operation under test: each caller asserts what it recorded or refused
	result, err := testhelper.Module[*visitors.Module](env).Collect(t.Context(), scoped.New(env.DB, workspaceID), visitors.CollectInput{
		Events: evts, SentAt: batchTime, MaxEventBytes: 1000,
	})
	require.NoError(t, err)
	return result.Items
}

// batchTime is the client's clock as it sends a batch of these tests, months off the server's.
var batchTime = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

func TestCollectCarriesTheIdentityTheDeviceResolvesTo(t *testing.T) {
	received := time.Date(2026, 8, 20, 15, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return received }))
	ctx := t.Context()
	at := batchTime.Add(-3 * time.Hour)
	// Fixture: the device dev-known was identified as ContactStarkFull.
	collect(t, env, fixtures.StarkID,
		visitors.CollectEventInput{VisitorID: " dev-known ", Action: "signup", Properties: map[string]any{"plan": "pro"}, OccurredAt: &at},
		visitors.CollectEventInput{VisitorID: "dev-anon", Action: "page_view"},
	)

	got := queuedCollected(t, env)
	visitorIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	require.Equal(t, []string{"dev-known", "dev-anon"}, visitorIDs)
	known, anon := got[0], got[1]
	assert.Equal(t, "signup", known.Action)
	assert.EqualValues(t, fixtures.ContactStarkFullID, known.ContactID)
	assert.Equal(t, fixtures.ContactStarkFullEmail, known.Email)
	assert.Equal(t, "user-1", known.SubjectID)
	assert.Equal(t, "dev-known", known.VisitorID)
	assert.Equal(t, "pro", known.Properties["plan"])
	assert.Equal(t, received.Add(-3*time.Hour), known.OccurredAt.UTC(), "three hours old by the client's clock")

	assert.Equal(t, "page_view", anon.Action)
	assert.Zero(t, anon.ContactID, "an unidentified device is anonymous")
	assert.Equal(t, "dev-anon", anon.VisitorID)
	assert.Equal(t, received, anon.OccurredAt.UTC(), "an event with no time happened as it was received")

	unseen, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.StarkID), visitor.VisitorID("dev-anon")).Only(ctx)
	require.NoError(t, err, "an unseen device is recorded on first event")
	assert.Nil(t, unseen.ContactID, "an unidentified device is anonymous")
}

// Deleting a Contact clears its Visitors' contact_id (ON DELETE SET NULL), so the device of a
// deleted Contact is anonymous again.
func TestCollectTreatsTheDeviceOfADeletedContactAsAnonymous(t *testing.T) {
	env := testhelper.Setup(t)

	collect(t, env, fixtures.StarkID, visitors.CollectEventInput{VisitorID: fixtures.VisitorStarkVanishedVisitorID, Action: "login"})
	got := queuedCollected(t, env)
	visitorIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	require.Equal(t, []string{fixtures.VisitorStarkVanishedVisitorID}, visitorIDs)
	assert.Zero(t, got[0].ContactID)
}

// A collected event outside the contract's bounds (its visitor id, action, client event id or size) is
// refused alone, whichever driver collects it: the events around it are recorded.
func TestCollectRefusesOnlyTheEventOutsideTheContractsBounds(t *testing.T) {
	for name, bad := range map[string]visitors.CollectEventInput{
		"a blank visitor id":         {VisitorID: " ", Action: "login"},
		"a visitor id too long":      {VisitorID: strings.Repeat("v", 256), Action: "login"},
		"no action":                  {VisitorID: "dev-bounded"},
		"an action too long":         {VisitorID: "dev-bounded", Action: strings.Repeat("a", 256)},
		"a client event id too long": {VisitorID: "dev-bounded", Action: "login", ClientEventID: strings.Repeat("c", 256)},
		"a reserved action":          {VisitorID: "dev-bounded", Action: systemevent.EmailOpened},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			items := collect(t, env, fixtures.AcmeID,
				visitors.CollectEventInput{VisitorID: "dev-bounded", Action: "viewed"}, bad, visitors.CollectEventInput{VisitorID: "dev-bounded", Action: "signed_up"})

			recorded := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) string { return e.Action })
			assert.Equal(t, []string{"viewed", "signed_up"}, recorded)
			require.NoError(t, items[0].Err)
			assert.True(t, validation.IsRefusal(items[1].Err), "%v", items[1].Err)
			require.NoError(t, items[2].Err)
		})
	}
}

// A resent batch opens with what was recorded the first time: the events after it still get the Contact
// of their Visitor.
func TestAnEventAfterARepeatedOneKeepsTheContactOfItsVisitor(t *testing.T) {
	env := testhelper.Setup(t)
	first := visitors.CollectEventInput{VisitorID: "dev-known", Action: "first", ClientEventID: "first"}
	collect(t, env, fixtures.StarkID, first)

	collect(t, env, fixtures.StarkID, first, visitors.CollectEventInput{VisitorID: "dev-known", Action: "second", ClientEventID: "second"})

	recorded := queuedCollected(t, env)
	actions := lo.Map(recorded, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"first", "second"}, actions)
	assert.Equal(t, recorded[0].ContactID, recorded[1].ContactID)
	assert.NotZero(t, recorded[1].ContactID)
}

func TestCollectRefusesOnlyTheEventOverTheSizeCap(t *testing.T) {
	env := testhelper.Setup(t)

	items := collect(t, env, fixtures.AcmeID,
		visitors.CollectEventInput{VisitorID: "dev-large", Action: "large", Bytes: 1001}, visitors.CollectEventInput{VisitorID: "dev-large", Action: "at the cap", Bytes: 1000})

	recorded := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) string { return e.Action })
	assert.Equal(t, []string{"at the cap"}, recorded)
	require.ErrorAs(t, items[0].Err, new(*http.MaxBytesError))
}

// No event is recorded in the future: one dated after its batch was sent happened as it was received.
func TestAnEventDatedAfterItsBatchHappenedWhenItWasReceived(t *testing.T) {
	received := time.Date(2026, 8, 20, 15, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return received }))

	collect(t, env, fixtures.AcmeID, visitors.CollectEventInput{VisitorID: "dev-future", Action: "login", OccurredAt: new(batchTime.Add(time.Hour))})

	times := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) time.Time { return e.OccurredAt.UTC() })
	assert.Equal(t, []time.Time{received}, times)
}

// The browser that asks for a chat is seen by it: Passerby's Visitor of 500 days ago is not past a period any more.
func TestAskingForAChatMarksTheVisitorSeen(t *testing.T) {
	env := testhelper.Setup(t)
	passerby := scoped.New(env.DB, fixtures.PasserbyID)

	// test writes: the ask is the operation under test
	got, err := testhelper.Module[*visitors.Module](env).EnsureIn(t.Context(), passerby, "vis-long-ago")

	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.VisitorPasserbyLongAgoID), got.ID)
	stored := passerby.Visitor().Query().Where(visitor.ID(got.ID)).OnlyX(t.Context())
	assert.WithinDuration(t, time.Now(), stored.LastSeenAt, time.Hour)
}
