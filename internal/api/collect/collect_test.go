package collect_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/event"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestCollectKeyAuth(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: collecting with no key is the operation under test: its refusal is asserted
	err := testhelper.CollectEvents(ctx, env.CollectAnonymous(t), &collectapi.CollectEventsInput{})
	testhelper.CollectRefusal(t, err, http.StatusUnauthorized)

	// test writes: collecting with a wrong key is the operation under test: its refusal is asserted
	err = testhelper.CollectEvents(ctx, env.CollectWithKey(t, "wrong-key"), &collectapi.CollectEventsInput{})
	testhelper.CollectRefusal(t, err, http.StatusUnauthorized)
}

func TestCollectKeyOfADeletedWorkspaceIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	doomed := env.CollectWithKey(t, fixtures.DoomedCollectKey)

	// test writes: collecting with a deleted Workspace's key is the operation under test: its refusal is asserted
	err := testhelper.CollectEvents(ctx, doomed, &collectapi.CollectEventsInput{})
	testhelper.CollectRefusal(t, err, http.StatusUnauthorized)

	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks
	err = testhelper.CollectEvents(ctx, doomed, &collectapi.CollectEventsInput{})
	require.NoError(t, err, "restored, the key works again")
}

func TestCollectIdentifyAndEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()

	// Identify with typed traits — exercises map[string]jx.Raw -> map[string]any.
	err := c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "v1",
		Email:     collectapi.NewOptNilEmailAddress("trav@example.com"),
		Traits: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
			"plan":              jx.Raw(`"pro"`),
			"courses_completed": jx.Raw(`3`),
			"visits":            jx.Raw(`3`),
		}),
	})
	require.NoError(t, err)

	// Identify upserts a Contact (not a separate tracking profile) and merges the traits of the
	// defined Custom fields as their values.
	ct, err := env.Unscoped.Contact.Query().
		Where(contact.Email("trav@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, "pro", ct.CustomFields["plan"])
	assert.Equal(t, json.Number("3"), ct.CustomFields["courses_completed"])
	assert.NotContains(t, ct.CustomFields, "visits")
	assert.Equal(t, int64(fixtures.AcmeID), ct.WorkspaceID) // scoped to the key's workspace

	// A trait no Custom field is defined for is dropped: the public collect key defines none (ADR 0171).
	visitsDefined, err := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key("visits")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, visitsDefined)

	// Events with properties — same conversion path.
	// test writes: collecting the Event is the operation under test: what it records is asserted
	err = testhelper.CollectEvents(ctx, c, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{
			VisitorID: "v1",
			Action:    "page_view",
			Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
				"url": jx.Raw(`"/pricing"`),
				"n":   jx.Raw(`5`),
			}),
		}},
	})
	require.NoError(t, err)

	// The event is published as a CollectedEvent. Decode the queued event and assert the
	// customer's event is carried as-is, with the resolved identity.
	queued := env.QueuedEnvelopes(t)
	require.NotEmpty(t, queued)
	envlp := queued[len(queued)-1]
	assert.Equal(t, events.NameCollected, envlp.Name)
	assert.EqualValues(t, fixtures.AcmeID, envlp.WorkspaceID) // scoped to the key's workspace

	decoded, err := env.Bus.Registry().Decode(envlp)
	require.NoError(t, err)
	ce, ok := decoded.(*events.CollectedEvent)
	require.Truef(t, ok, "got %T", decoded)
	assert.Equal(t, "page_view", ce.Action)
	assert.Equal(t, "trav@example.com", ce.Email)
	// Visitor v1 was bound to the Contact at Identify, so the event resolves to it.
	assert.Equal(t, ct.ID, ce.ContactID)
	assert.Equal(t, "/pricing", ce.Properties["url"])
	assert.InDelta(t, 5, ce.Properties["n"], 0)
}

// The headline ADR 0002 behavior: an event recorded BEFORE Identify (anonymous,
// contact_id null) is stitched onto the resolved Contact at Identify, which makes it
// visible to an event-based segment condition that keys on the stable contact_id.
func TestCollectIdentifyStitchesAnonymousEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()

	// A pre-identify anonymous event from a device (as its publish would have stored it:
	// visitor_id set, contact_id null) is in the fixtures.
	const device = fixtures.EventAnonymousFirstVisitorID

	// Identify the device → binds it to a Contact and backfills its anonymous events.
	err := c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: device,
		Email:     collectapi.NewOptNilEmailAddress("stitch@example.com"),
	})
	require.NoError(t, err)

	ct, err := env.Unscoped.Contact.Query().Where(contact.Email("stitch@example.com")).Only(ctx)
	require.NoError(t, err)

	// The previously anonymous event is now attached to the Contact (the stitch UPDATE
	// actually ran — not a no-op).
	ev, err := env.Unscoped.Event.Query().Where(event.VisitorID(device)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, ev.ContactID)
	assert.Equal(t, ct.ID, *ev.ContactID)

	// End-to-end: the stitched event makes the Contact match an event-condition
	// segment (which joins Contact↔Event on contact_id, per ADR 0002).
	pred, err := condition.New(time.Now).Compile(ctx, env.DB.Scoped(fixtures.AcmeID), testhelper.SegmentCondition(t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"page_view"},"operator":"atLeast","times":1}]}`))
	require.NoError(t, err)
	matched, err := env.Unscoped.Contact.Query().Where(contact.IDEQ(ct.ID), pred).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{ct.ID}, matched, "stitched anonymous event must make the contact match the segment")
}

// /collect stays tolerant (ADR 0148): the tracker's code lives on a site longer than a release, so
// an event with a field this release does not know is recorded, the field skipped.
func TestCollectSkipsAFieldItDoesNotKnow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectVia(t, collectapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["sentBy"] = "tracker-next"
		body["events"].([]any)[0].(map[string]any)["futureField"] = true
	})))

	// test writes: collecting the Event is the operation under test: it is asserted to be recorded without the unknown field
	err := testhelper.CollectEvents(t.Context(), c, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v1", Action: "page_view"}},
	})

	require.NoError(t, err)
	queued := env.QueuedEnvelopes(t)
	require.NotEmpty(t, queued)
	decoded, err := env.Bus.Registry().Decode(queued[len(queued)-1])
	require.NoError(t, err)
	ce, ok := decoded.(*events.CollectedEvent)
	require.Truef(t, ok, "got %T", decoded)
	assert.Equal(t, "page_view", ce.Action)
}
