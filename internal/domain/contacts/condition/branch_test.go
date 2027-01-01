package condition_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// branchOf is a Branch path's Condition: the and-group of entries.
func branchOf(entries ...any) conditiontree.Branch {
	return conditiontree.Branch{Group: opsGroup(entries...)}
}

// A Branch's Conditions are each read three-valued for the Contact, in one read: an engagement
// count of an address that refused tracking is unknown, a test of the Contact holds or fails, and
// a test of the Event the Enrollment began with reads its properties. Ann refused tracking.
func TestABranchsConditionsAreReadTrueFalseOrUnknown(t *testing.T) {
	env := testhelper.Setup(t)
	conds := []conditiontree.Branch{
		branchOf(eventLeaf(systemevent.EmailOpened, "atLeast", 1, 0)),
		branchOf(attribute("first_name", text("eq", "Ann"))),
		branchOf(attribute("first_name", text("eq", "Bob"))),
		branchOf(property("amount", text("eq", "10"))),
		branchOf(negated(eventLeaf(systemevent.EmailOpened, "atLeast", 1, 0))),
	}

	got, err := condition.New(time.Now).Outcomes(t.Context(), scoped.New(env.DB, fixtures.MassiveAnnRefusedID), condition.OutcomesInput{ContactID: fixtures.MassiveAnnRefusedAnnID, Conditions: conds, Properties: map[string]any{"amount": "10"}})

	require.NoError(t, err)
	assert.Equal(t, []conditiontree.Truth{
		conditiontree.TruthUnknown, conditiontree.TruthTrue, conditiontree.TruthFalse, conditiontree.TruthTrue, conditiontree.TruthUnknown,
	}, got)
}

// Only engagement is unknown: a test of a field the Contact has no value of fails. Tara has no
// email address, so `email neq` reads no value for her, and is false.
func TestATestThatReadsNoValueIsFalseInABranch(t *testing.T) {
	env := testhelper.Setup(t)
	conds := []conditiontree.Branch{
		branchOf(attribute("email", text("neq", "x@example.com"))),
		branchOf(negated(attribute("email", text("neq", "x@example.com")))),
		branchOf(attribute("email", text("neq", "x@example.com")), eventLeaf(systemevent.MessageClicked, "atMost", 0, 0)),
	}

	got, err := condition.New(time.Now).Outcomes(t.Context(), scoped.New(env.DB, fixtures.DuffID), condition.OutcomesInput{ContactID: tara, Conditions: conds})

	require.NoError(t, err)
	assert.Equal(t, []conditiontree.Truth{conditiontree.TruthFalse, conditiontree.TruthFalse, conditiontree.TruthFalse}, got)
}

// A Branch path's Condition is checked as a Rule's is: a Custom field it names must be the
// Workspace's.
func TestABranchsConditionNamesOnlyTheWorkspacesCustomFields(t *testing.T) {
	env := testhelper.Setup(t)

	refused, err := condition.New(time.Now).CheckBranch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), branchOf(customField("no_such_field", presence("set"))))

	require.NoError(t, err)
	require.ErrorContains(t, refused, `unknown custom field "no_such_field"`)
}

func TestABranchRefusesAListTestOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	cond := branchOf(leaf{
		"kind": "property", "of": map[string]any{"kind": "http", "name": "catalog"},
		"key": "products", "test": map[string]any{"kind": "list", "filter": opsGroup(prop("sku", text("eq", "Y")))},
	})

	refused, err := condition.New(time.Now).CheckBranch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), cond)

	require.NoError(t, err)
	require.ErrorContains(t, refused, `entry 0: unknown test kind "list"`)
}

// clickedIn is an event test of the clicks of a link holding /pricing in the Broadcast id: its
// filter names what sent the message and tests the Event's own property (ADR 0153).
func clickedIn(id int64) leaf {
	l := eventLeaf(systemevent.MessageClicked, "atLeast", 1, 0)
	l["filter"] = opsGroup(sentBy("broadcast", id), prop("url", text("contains", "/pricing")))
	return l
}

// A Branch path's event test counts only the Events that pass its filter, as a Segment's does: in
// Dunder, the pricing clicker clicked /pricing in the Newsletter, not in the Promo.
func TestABranchsEventTestCountsOnlyTheEventsItsFilterPasses(t *testing.T) {
	env := testhelper.Setup(t)
	conds := []conditiontree.Branch{
		branchOf(clickedIn(fixtures.BroadcastDunderNewsletterID)),
		branchOf(clickedIn(fixtures.BroadcastDunderPromoID)),
	}

	got, err := condition.New(time.Now).Outcomes(t.Context(), scoped.New(env.DB, fixtures.DunderID), condition.OutcomesInput{ContactID: fixtures.DunderPricingClickerID, Conditions: conds})

	require.NoError(t, err)
	assert.Equal(t, []conditiontree.Truth{conditiontree.TruthTrue, conditiontree.TruthFalse}, got)
}
