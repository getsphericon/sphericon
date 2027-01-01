package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// RuleTagClicked applies rule-clicked live and rule-clicked-v2 in its draft. Until the draft is
// published, a Firing applies the live Tag (ADR 0065).
func TestAFiringRunsTheLiveVersionNotTheDraft(t *testing.T) {
	env := testhelper.Setup(t)

	fireAndRun(t, env, fixtures.ContactBobID, "rule_click", "evt-live")

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-clicked"}, tags)
}

func TestAfterPublishTheNextFiringRunsTheNewVersion(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: publishing the Rule's new version is the operation under test: the next Firing must run it
	_, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now).Publish(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.RuleTagClickedID, env.RuleRevision(t.Context(), t, fixtures.RuleTagClickedID))
	require.NoError(t, err)

	f := fireAndRun(t, env, fixtures.ContactBobID, "rule_click", "evt-published")

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-clicked-v2"}, tags)
	assert.EqualValues(t, fixtures.RuleTagClickedDraftVersionID, f.VersionID)
}

// RuleFiringPending fired on the version that was live then: publishing the draft while its Actions
// wait does not change what it runs.
func TestAFiringInProgressKeepsTheVersionItBeganWith(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	// test writes: publishing the draft while a Firing is pending is the operation under test: the Firing must keep the version it began with
	_, err := m.Publish(ctx, s, fixtures.RuleTagClickedID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.RuleTagClickedID))
	require.NoError(t, err)

	// test writes: running the pending Firing after the publish is the check: it must run the version it fired on
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, s, fixtures.RuleFiringPendingID))

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-clicked"}, tags)
}
