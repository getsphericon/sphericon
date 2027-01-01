package conditioncorpus

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Compiler is the part of the Condition module (condition.Module) that Verdicts reads. It is an
// interface here because test support imports no domain module (easement.yml, testsupport).
type Compiler interface {
	Compile(ctx context.Context, s *scoped.Scoped, g conditiontree.Segment) (predicate.Contact, error)
	LeftOut(ctx context.Context, s *scoped.Scoped, g conditiontree.Segment) (predicate.Contact, error)
}

// Verdicts compiles the case's Condition with m on the scope s and reads which of the Contacts it
// matches and which it leaves out for unknown engagement, ascending.
func Verdicts(tb testing.TB, m Compiler, s *scoped.Scoped, c Case) (matched, leftOut []int64) {
	tb.Helper()
	ctx := tb.Context()
	among := c.Among
	if among == nil {
		var err error
		among, err = s.Contact().Query().IDs(ctx)
		require.NoError(tb, err)
	}
	matches, err := m.Compile(ctx, s, c.Condition)
	require.NoError(tb, err)
	unknown, err := m.LeftOut(ctx, s, c.Condition)
	require.NoError(tb, err)
	matched, err = s.Contact().Query().Where(contact.IDIn(among...), matches).Order(contact.ByID()).IDs(ctx)
	require.NoError(tb, err)
	leftOut, err = s.Contact().Query().Where(contact.IDIn(among...), unknown).Order(contact.ByID()).IDs(ctx)
	require.NoError(tb, err)
	return matched, leftOut
}

// AssertVerdicts asserts that the Contacts matched and left out are the case's, an empty list being
// none.
func AssertVerdicts(tb testing.TB, c Case, matched, leftOut []int64) {
	tb.Helper()
	assert.ElementsMatch(tb, c.Matched, matched)
	assert.ElementsMatch(tb, c.LeftOut, leftOut)
}
