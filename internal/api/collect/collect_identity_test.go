package collect_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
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
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.Properties = collectapi.NewOptNilJSONObject(collectapi.JSONObject{
		"s": jx.Raw(`"x"`), "n": jx.Raw(`2`), "b": jx.Raw(`true`), "o": jx.Raw(`{"k":"v"}`), "l": jx.Raw(`[1]`), "z": jx.Raw(`null`),
	})
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting the Event is the operation under test: its properties' values are asserted
	_, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(collected, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"page_view"}, actions)
	assert.Equal(t, map[string]any{
		"s": "x", "n": float64(2), "b": true, "o": map[string]any{"k": "v"}, "l": []any{float64(1)}, "z": nil,
	}, collected[0].Properties)
}

func TestCollectIdentifyAssertsPhoneAndSubjectID(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.OptNilEmailAddress{}
	form.Phone = collectapi.NewOptNilIdentifyPhone("+14155550117")
	form.SubjectID = collectapi.NewOptNilIdentifySubjectID("crm-77")

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.SubjectID("crm-77")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new("+14155550117"), created.Phone)
	device, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(form.VisitorID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(created.ID), device.ContactID)
}

// The write key decides the tenant: the address of Acme's Contact under another Workspace's key
// identifies that Workspace's Contact only.
func TestCollectIdentifyIsScopedToTheKeysWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)

	err := env.CollectWithKey(t, fixtures.GlobexCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	globexAlice, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.GlobexID), contact.Email(fixtures.ContactAliceEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.NotEqual(t, int64(fixtures.ContactAliceID), globexAlice.ID)
	acmeDevices, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(form.VisitorID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, acmeDevices)
}

func TestCollectIdentifyWithoutAnAliasKeyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.OptNilEmailAddress{}

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.ErrorContains(t, err, "subject_id, email or phone is required")
	devices, err := env.Unscoped.Visitor.Query().Where(visitor.VisitorID(form.VisitorID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, devices, "a refused identify leaves no device behind")
}

func TestCollectIdentifyOfABlankVisitorIDIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.VisitorID = "   "
	form.Email = collectapi.NewOptNilEmailAddress("blank@example.com")

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.ErrorContains(t, err, "visitorId is required")
	exists, err := env.Unscoped.Contact.Query().Where(contact.Email("blank@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestCollectEventsCarryOccurredAtPropertiesAndTheKeysWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	at := time.Date(2026, 4, 2, 10, 30, 0, 0, time.UTC)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.Action = "checkout"
	tracked.OccurredAt = collectapi.NewOptNilTimestamp(collectapi.Timestamp(at))
	tracked.Properties = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"total": jx.Raw(`12.5`)})
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting the Event is the operation under test: its time, properties and Workspace are asserted
	_, err := env.CollectWithKey(t, fixtures.GlobexCollectKey).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(collected, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"checkout"}, actions)
	got := collected[0]
	assert.Equal(t, int64(fixtures.GlobexID), got.WorkspaceID)
	assert.WithinDuration(t, at, got.OccurredAt, time.Minute, "its age by a clock that is right")
	assert.Equal(t, map[string]any{"total": 12.5}, got.Properties)
	assert.Zero(t, got.ContactID, "an unidentified device is anonymous")
}

// A storage outage is an error to the caller (so the tracker retries), never an
// acknowledged ingest.
func TestCollectEventsStorageFailureIsNotAcknowledged(t *testing.T) {
	sqlDB := testhelper.ClosedDB(t)
	bus := events.New(entclient.Core.New(sqlDB), time.Now, app.EventRegistry())
	h := collect.NewHandlers(visitors.New(bus, orders.New(nil, bus, time.Now), contactsources.New(bus, contactlock.New(), time.Now), time.Now), nil, nil, nil, nil, 32<<10)

	_, err := h.CollectEventsCreate(
		auth.WithCollectAuth(t.Context(), &auth.CollectAuth{WorkspaceID: fixtures.AcmeID, Scoped: scoped.New(entclient.Core.New(sqlDB), fixtures.AcmeID)}),
		&collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorID: "dev", ClientEventID: "evt-1", Action: "x"}}},
	)
	require.ErrorContains(t, err, "database is closed")
}
