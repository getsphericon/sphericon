package capturedmessages_test

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func captureOne(t *testing.T, c messaging.Capturer, subject string) {
	t.Helper()
	require.NoError(t, c.Capture(t.Context(), messaging.Captured{
		Message: messaging.EmailMessage{To: "ada@example.com", From: "hello@globex.test", Subject: subject, HTML: "<p>x</p>", Text: "x"},
	}))
}

func TestCapturingKeepsOnlyTheNewestMessagesOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.GlobexID)
	c := capturedmessages.New(3, time.Now).Capturer(s, fixtures.IntegrationGlobexInboxID)
	oldestFirst := func() []string {
		return s.CapturedMessage().Query().Order(capturedmessage.ByCreatedAt(), capturedmessage.ByID()).
			Select(capturedmessage.FieldSubject).StringsX(t.Context())
	}
	fixture := oldestFirst()
	require.Equal(t, []string{fixtures.CapturedMessageGlobexNewsletterSubject, fixtures.CapturedMessageGlobexWelcomeSubject}, fixture,
		"the fixture holds two")

	captureOne(t, c, "third")
	captureOne(t, c, "fourth")

	subjects := oldestFirst()
	assert.Equal(t, []string{fixtures.CapturedMessageGlobexWelcomeSubject, "third", "fourth"}, subjects,
		"the oldest went first; the newest of the fixture stays")
}

func TestCappingOneWorkspaceLeavesAnotherUntouched(t *testing.T) {
	env := testhelper.Setup(t)
	umbrellas := func() []int64 { return env.DB.Scoped(fixtures.UmbrellaID).CapturedMessage().Query().IDsX(t.Context()) }
	other := umbrellas()
	require.Contains(t, other, int64(fixtures.CapturedMessageUmbrellaID))
	c := capturedmessages.New(1, time.Now).Capturer(env.DB.Scoped(fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	captureOne(t, c, "only")

	globex := env.DB.Scoped(fixtures.GlobexID).CapturedMessage().Query().Select(capturedmessage.FieldSubject).StringsX(t.Context())
	assert.Equal(t, []string{"only"}, globex)
	untouched := umbrellas()
	assert.ElementsMatch(t, other, untouched)
}

// Concurrent sends each insert and trim on their own connection; the last trim sees every committed
// insert, so the Workspace ends at the cap. The other tests ride one go-txdb transaction, which
// serializes statements, so this one runs on a committed env.
func TestConcurrentCapturesNeverLeaveMoreThanTheCap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.GlobexID)
	const kept = 5
	c := capturedmessages.New(kept, time.Now).Capturer(s, fixtures.IntegrationGlobexInboxID)
	// Every message the Workspace held: the fixture's and each one a Capture writes, which the hook
	// dates a millisecond after the one before, so no two captures tie on the trim's order.
	held := s.CapturedMessage().Query().AllX(t.Context())
	var mu sync.Mutex
	var written atomic.Int64
	start := time.Now()
	env.Unscoped.CapturedMessage.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if create, ok := m.(*ent.CapturedMessageMutation); ok && m.Op().Is(ent.OpCreate) {
				create.SetCreatedAt(start.Add(time.Duration(written.Add(1)) * time.Millisecond))
			}
			v, err := next.Mutate(ctx, m)
			if row, ok := v.(*ent.CapturedMessage); ok && err == nil && m.Op().Is(ent.OpCreate) {
				mu.Lock()
				held = append(held, row)
				mu.Unlock()
			}
			return v, err
		})
	})

	var wg sync.WaitGroup
	errs := make([]error, 24)
	for i := range errs {
		wg.Go(func() {
			errs[i] = c.Capture(t.Context(), messaging.Captured{
				Message: messaging.EmailMessage{To: "ada@example.com", From: "hello@globex.test", Subject: fmt.Sprintf("m%d", i), HTML: "<p>x</p>", Text: "x"},
			})
		})
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	slices.SortFunc(held, func(a, b *ent.CapturedMessage) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.ID, a.ID))
	})
	newest := lo.Map(held[:kept], func(m *ent.CapturedMessage, _ int) int64 { return m.ID })
	left := s.CapturedMessage().Query().IDsX(t.Context())
	assert.ElementsMatch(t, newest, left, "the newest messages, as many as the cap")
}

func TestPurgeDeletesMessagesPastTheRetentionWindowAcrossWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.CapturedMessage.Query().IDsX(ctx)

	deleted, err := capturedmessages.New(1, time.Now).Purge(ctx, env.Unscoped, 7*24*time.Hour, 1)

	require.NoError(t, err)
	assert.EqualValues(t, 2, deleted, "in batches of one, every expired message still goes")
	left := env.Unscoped.CapturedMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, lo.Without(before, fixtures.CapturedMessageUmbrellaExpiredOneID, fixtures.CapturedMessageUmbrellaExpiredTwoID), left)
	assert.False(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.IDIn(
		fixtures.CapturedMessageUmbrellaExpiredOneID, fixtures.CapturedMessageUmbrellaExpiredTwoID)).ExistX(ctx))
	assert.True(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(fixtures.CapturedMessageAcmeArchivedInboxID)).ExistX(ctx), "six days old, inside the window")
}

func TestPurgeFollowsTheWindowItIsGiven(t *testing.T) {
	env := testhelper.Setup(t)
	// Five days: past the window are the messages of six, nine and ten days ago, which a seven-day
	// window keeps one of.
	window := 5 * 24 * time.Hour
	cutoff := time.Now().Add(-window)
	older := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.CreatedAtLT(cutoff)).IDsX(t.Context())
	require.ElementsMatch(t, []int64{
		fixtures.CapturedMessageAcmeArchivedInboxID, fixtures.CapturedMessageUmbrellaExpiredOneID, fixtures.CapturedMessageUmbrellaExpiredTwoID,
	}, older, "the fixtures hold messages of more than five days old")
	newer := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.CreatedAtGTE(cutoff)).IDsX(t.Context())

	deleted, err := capturedmessages.New(1, time.Now).Purge(t.Context(), env.Unscoped, window, 100)

	require.NoError(t, err)
	assert.EqualValues(t, 3, deleted, "every message older than the window goes")
	left := env.Unscoped.CapturedMessage.Query().IDsX(t.Context())
	assert.ElementsMatch(t, newer, left, "the newer ones stay")
	assert.Contains(t, left, int64(fixtures.CapturedMessageGlobexNewsletterID), "three days old, inside the window")
}

func TestPurgeWithAZeroWindowDeletesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.CapturedMessage.Query().IDsX(t.Context())

	deleted, err := capturedmessages.New(1, time.Now).Purge(t.Context(), env.Unscoped, 0, 10)

	require.NoError(t, err)
	assert.Zero(t, deleted)
	after := env.Unscoped.CapturedMessage.Query().IDsX(t.Context())
	assert.ElementsMatch(t, before, after)
}
