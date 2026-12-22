package condition_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/fixtures/conditioncorpus"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// verdictsOf compiles the case's Condition with m on the scope s and reads which of the Contacts
// it matches and which it leaves out for unknown engagement.
func verdictsOf(t *testing.T, m *condition.Module, s *ent.Scoped, c conditioncorpus.Case) (matched, leftOut []int64) {
	t.Helper()
	ctx := t.Context()
	among := c.Among
	if among == nil {
		var err error
		among, err = s.Contact().Query().IDs(ctx)
		require.NoError(t, err)
	}
	matches, err := m.Compile(ctx, s, c.Condition)
	require.NoError(t, err)
	unknown, err := m.LeftOut(ctx, s, c.Condition)
	require.NoError(t, err)
	matched, err = s.Contact().Query().Where(contact.IDIn(among...), matches).Order(contact.ByID()).IDs(ctx)
	require.NoError(t, err)
	leftOut, err = s.Contact().Query().Where(contact.IDIn(among...), unknown).Order(contact.ByID()).IDs(ctx)
	require.NoError(t, err)
	return matched, leftOut
}

func orNil(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	return ids
}

// The corpus runs on the compiler as it is, by the correlated subqueries.
func TestCorpusOnTheCorrelatedSubqueries(t *testing.T) {
	env := testhelper.Setup(t)
	for _, c := range conditioncorpus.Cases() {
		t.Run(c.Name, func(t *testing.T) {
			matched, leftOut := verdictsOf(t, condition.New(time.Now), env.DB.Scoped(c.Workspace), c)
			assert.Equal(t, orNil(c.Matched), orNil(matched))
			assert.Equal(t, orNil(c.LeftOut), orNil(leftOut))
		})
	}
}

// The same corpus runs through the set path, a source answering each test from Postgres: every
// Event and Order test is read from a set, and the Contacts are the same.
func TestCorpusThroughTheSetPath(t *testing.T) {
	env := testhelper.Setup(t)
	bus := testhelper.Module[*events.Bus](env)
	for _, c := range conditioncorpus.Cases() {
		t.Run(c.Name, func(t *testing.T) {
			s := env.DB.Scoped(c.Workspace)
			var source *postgresSource
			var matched, leftOut []int64
			err := bus.WithinSnapshotTx(t.Context(), s, func(ts *ent.Scoped) error {
				// The source reads through the transaction: the test database holds one connection.
				source = newPostgresSource(condition.New(time.Now), ts)
				m, err := condition.New(time.Now).UseSets(source).WithSetsOf(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				matched, leftOut = verdictsOf(t, m, ts, c)
				return nil
			})
			require.NoError(t, err)

			assert.Equal(t, orNil(c.Matched), orNil(matched))
			assert.Equal(t, orNil(c.LeftOut), orNil(leftOut))
			assert.NotEmpty(t, source.Asked, "the Condition's tests were asked of the source")
		})
	}
}

// refusingSets fails the test when it is asked.
type refusingSets struct{ t *testing.T }

func (r refusingSets) Sets(context.Context, int64, []condition.SetTest) (condition.SetAnswer, error) {
	r.t.Error("the port was consulted")
	return condition.SetAnswer{}, nil
}

// An evaluation of one Contact compiles by the correlated subqueries and never consults the port.
func TestEvaluationsOfOneContactNeverConsultThePort(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.MassiveID)
	m := condition.New(time.Now).UseSets(refusingSets{t})
	opened := ruleOf(eventLeaf("page_view", "atLeast", 1, 7), orderCount("atLeast", 1))

	rule, err := m.RulePredicate(t.Context(), s, opened, nil)
	require.NoError(t, err)
	matched, err := s.Contact().Query().Where(contact.ID(fixtures.MassiveAnnID), rule).IDs(t.Context())
	require.NoError(t, err)

	assert.Empty(t, matched, "Ann has no Order")
}

// A source that answers none, or a Condition with no Event or Order test, leaves the read as it is.
func TestASourceAnsweringNoneLeavesTheReadOnPostgres(t *testing.T) {
	env := testhelper.Setup(t)
	bus := testhelper.Module[*events.Bus](env)
	s := env.DB.Scoped(fixtures.MassiveID)
	g := conditiontree.Segment{Group: opsGroup(eventLeaf("page_view", "atLeast", 1, 0))}

	var matched []int64
	err := bus.WithinSnapshotTx(t.Context(), s, func(ts *ent.Scoped) error {
		m, err := condition.New(time.Now).UseSets(condition.CoreSets).WithSetsOf(t.Context(), ts, g)
		require.NoError(t, err)
		p, err := m.Compile(t.Context(), ts, g)
		require.NoError(t, err)
		matched, err = ts.Contact().Query().Where(p).IDs(t.Context())
		return err
	})
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.MassiveAnnID}, matched)
}

// postgresSource is the source newPostgresSource makes.
type postgresSource struct {
	m     *condition.Module
	s     *ent.Scoped
	Asked [][]condition.SetTest
}

// newPostgresSource is a source of the port that answers each test from Postgres, by the correlated
// subqueries of m over the Workspace of s: the set path proven equal to the compiler's own before any
// store exists. It records what it was asked in Asked.
func newPostgresSource(m *condition.Module, s *ent.Scoped) *postgresSource {
	return &postgresSource{m: m, s: s}
}

// Sets answers every test of one call.
func (p *postgresSource) Sets(ctx context.Context, _ int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	p.Asked = append(p.Asked, tests)
	sets := make([][]int64, len(tests))
	for i, t := range tests {
		got, err := p.m.Contacts(ctx, p.s, t)
		if err != nil {
			return condition.SetAnswer{}, err
		}
		if got == nil {
			got = []int64{}
		}
		sets[i] = got
	}
	return condition.SetAnswer{Sets: sets}, nil
}
