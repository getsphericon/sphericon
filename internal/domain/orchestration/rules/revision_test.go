package rules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Two Saves of a Rule made on one revision: the second is refused with ErrRevisionChanged, and the
// draft's Condition is the first's (ADR 0119).
func TestASaveOfARuleOnARevisionAlreadyMovedPastIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	ctx := t.Context()
	read := env.RuleRevision(ctx, t, fixtures.RuleVipOnlyID)
	first, second := conditionOf(t, 2), conditionOf(t, 3)

	saved, err := m.Update(ctx, acme(env), fixtures.RuleVipOnlyID, rules.UpdateInput{Revision: new(read), Condition: new(testhelper.RuleCondition(t, first))})
	require.NoError(t, err)
	_, err = m.Update(ctx, acme(env), fixtures.RuleVipOnlyID, rules.UpdateInput{Revision: new(read), Condition: new(testhelper.RuleCondition(t, second))})

	require.ErrorIs(t, err, rules.ErrRevisionChanged)
	stored, err := m.Get(ctx, acme(env), fixtures.RuleVipOnlyID)
	require.NoError(t, err)
	condition := testhelper.Document(t, draftOf(t, stored).Condition)
	assert.JSONEq(t, first, condition)
	assert.Equal(t, saved.Revision, stored.Revision)
}
