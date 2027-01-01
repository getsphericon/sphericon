package collect_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestCollectRefusesAMissingOrAWrongKey(t *testing.T) {
	for name, key := range map[string]string{"no key": "", "a wrong key": "wrong-key"} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeCollectEventsForm(fakeCollectEvent(gofakeit.New(1)))

			// test writes: collecting with this key is the operation under test: its refusal is asserted
			_, err := env.CollectWithKey(t, key).CollectEventsCreate(t.Context(), form)

			testhelper.CollectRefusal(t, err, http.StatusUnauthorized)
			published := env.QueuedEnvelopes(t)
			assert.Empty(t, published)
		})
	}
}

func TestCollectKeyOfADeletedWorkspaceIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	doomed := env.CollectWithKey(t, fixtures.DoomedCollectKey)
	form := fakeCollectEventsForm(fakeCollectEvent(gofakeit.New(1)))

	// test writes: collecting with a deleted Workspace's key is the operation under test: its refusal is asserted
	_, err := doomed.CollectEventsCreate(t.Context(), form)

	testhelper.CollectRefusal(t, err, http.StatusUnauthorized)
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published)
}

// Identify upserts a Contact (not a separate tracking profile) in the key's Workspace and merges the
// traits of the defined Custom fields as their values. A trait no Custom field is defined for is
// dropped: the public collect key defines none (ADR 0171).
func TestCollectIdentifyWritesTheTypedTraitsOfTheDefinedCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.NewOptNilEmailAddress("trav@example.com")
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{
		"plan": jx.Raw(`"pro"`), "courses_completed": jx.Raw(`3`), "visits": jx.Raw(`3`),
	})

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Query().Where(contact.Email("trav@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), created.WorkspaceID)
	assert.Equal(t, "pro", created.CustomFields["plan"])
	assert.Equal(t, json.Number("3"), created.CustomFields["courses_completed"])
	assert.NotContains(t, created.CustomFields, "visits")
	visitsDefined, err := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key("visits")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, visitsDefined)
}

// The Event of a device that is a Contact's resolves to it, and is published as a CollectedEvent
// that carries the customer's event as it is. The fixture device is Liam's.
func TestCollectEventOfABoundVisitorIsPublishedAsItsContacts(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.VisitorID = fixtures.VisitorLiamVisitorID
	tracked.Properties = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"url": jx.Raw(`"/pricing"`), "n": jx.Raw(`5`)})
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting the Event is the operation under test: what it records is asserted
	_, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(published, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"page_view"}, actions)
	got := published[0]
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)
	assert.Equal(t, fixtures.ContactLiamEmail, got.Email)
	assert.Equal(t, int64(fixtures.ContactLiamID), got.ContactID)
	assert.Equal(t, map[string]any{"url": "/pricing", "n": float64(5)}, got.Properties)
}

// The headline ADR 0002 behavior: an event recorded BEFORE Identify (anonymous,
// contact_id null) is stitched onto the resolved Contact at Identify, which makes it
// visible to an event-based segment condition that keys on the stable contact_id.
func TestCollectIdentifyStitchesAnonymousEvents(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.VisitorID = fixtures.EventAnonymousFirstVisitorID
	form.Email = collectapi.NewOptNilEmailAddress("stitch@example.com")

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Query().Where(contact.Email("stitch@example.com")).Only(t.Context())
	require.NoError(t, err)
	stitched, err := env.Unscoped.Event.Query().Where(event.VisitorID(fixtures.EventAnonymousFirstVisitorID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(created.ID), stitched.ContactID)

	// The stitched event makes the Contact match an event-condition segment (which joins Contact↔Event
	// on contact_id, per ADR 0002).
	definition := testhelper.SegmentCondition(t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"page_view"},"operator":"atLeast","times":1}]}`)
	pred, err := condition.New(time.Now).Compile(t.Context(), scoped.New(env.DB, fixtures.AcmeID), definition)
	require.NoError(t, err)
	matched, err := env.Unscoped.Contact.Query().Where(contact.IDEQ(created.ID), pred).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{created.ID}, matched)
}

// /collect stays tolerant (ADR 0148): the tracker's code lives on a site longer than a release, so
// an event with a field this release does not know is recorded, the field skipped.
func TestCollectSkipsAFieldItDoesNotKnow(t *testing.T) {
	env := testhelper.Setup(t)
	newer := env.CollectVia(t, collectapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["sentBy"] = "tracker-next"
		body["events"].([]any)[0].(map[string]any)["futureField"] = true
	})))
	form := fakeCollectEventsForm(fakeCollectEvent(gofakeit.New(1)))

	// test writes: collecting the Event is the operation under test: it is asserted to be recorded without the unknown field
	_, err := newer.CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(published, func(e *events.CollectedEvent, _ int) string { return e.Action })
	assert.Equal(t, []string{"page_view"}, actions)
}
