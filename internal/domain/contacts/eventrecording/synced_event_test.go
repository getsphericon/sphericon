package eventrecording_test

import (
	"net"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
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
	// test writes: the preparation reads domains only.
	record := newModule(env).PrepareSyncedEvents(t.Context(), []eventrecording.SyncedEvent{item})
	err = env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		// test writes: the Event whose recording every caller checks.
		recorded, err = record(t.Context(), ts, item)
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
	byEmail := person{Email: "new@example.com", CreatedVia: createdvia.DataSource}
	for name, tc := range map[string]struct {
		item     eventrecording.SyncedEvent
		created  []person
		recorded bool
		live     []string
	}{
		"by email":                     {lead("new@example.com", "", recent), []person{byEmail}, true, []string{leadAction}},
		"by phone alone":               {lead("", "+1 415 555 0199", recent), []person{{Phone: "+14155550199", CreatedVia: createdvia.DataSource}}, true, []string{leadAction}},
		"by a phone nobody can read":   {lead("", "555", recent), []person{}, false, []string{}},
		"read after the live window":   {lead("new@example.com", "", testNow.Add(-liveWindow-time.Hour)), []person{byEmail}, true, []string{}},
		"at the connection itself":     {lead("new@example.com", "", connectedAt), []person{byEmail}, true, []string{}},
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
	assert.Equal(t, person{Email: "new@example.com", Phone: "+14155550199", CreatedVia: createdvia.DataSource}, personOf(created))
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

// History is recorded of a Contact the Workspace knows, starts nothing and says nothing new of them.
func TestASyncedEventFromThePastIsHistoryOfAKnownContact(t *testing.T) {
	env := testhelper.Setup(t)
	alice, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err)
	past := named(lead(fixtures.ContactAliceEmail, "", testNow.Add(-time.Hour)), `{"firstName":"Changed","lastName":"Changed"}`)
	past.LiveSince = nil

	recorded, err := recordSynced(t, env, past)
	require.NoError(t, err)

	assert.True(t, recorded)
	history := lo.Map(env.StoredEvents(t, leadAction), func(e *ent.Event, _ int) bool { return events.WasHistory(e) })
	assert.Equal(t, []bool{true}, history)
	live := queuedCollected(t, env)
	assert.Empty(t, live)
	after, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, []*string{alice.FirstName, alice.LastName}, []*string{after.FirstName, after.LastName})
}

// A request that creates the same person while a page is applied does not cost the page the Event.
func TestASyncedEventOfAPersonCreatedMeanwhileIsTheirs(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	acme := env.DB.Scoped(fixtures.AcmeID)
	var winner int64
	release := env.HoldOpen(t, acme, func(ts *ent.Scoped) error {
		// test writes: the other request's Contact in flight is the hold the Event meets
		c, err := ts.Contact().Create().SetSubjectID("new-1").SetCreatedVia(createdvia.DataSource).Save(t.Context())
		if err == nil {
			winner = c.ID
		}
		return err
	})
	item := lead("", "", testNow.Add(-time.Hour))
	item.Track.UserId = "new-1"

	outcomes := env.QueueBehind(t, release, testhelper.Writer{Name: "page", Run: func() error {
		_, err := recordSynced(t, env, item)
		return err
	}})

	require.NoError(t, outcomes["page"])
	stored := lo.Map(env.StoredEvents(t, leadAction), func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
	assert.Equal(t, []int64{winner}, stored)
}

// The domains of a page are read together before its transaction, and none is for history.
func TestThePeopleOfAPageHaveTheirDomainsReadOnce(t *testing.T) {
	resolver := &countingResolver{Resolver: dnstest.Resolver(t, map[string]mockdns.Zone{"mx.test.": {MX: []net.MX{{Host: "mail.mx.test.", Pref: 10}}}})}
	env := testhelper.Setup(t, testhelper.WithMailResolver(resolver))
	recent := testNow.Add(-time.Hour)

	newModule(env).PrepareSyncedEvents(t.Context(), []eventrecording.SyncedEvent{
		lead("ann@mx.test", "", recent), lead("Bob@mx.test", "", recent), lead("old@past.test", "", connectedAt.Add(-time.Hour)),
	})

	assert.Equal(t, []string{"mx.test"}, resolver.asked)
}

// An order whose report creates its buyer names what the Contact was written without (ADR 0072).
func TestAnOrderNamesThePhoneItsBuyerWasCreatedWithout(t *testing.T) {
	env := testhelper.Setup(t)
	at := testNow.Add(-time.Hour).Format(time.RFC3339)
	order := &v1.Order{ExternalId: "order-1", OccurredAt: at, UpdatedAt: at, Currency: "USD", Total: "9.00", Email: "buyer@example.com"}
	var record eventrecording.BusinessRecord

	err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) (err error) {
		record, err = newModule(env).RecordProviderOrderIn(t.Context(), ts, eventrecording.ProviderOrder{
			Origin: orderorigin.Origin{System: "shop", Store: "store-1"}, Order: order,
			Delivery: eventrecording.BusinessEvent{ReceivedAt: testNow, Operation: &v1.EventSourceResult{
				Phone: "555", Operation: &v1.EventSourceResult_Order{Order: order},
			}},
		})
		return err
	})
	require.NoError(t, err)

	assert.Equal(t, eventrecording.BusinessRecord{Taken: true, LeftOut: []businesseventprocessing.LeftOut{businesseventprocessing.LeftOutPhone}}, record)
}

// An order that names its buyer by a phone alone follows the rule of an Event (ADR 0399).
func TestAnOrderNamesItsBuyerByAPhone(t *testing.T) {
	buyer := []person{{Phone: "+14155550199", CreatedVia: createdvia.DataSource}}
	for name, tc := range map[string]struct {
		phone      string
		historical bool
		created    []person
		taken      bool
	}{
		"a live order":                          {"+1 415 555 0199", false, buyer, true},
		"a past order of someone unknown":       {"+1 415 555 0199", true, []person{}, false},
		"an order with a phone nobody can read": {"555", false, []person{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := newestContact(t, env)
			at := testNow.Add(-time.Hour).Format(time.RFC3339)
			order := &v1.Order{ExternalId: "order-1", OccurredAt: at, UpdatedAt: at, Currency: "USD", Total: "9.00"}
			var taken bool

			err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) (err error) {
				record, err := newModule(env).RecordProviderOrderIn(t.Context(), ts, eventrecording.ProviderOrder{
					Origin: orderorigin.Origin{System: "shop", Store: "store-1"}, Order: order, Historical: tc.historical,
					Delivery: eventrecording.BusinessEvent{ReceivedAt: testNow, Operation: &v1.EventSourceResult{
						Phone: tc.phone, Operation: &v1.EventSourceResult_Order{Order: order},
					}},
				})
				taken = record.Taken
				return err
			})
			require.NoError(t, err)

			assert.Equal(t, tc.taken, taken)
			created := createdSince(t, env, before)
			assert.Equal(t, tc.created, created)
		})
	}
}
