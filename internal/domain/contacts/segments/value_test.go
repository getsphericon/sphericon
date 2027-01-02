package segments_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// A Condition saved again in another key order and spacing is the one the Segment holds (ADR
// 0169): the save writes nothing, so it records no Audit entry and moves no revision.
func TestSavingTheSameConditionSpelledOtherwiseChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	save := testhelper.Module[*segmentsaving.UseCase](env)
	ctx := t.Context()
	acting := env.Bus.Act(scoped.New(env.DB, fixtures.DomSpellingID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John"})
	audited := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)

	// test writes: the update that respells the condition is the operation under test: it must change nothing
	saved, err := save.Update(ctx, acting, fixtures.SegmentSpellingVipsID, segments.UpdateInput{Revision: new(env.SegmentRevision(ctx, t, fixtures.SegmentSpellingVipsID)), Condition: patch.Set(testhelper.SegmentCondition(t,
		`{ "entries": [ { "operator": "has",  "name": "vip", "kind": "tag" } ], "combinator": "and", "kind": "group" }`))})
	require.NoError(t, err)

	assert.EqualValues(t, 1, saved.Revision, "the revision stays")
	assert.EqualValues(t, 1, saved.Version, "no version is made")
	afterSave := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, audited, afterSave, "no Audit entry")
}

// A Segment with no tests, made with no Condition or with the empty group, holds the empty group
// and matches every Contact of the Workspace (ADR 0169). Duff is the Workspace whose Contacts are
// counted: no other test adds to it.
func TestASegmentWithNoTestsMatchesEveryContact(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	save := testhelper.Module[*segmentsaving.UseCase](env)
	ctx := t.Context()
	duff := scoped.New(env.DB, fixtures.DuffID)
	for name, cond := range map[string]*conditiontree.Segment{"none": nil, "empty group": {Group: conditiontree.Empty()}} {
		// test writes: Create is the operation under test, which holds the empty group
		created, err := save.Create(ctx, duff, segments.CreateInput{Name: name, Condition: cond})
		require.NoError(t, err)

		saved := testhelper.Document(t, created.Condition)
		assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[]}`, saved, name)
		count, err := m.CountMembers(ctx, duff, segments.MembersInput{SegmentID: &created.ID})
		require.NoError(t, err)
		assert.Equal(t, 13, count, "%s: every one of Duff's 13 Contacts", name)
	}
}
