package outboundmessages_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// onlyTransactional narrows the list to the Transactional messages.
var onlyTransactional = outboundmessages.ListFilter{Kinds: []messagekind.Kind{messagekind.Transactional}}

// listAllTransactional reads every page of the Workspace's Transactional messages.
func listAllTransactional(t *testing.T, s *scoped.Scoped) []*ent.OutboundMessage {
	t.Helper()
	var all []*ent.OutboundMessage
	for number, pages := 1, 1; number <= pages; number++ {
		page, err := outboundmessages.NewMessages().List(t.Context(), s, pagination.Params{Page: number, PageSize: 100}, onlyTransactional)
		require.NoError(t, err)
		all = append(all, page.Items...)
		pages = page.TotalPages
	}
	return all
}

func TestListOfOneKindPagesOnlyItsMessagesNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	m := outboundmessages.NewMessages()
	s := scoped.New(env.DB, fixtures.AcmeID)

	all := listAllTransactional(t, s)
	kinds := lo.Map(all, func(msg *ent.OutboundMessage, _ int) messagekind.Kind { return msg.Kind })
	ids := lo.Map(all, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	named := []int64{fixtures.OutboundMessageStaleClaimID, fixtures.OutboundMessageFailedID, fixtures.OutboundMessageSkippedID, fixtures.OutboundMessageWelcomeID}
	listedNamed := lo.Filter(ids, func(id int64, _ int) bool { return lo.Contains(named, id) })
	require.Equal(t, named, listedNamed, "the Transactional messages of Acme, newest first")
	assert.Equal(t, []messagekind.Kind{messagekind.Transactional}, lo.Uniq(kinds))
	assert.NotContains(t, ids, int64(fixtures.OutboundMessageGlobexID))
	assert.IsDecreasing(t, ids)

	// One message a page: the pages go newest to oldest, and the last holds the oldest message.
	first, err := m.List(t.Context(), s, pagination.Params{Page: 1, PageSize: 1}, onlyTransactional)
	require.NoError(t, err)
	second, err := m.List(t.Context(), s, pagination.Params{Page: 2, PageSize: 1}, onlyTransactional)
	require.NoError(t, err)
	last, err := m.List(t.Context(), s, pagination.Params{Page: first.TotalItems, PageSize: 1}, onlyTransactional)
	require.NoError(t, err)
	assert.Greater(t, first.Items[0].ID, second.Items[0].ID)
	assert.Equal(t, first.TotalItems, second.TotalItems)
	assert.LessOrEqual(t, last.Items[0].ID, int64(fixtures.OutboundMessageWelcomeID), "the oldest is no newer than the oldest named message")
}
