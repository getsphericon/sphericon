package segments_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// plantedSets answers every test with the one set it holds, which Postgres would not: a read that
// returns it read the port. It counts the questions it is asked.
type plantedSets struct {
	ids   []int64
	err   error
	asked int
}

func (p *plantedSets) Sets(_ context.Context, _ int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	p.asked++
	if p.err != nil {
		return condition.SetAnswer{}, p.err
	}
	sets := make([][]int64, len(tests))
	for i := range sets {
		sets[i] = p.ids
	}
	return condition.SetAnswer{Sets: sets}, nil
}

// The counted and paged reads of a Segment's Contacts read the sets the port answers, each in one
// read: the page and its total come from the one answer (ADR 0347). Massive's Segment of Contacts that
// opened no email holds Ann in Postgres; the port says Bob.
func TestASegmentsContactsAreReadFromTheSetsOfThePort(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	ws := env.DB.Scoped(fixtures.MassiveID)
	id := int64(fixtures.SegmentMassiveUnengagedID)
	src := &plantedSets{ids: []int64{fixtures.MassiveBobID}}
	m := testhelper.Module[*segments.Module](env)

	viaPostgres, err := m.ContactsList(ctx, ws, segments.ContactsListInput{SegmentID: id, Page: pagination.Params{Page: 1, PageSize: 10}})
	require.NoError(t, err)
	require.Equal(t, []int64{fixtures.MassiveAnnID}, idsOf(viaPostgres.Items))

	m.UseEventSets(src)
	list, err := m.ContactsList(ctx, ws, segments.ContactsListInput{SegmentID: id, Page: pagination.Params{Page: 1, PageSize: 10}})
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.MassiveBobID}, idsOf(list.Items))
	assert.Equal(t, 1, list.TotalItems)
	assert.Equal(t, 1, src.asked, "the page and its total are one read")

	keyset, err := m.Contacts(ctx, ws, segments.ContactsInput{SegmentID: &id, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.MassiveBobID}, idsOf(keyset.Items))
	assert.Equal(t, 2, src.asked)
}

// A source that answers none leaves the reads as they were, and one that fails fails the read: it
// is not half read from Postgres.
func TestASourceAnsweringNoneOrFailingLeavesTheContactsReadWhole(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	ws := env.DB.Scoped(fixtures.MassiveID)
	id := int64(fixtures.SegmentMassiveUnengagedID)
	m := testhelper.Module[*segments.Module](env).UseEventSets(condition.CoreSets)

	list, err := m.ContactsList(ctx, ws, segments.ContactsListInput{SegmentID: id, Page: pagination.Params{Page: 1, PageSize: 10}})
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.MassiveAnnID}, idsOf(list.Items))
	assert.Equal(t, 1, list.TotalItems)

	boom := errors.New("the store is down")
	m.UseEventSets(&plantedSets{err: boom})
	_, err = m.ContactsList(ctx, ws, segments.ContactsListInput{SegmentID: id, Page: pagination.Params{Page: 1, PageSize: 10}})
	require.ErrorIs(t, err, boom)
}
