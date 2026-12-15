package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// The Enroll Actions stored before the migration effect_steps read back under the union's name and
// the member's key, in their Rule versions and in the results of their Firings; the Action's own
// type is all that is rewritten, so a string of another Action's body that spells the old name stays.
func TestTheEffectStepsMigrationRenamesAStoredEnrollActionAndNothingElse(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "effect_steps", "testdata/effect_steps")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	holding, err := s.RuleVersion().Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Action{
		{Type: ruleaction.ApplyTag, Tag: "vip"},
		{Type: ruleaction.Enroll, AutomationID: 42},
		{Type: ruleaction.HTTP, ID: "a", Call: httpspec.Call{URL: "u", Body: `{"type":"enroll_automation"}`}},
	}, holding.Actions, "in order, the http body untouched")
	other, err := s.RuleVersion().Get(ctx, 2)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Action{{Type: ruleaction.ApplyTag, Tag: "vip"}}, other.Actions)
	firing, err := s.RuleFiring().Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.ApplyTag, Status: ruleaction.Succeeded},
		{Type: ruleaction.Enroll, Status: ruleaction.Skipped, Detail: "once"},
	}, firing.Results)
}
