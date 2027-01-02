package rules_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Publishing a Rule with a Notify on an Instance with no System sender is refused.
func TestPublishingANotifyWithNoSystemSenderIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: the Rule is saved as a draft; the Publish under test is the refusal
	r, err := m.Create(ctx, s, rules.CreateInput{Name: "No mail", TriggerEvents: testhelper.RuleMatchers("x"),
		Actions: []ruleaction.Action{{Type: ruleaction.Notify, MembershipIDs: []int64{fixtures.AcmeOwnerMembershipID}, Text: "hi"}}})
	require.NoError(t, err)

	// test writes: the Publish under test of a Rule with a Notify and no System sender
	_, err = m.Publish(ctx, s, r.ID, env.RuleRevision(ctx, t, r.ID))

	require.ErrorIs(t, err, rules.ErrInvalid)
}

// A Notify is saved only for one to ten Members of the Workspace, with a text that parses and is not too long.
func TestANotifyIsRefusedAtSaveForItsMembersAndText(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	members := []int64{fixtures.AcmeOwnerMembershipID, fixtures.AcmeAdminMembershipID}
	save := func(a ruleaction.Action) error {
		// test writes: the Create under test
		_, err := m.Create(t.Context(), s, rules.CreateInput{Name: "N", TriggerEvents: testhelper.RuleMatchers("x"), Actions: []ruleaction.Action{a}})
		return err
	}
	notifyOf := func(ids []int64, text string) ruleaction.Action {
		return ruleaction.Action{Type: ruleaction.Notify, MembershipIDs: ids, Text: text}
	}
	eleven := lo.Times(11, func(i int) int64 { return int64(i + 1) })

	require.NoError(t, save(notifyOf(members, "ok")))
	require.ErrorIs(t, save(notifyOf(nil, "ok")), rules.ErrInvalid, "no Member")
	require.ErrorIs(t, save(notifyOf(eleven, "ok")), rules.ErrInvalid, "eleven Members")
	require.ErrorIs(t, save(notifyOf([]int64{fixtures.GlobexOwnerMembershipID}, "ok")), rules.ErrInvalid, "a Membership of another Workspace")
	require.ErrorIs(t, save(notifyOf(members, "{% if %}")), rules.ErrInvalid, "a text that does not parse")
	require.ErrorIs(t, save(notifyOf(members, strings.Repeat("x", 1001))), rules.ErrInvalid, "a text over 1,000 characters")
}
