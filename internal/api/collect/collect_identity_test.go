package collect_test

import (
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/collect"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A property keeps its JSON value: a string, a number, a boolean, an object, a list and null
// arrive in the collected Event as the values they were sent as.
func TestCollectedEventPropertiesKeepTheirJSONValues(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: collecting the Event is the operation under test: its properties' values are asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{
			VisitorID: "dev-props",
			Action:    "viewed",
			Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
				"s": jx.Raw(`"x"`), "n": jx.Raw(`2`), "b": jx.Raw(`true`), "o": jx.Raw(`{"k":"v"}`), "l": jx.Raw(`[1]`), "z": jx.Raw(`null`),
			}),
		}},
	})
	require.NoError(t, err)

	collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(collected, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"viewed"}, actions)
	got := collected[0]
	assert.Equal(t, map[string]any{
		"s": "x", "n": float64(2), "b": true, "o": map[string]any{"k": "v"}, "l": []any{float64(1)}, "z": nil,
	}, got.Properties)
}

func TestCollectIdentifyAssertsPhoneAndSubjectID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()

	err := c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "dev-phone",
		Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("+14155550117")),
		SubjectID: collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID("crm-77")),
	})
	require.NoError(t, err)

	ct, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.SubjectID("crm-77")).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, ct.Phone)
	assert.Equal(t, "+14155550117", *ct.Phone)

	v, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-phone")).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, v.ContactID)
	assert.Equal(t, ct.ID, *v.ContactID)
}

// The write key decides the tenant: the same device id under another workspace's key
// identifies that workspace's contact only.
func TestCollectIdentifyIsScopedToTheKeysWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := env.CollectWithKey(t, fixtures.GlobexCollectKey).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "shared-device",
		Email:     collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
	})
	require.NoError(t, err)

	globexAlice, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.GlobexID), contact.Email(fixtures.ContactAliceEmail)).Only(ctx)
	require.NoError(t, err)
	assert.NotEqual(t, int64(fixtures.ContactAliceID), globexAlice.ID, "Acme's Alice is untouched")
	acmeDevices, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("shared-device")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, acmeDevices)
}

func TestCollectIdentifyWithoutAnAliasKeyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := env.CollectAcme(t).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{VisitorID: "dev-anon-only"})
	require.ErrorContains(t, err, "subject_id, email or phone is required", "nothing to identify the visitor by")

	devices, err := env.Unscoped.Visitor.Query().Where(visitor.VisitorID("dev-anon-only")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, devices, "a refused identify leaves no device behind")

	err = env.CollectAcme(t).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "   ", Email: collectapi.NewOptNilEmailAddress("blank@example.com"),
	})
	require.ErrorContains(t, err, "visitorId is required", "a blank visitor id")
	exists, err := env.Unscoped.Contact.Query().Where(contact.Email("blank@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestCollectEventsCarryOccurredAtPropertiesAndTheKeysWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	at := time.Date(2026, 4, 2, 10, 30, 0, 0, time.UTC)

	// test writes: collecting the Event is the operation under test: its time, properties and Workspace are asserted
	err := testhelper.CollectEvents(ctx, env.CollectWithKey(t, fixtures.GlobexCollectKey), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{
			VisitorID:  "dev-ev",
			Action:     "checkout",
			OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(at)),
			Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{"total": jx.Raw(`12.5`)}),
		}},
	})
	require.NoError(t, err)

	collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(collected, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"checkout"}, actions, "exactly one event")
	got := collected[0]

	assert.EqualValues(t, fixtures.GlobexID, got.WorkspaceID)
	assert.Equal(t, "checkout", got.Action)
	assert.WithinDuration(t, at, got.OccurredAt, time.Minute, "its age by a clock that is right")
	assert.InDelta(t, 12.5, got.Properties["total"], 0.001)
	assert.Zero(t, got.ContactID, "an unidentified device is anonymous")
}

// A storage outage is an error to the caller (so the tracker retries), never an
// acknowledged ingest.
func TestCollectEventsStorageFailureIsNotAcknowledged(t *testing.T) {
	sqlDB := testhelper.ClosedDB(t)
	bus := events.New(entclient.Core.New(sqlDB), time.Now, app.EventRegistry())
	h := collect.NewHandlers(visitors.New(bus, orders.New(nil, bus, time.Now), contactsources.New(bus, contactlock.New(), time.Now), time.Now), nil, nil, nil, nil, 32<<10)

	_, err := h.CollectEventsCreate(
		auth.WithCollectAuth(t.Context(), &auth.CollectAuth{WorkspaceID: fixtures.AcmeID, Scoped: entclient.Core.New(sqlDB).Scoped(fixtures.AcmeID)}),
		&collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorID: "dev", ClientEventID: "evt-1", Action: "x"}}},
	)
	require.ErrorContains(t, err, "database is closed")
}
