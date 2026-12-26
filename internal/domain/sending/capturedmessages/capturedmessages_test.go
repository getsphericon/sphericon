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

// The purge runs across the instance, so the tests name the rows of their fixtures rather than
// count the instance: every message past the window goes, the named ones among them, and a named
// one inside the window stays.
func TestPurgeDeletesMessagesPastTheRetentionWindowAcrossWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	window := 7 * 24 * time.Hour
	expired := idsOlderThan(t, env, window)
	require.Subset(t, expired, []int64{fixtures.CapturedMessageUmbrellaExpiredOneID, fixtures.CapturedMessageUmbrellaExpiredTwoID},
		"the fixtures hold Umbrella's two messages past the window")

	_, err := capturedmessages.New(1, time.Now).Purge(ctx, env.Unscoped, window, 1)

	require.NoError(t, err)
	assert.False(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.IDIn(expired...)).ExistX(ctx), "in batches of one, every expired message still goes")
	assert.True(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(fixtures.CapturedMessageAcmeArchivedInboxID)).ExistX(ctx), "six days old, inside the window")
}

func TestPurgeFollowsTheWindowItIsGiven(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Five days: past the window are Acme's archived message of six days ago and Umbrella's of nine
	// and ten, which a seven-day window keeps the first of.
	window := 5 * 24 * time.Hour
	expired := idsOlderThan(t, env, window)
	require.Subset(t, expired, []int64{
		fixtures.CapturedMessageAcmeArchivedInboxID, fixtures.CapturedMessageUmbrellaExpiredOneID, fixtures.CapturedMessageUmbrellaExpiredTwoID,
	}, "the fixtures hold messages of more than five days old")

	_, err := capturedmessages.New(1, time.Now).Purge(ctx, env.Unscoped, window, 100)

	require.NoError(t, err)
	assert.False(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.IDIn(expired...)).ExistX(ctx), "every message older than the window goes")
	assert.True(t, env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(fixtures.CapturedMessageGlobexNewsletterID)).ExistX(ctx), "three days old, inside the window")
}

// idsOlderThan names the captured messages of every Workspace older than the window.
func idsOlderThan(t *testing.T, env *testhelper.TestEnv, window time.Duration) []int64 {
	t.Helper()
	return env.Unscoped.CapturedMessage.Query().Where(capturedmessage.CreatedAtLT(time.Now().Add(-window))).IDsX(t.Context())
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

// A Captured message holds its recipient, each visible copy and the reply address, found by the whole address.
func TestNamingFindsTheRecipientTheCopiesAndTheReplyAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.GlobexID)
	c := capturedmessages.New(200, time.Now).Capturer(s, fixtures.IntegrationGlobexInboxID)
	require.NoError(t, c.Capture(t.Context(), messaging.Captured{
		Message: messaging.EmailMessage{To: "ada@example.com", From: "hello@globex.test", Subject: "copied", Text: "x"},
		Headers: []messaging.Header{{Name: "To", Value: "<ada@example.com>"}, {Name: "Cc", Value: "<joann@example.com>, <books@example.com>"}, {Name: "Reply-To", Value: "<help@example.com>"}},
	}))
	subjects := func(addresses ...string) []string {
		return s.CapturedMessage().Query().Where(capturedmessages.Naming(addresses...)).Select(capturedmessage.FieldSubject).StringsX(t.Context())
	}

	recipient, copied := subjects("ada@example.com"), subjects("nobody@example.com", "books@example.com")
	tail, reply := subjects("ann@example.com"), subjects("help@example.com")

	assert.Equal(t, []string{"copied"}, recipient)
	assert.Equal(t, []string{"copied"}, copied)
	assert.Equal(t, []string{"copied"}, reply)
	assert.Empty(t, tail, "an address another one ends with is not it")
}
