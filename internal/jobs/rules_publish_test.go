package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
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
	// test writes: publishing the Automation or Rule is the operation under test: the test asserts which version the Enrollments and firings then run
	_, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), nil, time.Now).Publish(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.RuleTagClickedID, env.RuleRevision(t.Context(), t, fixtures.RuleTagClickedID))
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
	s := env.DB.Scoped(fixtures.AcmeID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), nil, time.Now)
	// test writes: publishing the Automation or Rule is the operation under test: the test asserts which version the Enrollments and firings then run
	_, err := m.Publish(ctx, s, fixtures.RuleTagClickedID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.RuleTagClickedID))
	require.NoError(t, err)

	// test writes: running the firing's actions is the operation under test: the test asserts what they apply
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env)).Run(ctx, s, fixtures.RuleFiringPendingID))

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-clicked"}, tags)
}
