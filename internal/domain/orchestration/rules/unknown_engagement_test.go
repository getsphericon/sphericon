package rules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A Rule whose Condition counts opens does not fire for a Contact whose engagement is unknown
// (ADR 0123): RuleMassiveUnengaged fires for Ann, who opened nothing, until her address refuses
// tracking.
func TestARuleWithAnEngagementCountDoesNotFireForAnUntrackedContact(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.MassiveID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	checkIn := func(sourceID string) []int64 {
		t.Helper()
		fired, err := m.Evaluate(t.Context(), s, rules.Event{
			ContactID: fixtures.MassiveAnnID, Action: "unengaged_check", SourceID: sourceID, RecordedAt: time.Now(),
		})
		require.NoError(t, err)
		return ruleIDsOf(t, env, fired)
	}
	tracked := checkIn("evt-tracked")

	// test writes: recording the refusal is the step under test: the rule must then fire for the Contact it makes untracked
	_, err := testhelper.Module[*engagementtracking.Module](env).Record(t.Context(), s, engagementtracking.RecordInput{
		Channel: channels.Email, Destination: fixtures.MassiveAnnEmail, State: engagementtracking.Denied, Provenance: engagementtracking.Manual,
	})
	require.NoError(t, err)
	untracked := checkIn("evt-untracked")

	assert.Equal(t, []int64{fixtures.RuleMassiveUnengagedID}, tracked)
	assert.Empty(t, untracked)
}
