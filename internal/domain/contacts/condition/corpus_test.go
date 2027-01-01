package condition_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/fixtures/conditioncorpus"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The corpus runs on the compiler as it is, by the correlated subqueries.
func TestCorpusOnTheCorrelatedSubqueries(t *testing.T) {
	env := testhelper.Setup(t)
	for _, c := range conditioncorpus.Cases() {
		t.Run(c.Name, func(t *testing.T) {
			matched, leftOut := conditioncorpus.Verdicts(t, condition.New(time.Now), scoped.New(env.DB, c.Workspace), c)
			conditioncorpus.AssertVerdicts(t, c, matched, leftOut)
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
			s := scoped.New(env.DB, c.Workspace)
			var source *postgresSource
			var matched, leftOut []int64
			err := bus.WithinSnapshotTx(t.Context(), s, func(ts *scoped.Scoped) error {
				// The source reads through the transaction: the test database holds one connection.
				source = newPostgresSource(condition.New(time.Now), ts)
				m, err := condition.NewReadingSets(time.Now, source).WithSetsOf(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				matched, leftOut = conditioncorpus.Verdicts(t, m, ts, c)
				return nil
			})
			require.NoError(t, err)

			conditioncorpus.AssertVerdicts(t, c, matched, leftOut)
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
	s := scoped.New(env.DB, fixtures.MassiveID)
	m := condition.NewReadingSets(time.Now, refusingSets{t})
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
	s := scoped.New(env.DB, fixtures.MassiveID)
	g := conditiontree.Segment{Group: opsGroup(eventLeaf("page_view", "atLeast", 1, 0))}

	var matched []int64
	err := bus.WithinSnapshotTx(t.Context(), s, func(ts *scoped.Scoped) error {
		m, err := condition.NewReadingSets(time.Now, condition.CoreSets).WithSetsOf(t.Context(), ts, g)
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
	s     *scoped.Scoped
	Asked [][]condition.SetTest
}

// newPostgresSource is a source of the port that answers each test from Postgres, by the correlated
// subqueries of m over the Workspace of s: the set path proven equal to the compiler's own before any
// store exists. It records what it was asked in Asked.
func newPostgresSource(m *condition.Module, s *scoped.Scoped) *postgresSource {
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
