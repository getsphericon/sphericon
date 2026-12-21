package condition_test

import (
	"cmp"
	"regexp"
	"strconv"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// orderCount is a test of how many Orders the Contact placed, over all time.
func orderCount(op string, times int) leaf {
	return leaf{"kind": "order", "test": leaf{"measure": "count", "operator": op, "times": times}}
}

// orderRevenue is a test of the net revenue of the Contact's Orders in currency, over all time.
func orderRevenue(op string, amount int64, currency string) leaf {
	return leaf{"kind": "order", "test": leaf{"measure": "revenue", "operator": op, "amount": amount, "currency": currency}}
}

// orderCountWithin is a test of how many Orders the Contact placed in the last withinDays days.
func orderCountWithin(op string, times, withinDays int) leaf {
	l := orderCount(op, times)
	l["test"].(leaf)["withinDays"] = withinDays
	return l
}

// compiledSQL is the statement a Contact query of the Workspace ws runs for the Condition of l, and
// its arguments.
func compiledSQL(t *testing.T, env *testhelper.TestEnv, ws int64, l leaf) (query string, args []any) {
	t.Helper()
	p, err := condition.New(time.Now).Compile(t.Context(), env.DB.Scoped(ws), segmentOf(l))
	require.NoError(t, err)
	sel := sql.Dialect(dialect.Postgres).Select(contact.FieldID).From(sql.Table(contact.Table))
	p(sel)
	return sel.Query()
}

// assertScopedTo asserts that every subquery of the statement over table names the Workspace ws:
// for each time the statement reads table, under its name or an alias, one filter on that read's
// workspace_id bound to ws.
func assertScopedTo(t *testing.T, query string, args []any, table string, ws int64) {
	t.Helper()
	matches := regexp.MustCompile(`(?:FROM|JOIN) "`+table+`"(?: AS "(\w+)")?`).FindAllStringSubmatch(query, -1)
	reads, filtered := make([]any, 0, len(matches)), make([]any, 0, len(matches))
	names := map[string]bool{}
	for _, read := range matches {
		reads = append(reads, ws)
		names[cmp.Or(read[1], table)] = true
	}
	for name := range names {
		for _, f := range regexp.MustCompile(`"`+name+`"\."workspace_id" = \$(\d+)`).FindAllStringSubmatch(query, -1) {
			n, err := strconv.Atoi(f[1])
			require.NoError(t, err)
			filtered = append(filtered, args[n-1])
		}
	}
	require.NotEmpty(t, reads, "the statement reads %s: %s", table, query)
	assert.Equal(t, reads, filtered, "each read of %s filters on the scope's Workspace: %s", table, query)
}

// Each correlated subquery of a leaf names the scope's Workspace, so the workspace_id-led index
// serves it in one descent instead of one per Workspace of the Instance (#3539).
func TestSubqueriesFilterOnTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	const ws = fixtures.AcmeID

	for name, tc := range map[string]struct {
		leaf   leaf
		tables []string
	}{
		"an event count":           {eventLeaf("page_view", "atLeast", 3, 7), []string{"events"}},
		"an engagement count":      {eventLeaf(systemevent.EmailOpened, "atMost", 1, 0), []string{"events"}},
		"a Tag":                    {tagLeaf("vip", "has"), []string{"contact_tags", "tags"}},
		"a missing Tag":            {tagLeaf("vip", "doesNotHave"), []string{"contact_tags", "tags"}},
		"an order count":           {orderCount("atLeast", 2), []string{"orders", "order_movements"}},
		"an order count in a week": {orderCountWithin("atMost", 1, 7), []string{"orders", "order_movements"}},
		"an order revenue":         {orderRevenue("atLeast", 100, "USD"), []string{"orders", "order_movements"}},
		"the last Order":           {orderLast(withinLast(30)), []string{"orders", "order_movements"}},
	} {
		t.Run(name, func(t *testing.T) {
			query, args := compiledSQL(t, env, ws, tc.leaf)
			for _, table := range tc.tables {
				assertScopedTo(t, query, args, table, ws)
			}
		})
	}
}

// A count stops reading at its bound: at least N reads at most N of the Contact's Events and at
// most N reads at most N+1; no aggregate over all of them is left. A sum keeps its aggregate.
func TestCountsReadUpToTheBound(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		leaf  leaf
		limit int
	}{
		"at least 3 events": {eventLeaf("page_view", "atLeast", 3, 0), 3},
		"at most 2 events":  {eventLeaf("page_view", "atMost", 2, 0), 3},
		"at least 2 opens":  {eventLeaf(systemevent.EmailOpened, "atLeast", 2, 0), 2},
		"at least 4 orders": {orderCount("atLeast", 4), 4},
		"at most 4 orders":  {orderCount("atMost", 4), 5},
	} {
		t.Run(name, func(t *testing.T) {
			query, _ := compiledSQL(t, env, fixtures.AcmeID, tc.leaf)
			assert.NotContains(t, query, "HAVING")
			var limits []string
			for _, m := range regexp.MustCompile(`LIMIT (\d+)`).FindAllStringSubmatch(query, -1) {
				limits = append(limits, m[1])
			}
			assert.Equal(t, []string{strconv.Itoa(tc.limit)}, limits, query)
		})
	}

	for name, l := range map[string]leaf{
		"at least once": eventLeaf("page_view", "atLeast", 1, 0),
		"never":         eventLeaf("page_view", "atMost", 0, 0),
	} {
		query, _ := compiledSQL(t, env, fixtures.AcmeID, l)
		assert.NotContains(t, query, "HAVING", name)
		assert.NotContains(t, query, "COUNT", name)
		assert.Contains(t, query, "EXISTS", name)
	}

	query, _ := compiledSQL(t, env, fixtures.AcmeID, orderRevenue("atLeast", 100, "USD"))
	assert.Contains(t, query, "HAVING", "a sum cannot stop early")
}

// The boundaries of a count, both ways: Massive's Ann has 3 page_views and Bob and Cara none; Bob
// opened an email once by hand, Cara twice and Ann never. The bounds meet Contacts with 0, 1, N-1,
// N and N+1 matching Events. At least 0 is refused: an event count takes at least once.
func TestCountBoundaries(t *testing.T) {
	env := testhelper.Setup(t)
	const ann, bob, cara = fixtures.MassiveAnnEmail, fixtures.MassiveBobEmail, fixtures.MassiveCaraEmail
	const opened = systemevent.EmailOpened

	for _, tc := range []struct {
		action, op string
		n          int
		want       []string
	}{
		{"page_view", "atLeast", 1, []string{ann}},
		{"page_view", "atLeast", 2, []string{ann}},
		{"page_view", "atLeast", 3, []string{ann}},
		{"page_view", "atLeast", 4, nil},
		{"page_view", "atMost", 0, []string{bob, cara}},
		{"page_view", "atMost", 2, []string{bob, cara}},
		{"page_view", "atMost", 3, []string{ann, bob, cara}},
		{"page_view", "atMost", 4, []string{ann, bob, cara}},
		{opened, "atLeast", 1, []string{bob, cara}},
		{opened, "atLeast", 2, []string{cara}},
		{opened, "atLeast", 3, nil},
		{opened, "atMost", 0, []string{ann}},
		{opened, "atMost", 1, []string{ann, bob}},
		{opened, "atMost", 2, []string{ann, bob, cara}},
	} {
		got := emailsIn(t, env, fixtures.MassiveID, segmentOf(eventLeaf(tc.action, tc.op, tc.n, 0)))
		assert.ElementsMatch(t, tc.want, got, "%s %s %d", tc.action, tc.op, tc.n)
	}
}

// A Condition compiled in one Workspace counts nothing of another's, whatever Contacts it is read
// over: Massive's Ann has page_views, Acme's Alice an Order in USD and Alice and Carol the Tag vip.
// Compiled in a Workspace without them, the same Condition matches none of those Contacts.
func TestConditionCountsOnlyItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	matching := func(compiledIn, readIn int64, ids []int64, l leaf) []int64 {
		t.Helper()
		p, err := condition.New(time.Now).Compile(ctx, env.DB.Scoped(compiledIn), segmentOf(l))
		require.NoError(t, err)
		got, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(readIn), contact.IDIn(ids...), p).IDs(ctx)
		require.NoError(t, err)
		return got
	}

	acme := []int64{fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID}
	for name, tc := range map[string]struct {
		leaf leaf
		own  []int64
	}{
		"a Tag":            {tagLeaf("vip", "has"), []int64{fixtures.ContactAliceID, fixtures.ContactCarolID}},
		"an order count":   {orderCount("atLeast", 1), []int64{fixtures.ContactAliceID}},
		"an order revenue": {orderRevenue("atLeast", 1, "USD"), []int64{fixtures.ContactAliceID}},
		"the last Order":   {orderLast(withinLast(100000)), []int64{fixtures.ContactAliceID}},
	} {
		own, other := matching(fixtures.AcmeID, fixtures.AcmeID, acme, tc.leaf), matching(fixtures.GlobexID, fixtures.AcmeID, acme, tc.leaf)
		assert.ElementsMatch(t, tc.own, own, name)
		assert.Empty(t, other, name+" compiled in Globex")
	}

	massive := []int64{fixtures.MassiveAnnID, fixtures.MassiveBobID, fixtures.MassiveCaraID}
	viewed := eventLeaf("page_view", "atLeast", 1, 0)
	own, other := matching(fixtures.MassiveID, fixtures.MassiveID, massive, viewed), matching(fixtures.AcmeID, fixtures.MassiveID, massive, viewed)
	assert.Equal(t, []int64{fixtures.MassiveAnnID}, own)
	assert.Empty(t, other, "page_view compiled in Acme")
}
