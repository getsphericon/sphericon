package idempotencykeys_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setup(t *testing.T) (*testhelper.Clock, *idempotencykeys.Module, *ent.Scoped) {
	t.Helper()
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	return clock, testhelper.Module[*idempotencykeys.Module](env), env.DB.Scoped(fixtures.AcmeID)
}

// The answers of the requests below: the first request of a key gives answer, and the request of
// another body, which a key of its own runs, gives otherAnswer, so an outcome shows which one ran.
var (
	answer      = idempotencykeys.Answer{Status: 201, Headers: map[string][]string{"Location": {"/api/contacts/7"}}, Body: []byte(`{"id":"7"}`)}
	otherAnswer = idempotencykeys.Answer{Status: 201, Headers: map[string][]string{"Location": {"/api/contacts/8"}}, Body: []byte(`{"id":"8"}`)}
)

// firstRequest is the request most tests make: the production token's key "k1".
var firstRequest = idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}

// withHash is the request of the same key that asks for something else.
func withHash(req idempotencykeys.Request, hash string) idempotencykeys.Request {
	req.Hash = hash
	return req
}

// withKey is the same request under another key.
func withKey(req idempotencykeys.Request, key string) idempotencykeys.Request {
	req.Key = key
	return req
}

// refusalOf is the refusal err is.
func refusalOf(t *testing.T, err error) *validation.RefusalError {
	t.Helper()
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	return refusal
}

// answers is a request that answers a and asks for it to be kept.
func answers(a idempotencykeys.Answer) func(context.Context) (idempotencykeys.Answer, bool) {
	return func(context.Context) (idempotencykeys.Answer, bool) { return a, true }
}

func TestTheFirstRequestOfAKeyRunsAndItsRepeatGetsTheStoredAnswer(t *testing.T) {
	_, keys, s := setup(t)
	req := firstRequest

	first, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)
	repeat, err := keys.Run(t.Context(), s, req, answers(otherAnswer))
	require.NoError(t, err)

	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, first, "the first request runs and answers")
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer, Replayed: true}, repeat, "the repeat gets the stored answer and runs nothing")
}

func TestARepeatWithAnotherRequestIsRefusedWithItsCodeOnceTheFirstHasFinished(t *testing.T) {
	_, keys, s := setup(t)
	req := firstRequest
	_, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)

	other, err := keys.Run(t.Context(), s, withHash(req, "another"), answers(otherAnswer))

	require.ErrorIs(t, err, idempotencykeys.ErrReused)
	refusal := refusalOf(t, err)
	assert.Equal(t, validation.CodeIdempotencyKeyReused, refusal.Code())
	assert.Equal(t, validation.KindUnprocessable, refusal.Kind())
	assert.Equal(t, idempotencykeys.Outcome{}, other, "the other request did not run")
}

// While the first request runs, a repeat of it is a conflict, and a request that is not the same is
// refused as it is once the first has finished.
func TestARepeatWhileTheFirstRequestRunsIsRefused(t *testing.T) {
	_, keys, s := setup(t)
	req := firstRequest
	var same, other error

	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		_, same = keys.Run(ctx, s, req, answers(otherAnswer))
		_, other = keys.Run(ctx, s, withHash(req, "another"), answers(otherAnswer))
		return answer, true
	})

	require.NoError(t, err)
	require.ErrorIs(t, same, idempotencykeys.ErrInUse)
	refusal := refusalOf(t, same)
	assert.Equal(t, validation.CodeIdempotencyKeyInUse, refusal.Code())
	assert.Equal(t, validation.KindConflict, refusal.Kind())
	require.ErrorIs(t, other, idempotencykeys.ErrReused)
}

func TestTwoTokensUseTheSameKeyIndependently(t *testing.T) {
	_, keys, s := setup(t)
	a := withKey(firstRequest, "shared")
	b := withHash(withKey(firstRequest, "shared"), "h2")
	b.TokenID = fixtures.ContractTokenID

	_, err := keys.Run(t.Context(), s, a, answers(answer))
	require.NoError(t, err)
	second, err := keys.Run(t.Context(), s, b, answers(otherAnswer))

	require.NoError(t, err, "the other token's key is its own, whatever the first asked for")
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, second, "it runs its own request")
}

func TestAKeyOlderThan24HoursIsForgotten(t *testing.T) {
	clock, keys, s := setup(t)
	req := firstRequest
	_, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)

	clock.Advance(idempotencykeys.Lifetime - time.Minute)
	kept, err := keys.Run(t.Context(), s, req, answers(otherAnswer))
	require.NoError(t, err)
	clock.Advance(time.Minute)
	another := withHash(req, "another request")
	forgotten, err := keys.Run(t.Context(), s, another, answers(otherAnswer))

	require.NoError(t, err, "forgotten: the key is free for another request")
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer, Replayed: true}, kept, "still kept just short of 24 hours")
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, forgotten, "and the request is a first one again")
}

func TestAClaimWhoseRequestIsGoneFreesItself(t *testing.T) {
	clock, keys, s := setup(t)
	req := firstRequest
	var retried idempotencykeys.Outcome
	var retryErr error

	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		clock.Advance(idempotencykeys.Lease + time.Second)
		retried, retryErr = keys.Run(ctx, s, req, answers(otherAnswer))
		return answer, false
	})

	require.NoError(t, err)
	require.NoError(t, retryErr, "a retry meets no conflict once the lease has run out")
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, retried, "it runs the request again")
}

func TestAnAnswerNotWorthKeepingFreesTheKey(t *testing.T) {
	_, keys, s := setup(t)
	req := firstRequest
	serverFault := func(context.Context) (idempotencykeys.Answer, bool) {
		return idempotencykeys.Answer{Status: 500}, false
	}

	_, err := keys.Run(t.Context(), s, req, serverFault)
	require.NoError(t, err)
	retry, err := keys.Run(t.Context(), s, req, answers(answer))

	require.NoError(t, err)
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, retry, "the retry ran the request again")
}

func TestARequestThatPanicsFreesItsKey(t *testing.T) {
	_, keys, s := setup(t)
	req := firstRequest

	assert.Panics(t, func() {
		_, err := keys.Run(t.Context(), s, req, func(context.Context) (idempotencykeys.Answer, bool) { panic("boom") })
		assert.NoError(t, err)
	})
	retry, err := keys.Run(t.Context(), s, req, answers(answer))

	require.NoError(t, err)
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, retry, "the retry runs the request")
}

func TestAnEmptyOrTooLongKeyIsRefusedAndTheLongestKeyIsTaken(t *testing.T) {
	_, keys, s := setup(t)

	_, empty := keys.Run(t.Context(), s, withKey(firstRequest, ""), answers(answer))
	_, long := keys.Run(t.Context(), s, withKey(firstRequest, strings.Repeat("k", 256)), answers(answer))
	longest, err := keys.Run(t.Context(), s, withKey(firstRequest, strings.Repeat("k", 255)), answers(answer))

	require.ErrorIs(t, empty, validation.ErrTooShort)
	require.ErrorIs(t, long, validation.ErrTooLong)
	require.NoError(t, err)
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, longest)
}

func TestPruneDeletesTheKeysPastTheirLifetime(t *testing.T) {
	clock, keys, s := setup(t)
	ctx := t.Context()
	for _, k := range []string{"old1", "old2"} {
		_, err := keys.Run(ctx, s, withKey(firstRequest, k), answers(answer))
		require.NoError(t, err)
	}
	clock.Advance(idempotencykeys.Lifetime + time.Hour)
	_, err := keys.Run(ctx, s, withKey(firstRequest, "fresh"), answers(answer))
	require.NoError(t, err)

	_, err = keys.Prune(ctx)
	require.NoError(t, err)
	left, err := s.IdempotencyKey().Query().Where(idempotencykey.APITokenID(fixtures.ProductionTokenID)).Select(idempotencykey.FieldKey).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"fresh"}, left, "the two old keys went and the fresh one stays")
}

// takenOver runs the first request of req, which outlives its lease; a second request takes the key
// over and runs until the test lets it go. finishFirst is what the first request answers when it ends.
// It returns the second request's result channel and, once the first has ended, the row the key holds.
func takenOver(t *testing.T, clock *testhelper.Clock, keys *idempotencykeys.Module, s *ent.Scoped, req idempotencykeys.Request, first idempotencykeys.Answer, keepFirst bool) (release func() idempotencykeys.Outcome, before, after *ent.IdempotencyKey) {
	t.Helper()
	started, let := make(chan struct{}), make(chan struct{})
	done := make(chan idempotencykeys.Outcome, 1)
	// test writes: Run is the operation under test: every caller asserts the answer and the stored key after a takeover of its lease
	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		clock.Advance(idempotencykeys.Lease + time.Second)
		go func() {
			// test writes: Run of the newer attempt is the operation under test: every caller asserts the outcome of the takeover
			out, err := keys.Run(ctx, s, req, func(context.Context) (idempotencykeys.Answer, bool) {
				close(started)
				<-let
				return otherAnswer, true
			})
			assert.NoError(t, err)
			done <- out
		}()
		<-started
		var err error
		before, err = s.IdempotencyKey().Query().Where(idempotencykey.Key(req.Key)).Only(ctx)
		assert.NoError(t, err)
		return first, keepFirst
	})
	require.NoError(t, err)
	after, err = s.IdempotencyKey().Query().Where(idempotencykey.Key(req.Key)).Only(t.Context())
	require.NoError(t, err, "the newer attempt's row is still there")
	return func() idempotencykeys.Outcome { close(let); return <-done }, before, after
}

func TestATakeoverKeepsTheRowAndRaisesItsGeneration(t *testing.T) {
	clock, keys, s := setup(t)

	release, before, after := takenOver(t, clock, keys, s, firstRequest, answer, false)
	release()

	assert.Equal(t, before.ID, after.ID, "the row keeps its id for the key's life")
	assert.Equal(t, 2, before.Generation, "the takeover raised the generation")
}

func TestAStaleRequestsCompletionDoesNotWriteOverANewerGenerationsAnswer(t *testing.T) {
	clock, keys, s := setup(t)

	release, _, after := takenOver(t, clock, keys, s, firstRequest, answer, true)
	repeatWhileRunning, err := keys.Run(t.Context(), s, firstRequest, answers(answer))
	second := release()
	repeat, repeatErr := keys.Run(t.Context(), s, firstRequest, answers(answer))

	assert.Nil(t, after.CompletedAt, "the stale completion changed nothing")
	require.ErrorIs(t, err, idempotencykeys.ErrInUse)
	assert.Equal(t, idempotencykeys.Outcome{}, repeatWhileRunning)
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, second)
	require.NoError(t, repeatErr)
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer, Replayed: true}, repeat, "the newer generation's answer stands")
}

func TestAStaleRequestsAbandonDoesNotDeleteANewerGenerationsRow(t *testing.T) {
	clock, keys, s := setup(t)

	release, before, after := takenOver(t, clock, keys, s, firstRequest, answer, false)
	release()

	assert.Equal(t, before.ID, after.ID, "the row the stale request abandoned is the newer one's, and it stays")
	assert.Equal(t, 2, after.Generation)
}
