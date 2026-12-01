package outboundmessages_test

import (
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListTransactionalPagesOnlyTransactionalMessagesNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env, time.Now)
	s := env.DB.Scoped(fixtures.AcmeID)

	// Every Transactional message of Acme, newest first; the fixtures hold more than two.
	every := s.OutboundMessage().Query().AllX(t.Context())
	transactional := lo.Filter(every, func(msg *ent.OutboundMessage, _ int) bool { return msg.Kind == outboundmessage.KindTransactional })
	want := lo.Map(transactional, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	slices.Sort(want)
	slices.Reverse(want)

	all, err := m.ListTransactional(t.Context(), s, pagination.Params{Page: 1, PageSize: 100}, outboundmessages.TransactionalListFilter{})
	require.NoError(t, err)
	kinds := lo.Map(all.Items, func(msg *ent.OutboundMessage, _ int) outboundmessage.Kind { return msg.Kind })
	ids := lo.Map(all.Items, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	require.Equal(t, want, ids)
	assert.Equal(t, []outboundmessage.Kind{outboundmessage.KindTransactional}, lo.Uniq(kinds))
	assert.IsDecreasing(t, ids)

	// The total counts every message: the last one-message page is the oldest message.
	last, err := m.ListTransactional(t.Context(), s, pagination.Params{Page: all.TotalItems, PageSize: 1}, outboundmessages.TransactionalListFilter{})
	require.NoError(t, err)
	lastIDs := lo.Map(last.Items, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	assert.Equal(t, want[len(want)-1:], lastIDs)

	second, err := m.ListTransactional(t.Context(), s, pagination.Params{Page: 2, PageSize: 1}, outboundmessages.TransactionalListFilter{})
	require.NoError(t, err)
	secondIDs := lo.Map(second.Items, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	require.Equal(t, []int64{all.Items[1].ID}, secondIDs)
	assert.Equal(t, all.TotalItems, second.TotalItems)
}
