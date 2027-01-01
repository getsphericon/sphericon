package webhookendpoints_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An edit of the endpoint and of the API tokens it leaves out is one change: one Audit entry holds both,
// and an edit of the list alone has its own. A list sent as it stands records nothing.
func TestTheTokensLeftOutJoinTheEndpointsAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	m := module(env, nil)
	ctx := t.Context()
	acting := env.Bus.Act(scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorUser, ID: "7", Name: "John"})
	edit := func(in webhookendpoints.UpdateInput) {
		in.Guard = noGuard
		_, err := m.Update(ctx, acting, fixtures.WebhookCodebasicsID, in)
		require.NoError(t, err)
	}

	edit(webhookendpoints.UpdateInput{URL: patch.Set("https://example.com/both"), ExcludedAPITokenIDs: patch.Set([]int64{fixtures.ProductionTokenID})})
	edit(webhookendpoints.UpdateInput{ExcludedAPITokenIDs: patch.Set([]int64{fixtures.AnchorTokenID, fixtures.ProductionTokenID})})
	edit(webhookendpoints.UpdateInput{ExcludedAPITokenIDs: patch.Set([]int64{fixtures.ProductionTokenID, fixtures.AnchorTokenID})})

	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.WebhookEndpointUpdate)
	fields := lo.Map(entries, func(e *events.AuditEntry, _ int) []string {
		names := lo.Keys(e.Diff)
		slices.Sort(names)
		return names
	})
	require.Equal(t, [][]string{{"excluded_api_token_ids", "url"}, {"excluded_api_token_ids"}}, fields)
	got, err := json.Marshal(entries[1].Diff["excluded_api_token_ids"])
	require.NoError(t, err)
	want, err := json.Marshal(map[string][]int64{"from": {fixtures.ProductionTokenID}, "to": {fixtures.AnchorTokenID, fixtures.ProductionTokenID}})
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}

// A new endpoint's one Audit entry holds the API tokens it leaves out.
func TestANewEndpointsAuditEntryHoldsTheTokensItLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	acting := env.Bus.Act(scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorUser, ID: "7", Name: "John"})

	// test writes: the Create under test
	made, err := module(env, nil).Create(t.Context(), acting, webhookendpoints.CreateInput{
		URL: "https://example.com/hook", ExcludedAPITokenIDs: []int64{fixtures.ProductionTokenID}, Guard: noGuard,
	})

	require.NoError(t, err)
	entries := lo.Filter(env.AuditEntries(t, fixtures.AcmeID), func(e *events.AuditEntry, _ int) bool {
		return e.TargetID == testhelper.ID(made.WebhookEndpoint.ID)
	})
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WebhookEndpointCreate}, actions)
	assert.Contains(t, entries[0].Diff, "excluded_api_token_ids")
	assert.Contains(t, entries[0].Diff, "url")
}

// keptOf keeps in the Workspace the delivery of an event of a change the API token made (0 for none), and
// returns the ids of the endpoints it is kept for, ascending.
func keptOf(t *testing.T, s *scoped.Scoped, bus *events.Bus, delivery events.WebhookDelivery, tokenID int64) []int64 {
	t.Helper()
	delivery.ID = "evt-of-" + testhelper.ID(tokenID)
	delivery.ChangeSource = events.ChangeSource{APITokenID: tokenID}
	delivery.Body = func(context.Context) ([]byte, error) { return []byte("{}"), nil }
	// test writes: the keeping of a delivery is the operation under test
	err := webhookendpoints.NewSubscriptions(bus, time.Now).Keep(t.Context(), s, delivery)
	require.NoError(t, err)
	kept, err := s.WebhookDelivery().Query().Where(webhookdelivery.DeliveryID(delivery.ID)).
		Order(ent.Asc(webhookdelivery.FieldWebhookEndpointID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(kept, func(d *ent.WebhookDelivery, _ int) int64 { return d.WebhookEndpointID })
}

// The changes of a named token are left out for the endpoint that names it alone. Fixtures:
// SxCursorWebhookA names SxCursorTokenContacts, SxCursorWebhookB nothing.
func TestOnlyTheEndpointThatNamesTheTokenLeavesOutItsChanges(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.SxCursorID)
	created := events.WebhookDelivery{Name: systemevent.ContactCreated}
	both := []int64{fixtures.SxCursorWebhookAID, fixtures.SxCursorWebhookBID}

	byNamed := keptOf(t, s, env.Bus, created, fixtures.SxCursorTokenContactsID)
	byOther := keptOf(t, s, env.Bus, created, fixtures.SxCursorTokenIntegrationsID)
	byNoToken := keptOf(t, s, env.Bus, created, 0)

	assert.Equal(t, []int64{fixtures.SxCursorWebhookBID}, byNamed)
	assert.Equal(t, both, byOther)
	assert.Equal(t, both, byNoToken)
}

// An event that needs an explicit subscription is left out as any other. Fixture: WebhookInitechAudit
// selects Audit entries and names InitechTemplatesToken.
func TestAnExplicitlySelectedEventOfTheNamedTokenIsLeftOut(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.InitechID)
	entry := events.WebhookDelivery{Name: events.NameAuditEntry, Explicit: true}

	byNamed := keptOf(t, s, env.Bus, entry, fixtures.InitechTemplatesTokenID)
	byNoToken := keptOf(t, s, env.Bus, entry, 0)

	assert.Empty(t, byNamed)
	assert.Equal(t, []int64{fixtures.WebhookInitechAuditID}, byNoToken)
}
