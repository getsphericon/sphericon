package eventrecording_test

import (
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// connectedAt is when the stream of these tests was connected: longer ago than the live window.
var connectedAt = testNow.Add(-10 * 24 * time.Hour)

const leadAction = "Lead Submitted"

// lead is a form a person sent at at, as a reconciliation reads it.
func lead(email, phone string, at time.Time) eventrecording.SyncedEvent {
	return eventrecording.SyncedEvent{
		Track: &v1.EventSourceResult{
			MessageId: "lead-1", Email: email, Phone: phone, OccurredAt: timestamppb.New(at),
			Operation: &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: leadAction}},
		},
		Namespace: "history:ads:account:leads", LiveSince: &connectedAt,
	}
}

// named is item with what the service says of its person.
func named(item eventrecording.SyncedEvent, traits string) eventrecording.SyncedEvent {
	item.Identify = &v1.EventSourceResult{
		MessageId: item.Track.GetMessageId(),
		Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{TraitsJson: []byte(traits)}},
	}
	return item
}

func recordSynced(t *testing.T, env *testhelper.TestEnv, item eventrecording.SyncedEvent) (recorded bool, err error) {
	t.Helper()
	err = env.Bus.WithinCollectionTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		// test writes: the Event whose recording every caller checks.
		recorded, err = newModule(env).RecordSyncedEventIn(t.Context(), ts, item)
		return err
	})
	return recorded, err
}

// What a service reports from the connection of its stream on is news: it creates the person it names
// and starts what waits for it. What happened before is history of the people already known.
func TestASyncedEventOfSomeoneNewIsNewsFromTheConnectionOn(t *testing.T) {
	recent := testNow.Add(-time.Hour)
	imported := lead("new@example.com", "", recent)
	imported.LiveSince = nil
	byEmail := person{Email: "new@example.com", Source: contactsource.DataSource}
	for name, tc := range map[string]struct {
		item     eventrecording.SyncedEvent
		created  []person
		recorded bool
		live     []string
	}{
		"by email":                     {lead("new@example.com", "", recent), []person{byEmail}, true, []string{leadAction}},
		"by phone alone":               {lead("", "+1 415 555 0199", recent), []person{{Phone: "+14155550199", Source: contactsource.DataSource}}, true, []string{leadAction}},
		"by a phone nobody can read":   {lead("", "555", recent), []person{}, false, []string{}},
		"read after the live window":   {lead("new@example.com", "", testNow.Add(-liveWindow-time.Hour)), []person{byEmail}, true, []string{}},
		"from before the connection":   {lead("new@example.com", "", connectedAt.Add(-time.Hour)), []person{}, false, []string{}},
		"in an import of what is past": {imported, []person{}, false, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := newestContact(t, env)

			recorded, err := recordSynced(t, env, tc.item)
			require.NoError(t, err)
			repeated, err := recordSynced(t, env, tc.item)
			require.NoError(t, err)

			assert.Equal(t, tc.recorded, recorded)
			assert.False(t, repeated, "a window read again records nothing")
			created := createdSince(t, env, before)
			assert.Equal(t, tc.created, created)
			live := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) string { return e.Action })
			assert.Equal(t, tc.live, live)
			welcomed := lo.FilterMap(env.StoredEvents(t, "contact.created"), func(e *ent.Event, _ int) (string, bool) {
				return leadAction, lo.FromPtr(e.ContactID) > before && !events.WasHistory(e)
			})
			assert.Equal(t, tc.live, welcomed, "nothing welcomes a person read too late")
		})
	}
}

// What the service says of the person comes with the first read of the Event only, so an erased
// person does not come back with a window read again.
func TestASyncedEventBringsWhatTheServiceSaysOfItsPersonOnce(t *testing.T) {
	env := testhelper.Setup(t)
	item := named(lead("new@example.com", "+14155550199", testNow.Add(-time.Hour)), `{"firstName":"Ada","lastName":"Byron"}`)

	_, err := recordSynced(t, env, item)
	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Get(t.Context(), newestContact(t, env))
	require.NoError(t, err)
	assert.Equal(t, person{Email: "new@example.com", Phone: "+14155550199", Source: contactsource.DataSource}, personOf(created))
	assert.Equal(t, []string{"Ada", "Byron"}, []string{lo.FromPtr(created.FirstName), lo.FromPtr(created.LastName)})

	item.Identify.GetIdentify().TraitsJson = []byte(`{"firstName":"Changed"}`)
	_, err = recordSynced(t, env, item)
	require.NoError(t, err)
	again, err := env.Unscoped.Contact.Get(t.Context(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Ada", lo.FromPtr(again.FirstName))
}

// An email of one Contact and the phone of another do not make one person of the two: the Event is of
// the one the email names, and neither changes its keys.
func TestASyncedEventMergesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	before := newestContact(t, env)
	keysOf := func(id int64) person {
		c, err := env.Unscoped.Contact.Get(t.Context(), id)
		require.NoError(t, err)
		return personOf(c)
	}
	alice, texter := keysOf(fixtures.ContactAliceID), keysOf(fixtures.ContactTexterID)

	recorded, err := recordSynced(t, env, named(lead(fixtures.ContactAliceEmail, texter.Phone, testNow.Add(-time.Hour)), `{"lastName":"Byron"}`))
	require.NoError(t, err)

	assert.True(t, recorded)
	attached := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) int64 { return e.ContactID })
	assert.Equal(t, []int64{fixtures.ContactAliceID}, attached)
	assert.Equal(t, alice, keysOf(fixtures.ContactAliceID))
	assert.Equal(t, texter, keysOf(fixtures.ContactTexterID))
	created := createdSince(t, env, before)
	assert.Empty(t, created)
}
