package visitors_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

// queuedCollected decodes every CollectedEvent the test published.
func queuedCollected(t *testing.T, env *testhelper.TestEnv) []*events.CollectedEvent {
	t.Helper()
	return testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
}

func TestCollectCarriesTheIdentityTheDeviceResolvesTo(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	at := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	// A claim gives a Contact that exists no alias key (ADR 0171): the export subject holds its own already.
	// test writes: the identify claim is the step that gives the device the identity the collect under test resolves
	require.NoError(t, testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.AcmeID), visitoridentification.Input{
		VisitorID: "dev-id", Email: new(fixtures.ContactExportSubjectEmail), SubjectID: new("user:export-subject"),
	}))

	require.NoError(t, testhelper.Module[*visitors.Module](env).Collect(ctx, env.DB.Scoped(fixtures.AcmeID), []visitors.CollectEventInput{
		{VisitorID: " dev-id ", Action: "signup", Properties: map[string]any{"plan": "pro"}, OccurredAt: &at},
		{VisitorID: "dev-anon", Action: "page_view"},
	}))

	got := queuedCollected(t, env)
	visitorIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	require.Equal(t, []string{"dev-id", "dev-anon"}, visitorIDs)
	known, anon := got[0], got[1]
	assert.Equal(t, "signup", known.Action)
	assert.EqualValues(t, fixtures.ContactExportSubjectID, known.ContactID)
	assert.Equal(t, fixtures.ContactExportSubjectEmail, known.Email)
	assert.Equal(t, "user:export-subject", known.SubjectID)
	assert.Equal(t, "dev-id", known.VisitorID)
	assert.Equal(t, "pro", known.Properties["plan"])
	assert.True(t, known.OccurredAt.Equal(at))

	assert.Equal(t, "page_view", anon.Action)
	assert.Zero(t, anon.ContactID, "an unidentified device is anonymous")
	assert.Equal(t, "dev-anon", anon.VisitorID)
	assert.True(t, anon.OccurredAt.IsZero())

	unseen, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-anon")).Only(ctx)
	require.NoError(t, err, "an unseen device is recorded on first event")
	assert.Nil(t, unseen.ContactID, "an unidentified device is anonymous")
}

// Deleting a Contact clears its Visitors' contact_id (ON DELETE SET NULL), so the device of a
// deleted Contact is anonymous again.
func TestCollectTreatsTheDeviceOfADeletedContactAsAnonymous(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	require.NoError(t, testhelper.Module[*visitors.Module](env).Collect(ctx, env.DB.Scoped(fixtures.StarkID), []visitors.CollectEventInput{{VisitorID: fixtures.VisitorStarkVanishedVisitorID, Action: "login"}}))
	got := queuedCollected(t, env)
	visitorIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	require.Equal(t, []string{fixtures.VisitorStarkVanishedVisitorID}, visitorIDs)
	assert.Zero(t, got[0].ContactID)
}

// A collected event outside the contract's bounds (its visitor id, action or client event id)
// refuses the whole batch, whichever driver collects it: no event of it is accepted.
func TestCollectRefusesABatchWithAnEventOutsideTheContractsBounds(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	ok := visitors.CollectEventInput{VisitorID: "dev-bounded", Action: "login"}

	for name, bad := range map[string]visitors.CollectEventInput{
		"a blank visitor id":         {VisitorID: " ", Action: "login"},
		"a visitor id too long":      {VisitorID: strings.Repeat("v", 256), Action: "login"},
		"no action":                  {VisitorID: "dev-bounded"},
		"an action too long":         {VisitorID: "dev-bounded", Action: strings.Repeat("a", 256)},
		"a client event id too long": {VisitorID: "dev-bounded", Action: "login", ClientEventID: strings.Repeat("c", 256)},
	} {
		err := testhelper.Module[*visitors.Module](env).Collect(ctx, env.DB.Scoped(fixtures.AcmeID), []visitors.CollectEventInput{ok, bad})

		refusal, isRefusal := errors.AsType[*validation.RefusalError](err)
		require.True(t, isRefusal, "%s: %v", name, err)
		assert.Equal(t, validation.KindRefused, refusal.Kind(), name)
	}
	accepted := queuedCollected(t, env)
	assert.Empty(t, accepted, "no event of a refused batch is accepted")
}
