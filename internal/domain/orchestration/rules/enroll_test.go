package rules_test

import (
	"errors"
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
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

func TestAnEnrollActionNeedsAnAutomationOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	s := scoped.New(env.DB, fixtures.AcmeID)
	create := func(a ruleaction.Action) error {
		// test writes: the Create under test: an Enroll Action needs an Automation of the Workspace
		_, err := m.Create(t.Context(), s, rules.CreateInput{Name: "Enroller", TriggerEvents: testhelper.RuleMatchers("x"), Actions: []ruleaction.Action{a}})
		return err
	}

	require.NoError(t, create(ruleaction.Action{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationJobsGreetingID}))
	require.ErrorIs(t, create(ruleaction.Action{Type: ruleaction.Enroll}), rules.ErrActionAutomationRequired, "no automation")
	require.ErrorIs(t, create(ruleaction.Action{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationGlobexID}), rules.ErrInvalid, "another workspace's")
	assert.ErrorIs(t, create(ruleaction.Action{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationArchivedID}), rules.ErrInvalid, "an archived one")
}

func TestATagActionNeedsATag(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	// test writes: the Create under test: a tag Action with a blank tag is refused under its tag
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), rules.CreateInput{Name: "Tagger", TriggerEvents: testhelper.RuleMatchers("x"), Actions: []ruleaction.Action{
		{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationJobsGreetingID},
		{Type: ruleaction.ApplyTag, Tag: "  "},
	}})

	require.ErrorIs(t, err, rules.ErrActionTagRequired)
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	assert.Equal(t, "actions[1].tag", refusal.Field())
}
