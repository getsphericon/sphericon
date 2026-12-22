package analyticsstore_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// followed is a store that follows a committed env's Postgres, a sweep every 100 ms, and the port's
// client over it.
type followed struct {
	env    *testhelper.TestEnv
	client condition.EventSets
	// ws is the Workspace the tests follow.
	ws int64
}

const followedAction = "page.viewed"

func follow(t *testing.T) followed { return followIn(t, fixtures.DunderID) }

// followIn is follow over the Workspace ws.
func followIn(t *testing.T, ws int64) followed {
	t.Helper()
	url := testhelper.RealDBURL(t)
	env := testhelper.Setup(t, testhelper.CommittedOn(url))
	cfg := configOn(url, t.TempDir(), licenseKey(t, licensekey.FeatureAnalyticsStore))
	cfg.Sweep = 100 * time.Millisecond
	srv, _ := launch(t, cfg)
	awaitLoaded(t, srv, ws)
	return followed{env: env, client: clientOf(srv, time.Hour), ws: ws}
}

// at is the tests' ask: the Contacts with at least times Events of the action.
func at(times int) []condition.SetTest {
	return []condition.SetTest{{Event: &condition.EventSetTest{Action: followedAction, Operator: conditiontree.AtLeast, Times: times}}}
}

// answeredAfter asks the port until it answers as of a pass that started after moment, and returns
// the Contacts of the first test.
func (f followed) answeredAfter(t *testing.T, moment time.Time, tests []condition.SetTest) []int64 {
	t.Helper()
	var got []int64
	require.Eventually(t, func() bool {
		a, err := f.client.Sets(t.Context(), f.ws, tests)
		if err != nil || a.Sets == nil || !a.Watermark.After(moment) {
			return false
		}
		got = a.Sets[0]
		return true
	}, time.Minute, 50*time.Millisecond, "the store answers as of a pass after the write")
	return got
}

func (f followed) newContact(t *testing.T, email string) int64 {
	t.Helper()
	var id int64
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(f.ws), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Contact whose Events the store follows
		c, err := ts.Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(email)).Save(t.Context())
		id = c.ID
		return err
	}))
	return id
}

// record writes an Event of the action for the Contact (none for an anonymous one) and returns its id.
func (f followed) record(t *testing.T, contactID *int64) int64 {
	t.Helper()
	var id int64
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(f.ws), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Event the store follows
		create := ts.Event().Create().SetAction(followedAction).SetNillableContactID(contactID)
		e, err := create.Save(t.Context())
		id = e.ID
		return err
	}))
	return id
}

// An Event recorded after the initial load is answered once the watermark passes it.
func TestAnEventRecordedAfterTheLoadIsAnsweredOnceTheWatermarkPassesIt(t *testing.T) {
	f := follow(t)
	contact := f.newContact(t, "after-load@example.com")
	before := f.answeredAfter(t, time.Time{}, at(1))
	require.NotContains(t, before, contact)

	recorded := time.Now()
	f.record(t, &contact)

	after := f.answeredAfter(t, recorded, at(1))
	assert.Contains(t, after, contact)
}

// An Event updated in Postgres, an identified Visitor's gaining its Contact, is answered with its new
// Contact and counted once.
func TestAnUpdatedEventIsAnsweredWithItsNewContactAndCountedOnce(t *testing.T) {
	f := follow(t)
	contact := f.newContact(t, "identified@example.com")
	anonymous := f.record(t, nil)
	f.answeredAfter(t, time.Now(), at(1))

	updated := time.Now()
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(f.ws), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the identified Visitor's Event gains its Contact
		return ts.Event().UpdateOneID(anonymous).SetContactID(contact).Exec(t.Context())
	}))

	once := f.answeredAfter(t, updated, at(1))
	twice := f.answeredAfter(t, updated, at(2))
	assert.Contains(t, once, contact, "the Event is the Contact's")
	assert.NotContains(t, twice, contact, "the Event is in the file once")
}

// A row committed late, by a transaction that began before rows already written, is not missed.
func TestARowCommittedLateIsNotMissed(t *testing.T) {
	f := follow(t)
	late, early := f.newContact(t, "late@example.com"), f.newContact(t, "early@example.com")

	release := f.env.HoldOpen(t, f.env.DB.Scoped(f.ws), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: an Event whose transaction commits after a later one's
		return ts.Event().Create().SetAction(followedAction).SetContactID(late).Exec(context.WithoutCancel(t.Context()))
	})
	f.record(t, &early)
	held := f.answeredAfter(t, time.Now(), at(1))
	assert.NotContains(t, held, early, "a row above the oldest open transaction waits for it")
	assert.NotContains(t, held, late)

	committed := time.Now()
	release()

	settled := f.answeredAfter(t, committed, at(1))
	assert.Contains(t, settled, late)
	assert.Contains(t, settled, early)
}

// A watermark older than the lag falls back to Postgres: a store that stopped following is behind.
func TestAStalledStoreFallsBackOnceItsWatermarkIsOlderThanTheLag(t *testing.T) {
	url := testhelper.RealDBURL(t)
	cfg := configOn(url, t.TempDir(), licenseKey(t, licensekey.FeatureAnalyticsStore))
	cfg.Sweep = time.Hour
	srv, _ := launch(t, cfg)
	awaitLoaded(t, srv, fixtures.DunderID)
	lag := 15 * time.Minute
	onTime := analyticsclientAt(srv, lag, time.Now)
	later := analyticsclientAt(srv, lag, func() time.Time { return time.Now().Add(lag + time.Minute) })

	fresh, err := onTime.Sets(t.Context(), fixtures.DunderID, at(1))
	require.NoError(t, err)
	stale, err := later.Sets(t.Context(), fixtures.DunderID, at(1))
	require.NoError(t, err)

	assert.NotNil(t, fresh.Sets)
	assert.Nil(t, stale.Sets)
}

// analyticsclientAt is a client whose lag is judged by the clock now.
func analyticsclientAt(srv *httptest.Server, lag time.Duration, now func() time.Time) *analyticsclient.Client {
	return analyticsclient.New(analyticsclient.Config{URL: srv.URL, Token: token, Lag: lag, Timeout: 10 * time.Second}, now, srv.Client())
}
