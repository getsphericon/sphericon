package rules_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func acme(env *testhelper.TestEnv) *ent.Scoped { return env.DB.Scoped(fixtures.AcmeID) }

// A Rule with Firings is discarded by Delete: it leaves the list and stops firing, and it is still
// read by id, inactive and marked deleted, with its Firings (ADR 0049, ADR 0098).
func TestDeleteOfARuleWithFiringsHidesItStopsItFiringAndKeepsTheFirings(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	page := pagination.Params{Page: 1, PageSize: 100}
	filter := rules.FiringsFilter{RuleID: fixtures.RuleTagClickedID}
	before, err := m.Firings(ctx, acme(env), page, filter)
	require.NoError(t, err)
	require.NotEmpty(t, before.Items)

	require.NoError(t, m.Delete(ctx, acme(env), fixtures.RuleTagClickedID))

	kept, err := m.List(ctx, acme(env), page, rules.ListFilter{})
	require.NoError(t, err)
	assert.NotContains(t, lo.Map(kept.Items, func(r rules.Listed, _ int) int64 { return r.Rule.ID }), int64(fixtures.RuleTagClickedID))
	fired := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-after-delete")
	assert.Empty(t, fired)
	got, err := m.Get(ctx, acme(env), fixtures.RuleTagClickedID)
	require.NoError(t, err, "a deleted Rule is still read by id")
	assert.NotNil(t, got.DiscardedAt)
	assert.Equal(t, definitionstate.ActivityStateInactive, got.ActivityState)
	after, err := m.Firings(ctx, acme(env), page, filter)
	require.NoError(t, err)
	assert.Equal(t, before.TotalItems, after.TotalItems, "its Firings stay readable")
}

// A deleted Rule changes no more: every move but a second Delete is not found, and that one
// changes nothing.
func TestADeletedRuleTakesNoMove(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	s := acme(env)
	id := int64(fixtures.RuleTagClickedID)
	require.NoError(t, m.Delete(ctx, s, id))

	name := "renamed"
	moves := map[string]func() error{
		"update": func() error {
			_, err := m.Update(ctx, s, id, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, s, id)), Name: &name})
			return err
		},
		"publish": func() error { _, err := m.Publish(ctx, s, id, testhelper.RuleRevisionIn(ctx, t, s, id)); return err },
		"revert": func() error {
			_, err := m.Revert(ctx, s, id, new(testhelper.RuleRevisionIn(ctx, t, s, id)))
			return err
		},
		"deactivate": func() error { _, err := m.Deactivate(ctx, s, id); return err },
		"dry run":    func() error { _, err := m.DryRun(ctx, s, id, 999999); return err },
	}
	for move, run := range moves {
		require.ErrorIs(t, run(), rules.ErrNotFound, move)
	}
	require.NoError(t, m.Delete(ctx, s, id), "deleting a deleted Rule changes nothing")
	got, err := m.Get(ctx, s, id)
	require.NoError(t, err)
	assert.Equal(t, fixtures.RuleTagClickedName, got.Name)
}

// Publishing and deleting a fired Rule at the same moment leave it deleted and inactive, or active
// and kept; never deleted and active (a deleted Rule must act on nothing).
func TestPublishingAndDeletingARuleAtOnceNeverLeaveItDeletedAndActive(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	m := testhelper.Module[*rules.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := m.Deactivate(t.Context(), s, fixtures.RuleTagClickedID)
	require.NoError(t, err)

	// Either may be refused because the other won; what matters is the state they leave.
	var publishErr, deleteErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		_, publishErr = m.Publish(t.Context(), s, fixtures.RuleTagClickedID, testhelper.RuleRevisionIn(t.Context(), t, s, fixtures.RuleTagClickedID))
	})
	wg.Go(func() { deleteErr = m.Delete(t.Context(), s, fixtures.RuleTagClickedID) })
	wg.Wait()

	got, err := m.Get(t.Context(), s, fixtures.RuleTagClickedID)
	require.NoError(t, err)
	assert.False(t, got.DiscardedAt != nil && got.ActivityState == definitionstate.ActivityStateActive, "deleted and active (publish: %v, delete: %v)", publishErr, deleteErr)
}

// Delete discards a Rule that never fired too: there is no purge for a row without history yet
// (ADR 0100). It is still read by id, and its versions with it.
func TestDeleteKeepsARuleThatNeverFired(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	require.NoError(t, m.Delete(ctx, acme(env), fixtures.RuleInactiveID))

	got, err := m.Get(ctx, acme(env), fixtures.RuleInactiveID)
	require.NoError(t, err, "a deleted Rule that never fired is still read by id")
	assert.NotNil(t, got.DiscardedAt)
	live, draft := versioneddefinition.LiveAndDraft(got)
	assert.True(t, live != nil || draft != nil, "its versions are kept with it")
}

func TestDeleteOfAnotherWorkspacesRuleIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	assert.ErrorIs(t, rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now).Delete(t.Context(), acme(env), fixtures.RuleGlobexID), rules.ErrNotFound)
}

func tagAction(tag string) []ruleaction.Action {
	return []ruleaction.Action{{Type: ruleaction.ApplyTag, Tag: tag}}
}

// A Rule's draft names its Tag even before it is published (spec #767, "In use"): the Rule never
// published names rule-inactive, and still does once it is.
func TestARuleThatAppliesATagUsesItBeforeAndAfterPublish(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	usingTag := func(l *ent.WorkspaceLocked) ([]*ent.Rule, error) {
		return rulesuse.New().UsingTag(ctx, l, "rule-inactive")
	}
	drafted, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), usingTag)
	require.NoError(t, err)
	_, err = m.Publish(ctx, acme(env), fixtures.RuleInactiveID, testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleInactiveID))
	require.NoError(t, err)
	published, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), usingTag)
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.RuleInactiveID}, lo.Map(drafted, func(r *ent.Rule, _ int) int64 { return r.ID }))
	assert.Equal(t, []int64{fixtures.RuleInactiveID}, lo.Map(published, func(r *ent.Rule, _ int) int64 { return r.ID }))
}

// usingVip reads the kept Rules that name the vip Tag.
func usingVip(l *ent.WorkspaceLocked) ([]*ent.Rule, error) {
	return rulesuse.New().UsingTag(context.Background(), l, "vip")
}

func TestAnActiveRuleWhoseConditionNamesATagUsesIt(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleVipOnly is active and its Condition tests the vip Tag; RuleMultiTrigger removes it.
	using, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), usingVip)

	require.NoError(t, err)
	ids := make([]int64, 0, len(using))
	for _, r := range using {
		ids = append(ids, r.ID)
	}
	assert.Equal(t, []int64{fixtures.RuleVipOnlyID, fixtures.RuleMultiTriggerID}, ids)
}

func TestADeletedRuleUsesNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	require.NoError(t, m.Delete(ctx, acme(env), fixtures.RuleVipOnlyID))
	require.NoError(t, m.Delete(ctx, acme(env), fixtures.RuleMultiTriggerID))

	using, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), usingVip)

	require.NoError(t, err)
	assert.Empty(t, using)
}

func manyActions(n int) []ruleaction.Action {
	actions := make([]ruleaction.Action, n)
	for i := range actions {
		actions[i] = ruleaction.Action{Type: ruleaction.ApplyTag, Tag: "t" + strconv.Itoa(i)}
	}
	return actions
}

func TestCreateRefusesMoreActionsThanTheCap(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Create under test: it refuses more Actions than the cap
	_, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now).Create(t.Context(), acme(env),
		rules.CreateInput{Name: "big", TriggerEvents: testhelper.RuleMatchers("x"), Actions: manyActions(rules.MaxActions + 1)})

	require.ErrorIs(t, err, rules.ErrInvalid)
	assert.Contains(t, err.Error(), fmt.Sprintf("at most %d Actions", rules.MaxActions))
}

func TestCreateAcceptsTheCapExactlyAndUpdateEnforcesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	// test writes: the Create under test: it accepts exactly the cap of Actions
	r, err := m.Create(ctx, acme(env), rules.CreateInput{Name: "full", TriggerEvents: testhelper.RuleMatchers("x"), Actions: manyActions(rules.MaxActions)})
	require.NoError(t, err)

	over := manyActions(rules.MaxActions + 1)
	_, err = m.Update(ctx, acme(env), r.ID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), r.ID)), Actions: &over})
	require.ErrorIs(t, err, rules.ErrInvalid)
}

// conditionOf is an `and` group of n tag leaves: n+1 nodes counting the group.
func conditionOf(n int) string {
	leaf := `{"kind":"tag","name":"vip","operator":"has"}`
	return `{"kind":"group","combinator":"and","entries":[` + strings.TrimSuffix(strings.Repeat(leaf+",", n), ",") + `]}`
}

func TestARuleRefusesAConditionLargerThanTheCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	big := conditionOf(condition.MaxNodes)

	// test writes: the Create under test: it refuses a Condition larger than the cap
	_, err := m.Create(ctx, acme(env), rules.CreateInput{Name: "big", TriggerEvents: testhelper.RuleMatchers("x"), Condition: new(testhelper.RuleCondition(t, big))})
	require.ErrorIs(t, err, rules.ErrInvalid)
	assert.Contains(t, err.Error(), "Condition")

	_, err = m.Update(ctx, acme(env), fixtures.RuleInactiveID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleInactiveID)), Condition: new(testhelper.RuleCondition(t, big))})
	require.ErrorIs(t, err, rules.ErrInvalid)

	fits := conditionOf(condition.MaxNodes - 1)
	// test writes: the Create under test: it accepts a Condition within the cap
	_, err = m.Create(ctx, acme(env), rules.CreateInput{Name: "fits", TriggerEvents: testhelper.RuleMatchers("x"), Condition: new(testhelper.RuleCondition(t, fits))})
	require.NoError(t, err)
}

func TestARuleHasNoCapOnTheirNumber(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	for i := range 30 {
		// test writes: the Create under test: a Workspace has no cap on the number of its Rules
		_, err := m.Create(t.Context(), acme(env), rules.CreateInput{Name: "r" + strconv.Itoa(i), TriggerEvents: testhelper.RuleMatchers("x"), Actions: tagAction("a")})
		require.NoError(t, err)
	}
}

// Create, update, publish, deactivate and delete each leave an Audit entry, and the Actions' values
// never reach one (a later Action kind may hold a secret). Delete records a discard (ADR 0100).
func TestRuleChangesAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John"}
	s := env.Bus.Act(acme(env), actor)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	// test writes: the Create under test: it leaves an Audit entry that never carries the Actions' values
	r, err := m.Create(ctx, s, rules.CreateInput{Name: "audited", TriggerEvents: testhelper.RuleMatchers("x"), Actions: tagAction("secretish")})
	require.NoError(t, err)
	acts := tagAction("secretish2")
	_, err = m.Update(ctx, s, r.ID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, s, r.ID)), Actions: &acts})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, r.ID, testhelper.RuleRevisionIn(ctx, t, s, r.ID))
	require.NoError(t, err)
	_, err = m.Deactivate(ctx, s, r.ID)
	require.NoError(t, err)
	require.NoError(t, m.Delete(ctx, s, r.ID))

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.TargetType == "rule" && e.TargetID == testhelper.ID(r.ID)
	})
	seen := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	for _, e := range entries {
		assert.Equal(t, actor, e.Actor)
		assert.NotContains(t, fmt.Sprint(e.Diff), "secretish")
	}
	// Create inserts the Rule and moves it onto its draft; update, publish and deactivate each move
	// it once more, each under its own action, and delete discards it.
	assert.Equal(t, []auditaction.Action{"rule.create", "rule.update", "rule.update", "rule.publish", "rule.deactivate", "rule.discard"}, seen,
		"update, publish, deactivate and delete each wrote one")
}

// telegram.unbound is a record (ADR 0301): a chat Telegram no longer reaches, found by a send, or
// a chat that proved to be another Contact's, fires no Rule, so no Rule can be saved on it.
func TestCreateRefusesARuleTriggeredByTelegramUnbound(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := testhelper.Module[*rules.Module](env)

	// test writes: the Create under test: it refuses telegram.unbound as a Trigger event and stores nothing
	_, err := m.Create(ctx, acme(env), rules.CreateInput{Name: "Unbound", TriggerEvents: testhelper.RuleMatchers(systemevent.TelegramUnbound)})

	require.ErrorIs(t, err, rules.ErrInvalid)
	stored, err := acme(env).Rule().Query().Where(rule.Name("Unbound")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, stored)
}

// A Rule fires on an Event, so one whose Trigger events are none, or only blanks, is refused
// whichever driver saves it, and nothing is stored.
func TestCreateRefusesARuleWithNoTriggerEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := testhelper.Module[*rules.Module](env)

	for name, triggers := range map[string][]string{"none": nil, "blanks": {" ", ""}} {
		// test writes: the Create under test: it refuses a Rule with no Trigger event and stores nothing
		_, err := m.Create(ctx, acme(env), rules.CreateInput{Name: "No trigger " + name, TriggerEvents: testhelper.RuleMatchers(triggers...)})
		require.ErrorIs(t, err, validation.ErrTooFew, name)

		stored, err := acme(env).Rule().Query().Where(rule.Name("No trigger " + name)).Exist(ctx)
		require.NoError(t, err)
		assert.False(t, stored, name)
	}
}
