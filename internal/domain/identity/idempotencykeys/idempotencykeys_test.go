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

func setup(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock, *idempotencykeys.Module, *ent.Scoped) {
	t.Helper()
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	return env, clock, testhelper.Module[*idempotencykeys.Module](env), env.DB.Scoped(fixtures.AcmeID)
}

// The answers of the requests below: the first request of a key gives answer, and the request of
// another body, which a key of its own runs, gives otherAnswer, so an outcome shows which one ran.
var (
	answer      = idempotencykeys.Answer{Status: 201, Headers: map[string][]string{"Location": {"/api/v1/contacts/7"}}, Body: []byte(`{"id":"7"}`)}
	otherAnswer = idempotencykeys.Answer{Status: 201, Headers: map[string][]string{"Location": {"/api/v1/contacts/8"}}, Body: []byte(`{"id":"8"}`)}
)

// answers is a request that answers a and asks for it to be kept.
func answers(a idempotencykeys.Answer) func(context.Context) (idempotencykeys.Answer, bool) {
	return func(context.Context) (idempotencykeys.Answer, bool) { return a, true }
}

func TestTheFirstRequestOfAKeyRunsAndItsRepeatGetsTheStoredAnswer(t *testing.T) {
	_, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}

	first, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)
	repeat, err := keys.Run(t.Context(), s, req, answers(otherAnswer))
	require.NoError(t, err)

	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, first, "the first request runs and answers")
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer, Replayed: true}, repeat, "the repeat gets the stored answer and runs nothing")
}

func TestARepeatWithAnotherRequestIsRefusedWithItsCodeOnceTheFirstHasFinished(t *testing.T) {
	_, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}
	_, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)

	other, err := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another"}, answers(otherAnswer))

	require.ErrorIs(t, err, idempotencykeys.ErrReused)
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	assert.Equal(t, validation.CodeIdempotencyKeyReused, refusal.Code())
	assert.Equal(t, validation.KindUnprocessable, refusal.Kind())
	assert.Equal(t, idempotencykeys.Outcome{}, other, "the other request did not run")
}

// While the first request runs, a repeat of it is a conflict, and a request that is not the same is
// refused as it is once the first has finished.
func TestARepeatWhileTheFirstRequestRunsIsRefused(t *testing.T) {
	_, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}
	var same, other error

	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		_, same = keys.Run(ctx, s, req, answers(otherAnswer))
		_, other = keys.Run(ctx, s, idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another"}, answers(otherAnswer))
		return answer, true
	})

	require.NoError(t, err)
	require.ErrorIs(t, same, idempotencykeys.ErrInUse)
	refusal, ok := errors.AsType[*validation.RefusalError](same)
	require.True(t, ok)
	assert.Equal(t, validation.CodeIdempotencyKeyInUse, refusal.Code())
	assert.Equal(t, validation.KindConflict, refusal.Kind())
	require.ErrorIs(t, other, idempotencykeys.ErrReused)
}

func TestTwoTokensUseTheSameKeyIndependently(t *testing.T) {
	_, _, keys, s := setup(t)
	a := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "shared", Hash: "h1"}
	b := idempotencykeys.Request{TokenID: fixtures.ContractTokenID, Key: "shared", Hash: "h2"}

	_, err := keys.Run(t.Context(), s, a, answers(answer))
	require.NoError(t, err)
	second, err := keys.Run(t.Context(), s, b, answers(otherAnswer))

	require.NoError(t, err, "the other token's key is its own, whatever the first asked for")
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, second, "it runs its own request")
}

func TestAKeyOlderThan24HoursIsForgotten(t *testing.T) {
	_, clock, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}
	_, err := keys.Run(t.Context(), s, req, answers(answer))
	require.NoError(t, err)

	clock.Advance(idempotencykeys.Lifetime - time.Minute)
	kept, err := keys.Run(t.Context(), s, req, answers(otherAnswer))
	require.NoError(t, err)
	clock.Advance(time.Minute)
	another := idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another request"}
	forgotten, err := keys.Run(t.Context(), s, another, answers(otherAnswer))

	require.NoError(t, err, "forgotten: the key is free for another request")
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer, Replayed: true}, kept, "still kept just short of 24 hours")
	assert.Equal(t, idempotencykeys.Outcome{Answer: otherAnswer}, forgotten, "and the request is a first one again")
}

func TestAClaimWhoseRequestIsGoneFreesItself(t *testing.T) {
	_, clock, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}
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
	_, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}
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
	_, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "k1", Hash: "h1"}

	assert.Panics(t, func() {
		_, err := keys.Run(t.Context(), s, req, func(context.Context) (idempotencykeys.Answer, bool) { panic("boom") })
		assert.NoError(t, err)
	})
	retry, err := keys.Run(t.Context(), s, req, answers(answer))

	require.NoError(t, err)
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, retry, "the retry runs the request")
}

func TestAnEmptyOrTooLongKeyIsRefusedAndTheLongestKeyIsTaken(t *testing.T) {
	_, _, keys, s := setup(t)

	_, empty := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "", Hash: "h"}, answers(answer))
	_, long := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: strings.Repeat("k", 256), Hash: "h"}, answers(answer))
	longest, err := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: strings.Repeat("k", 255), Hash: "h"}, answers(answer))

	require.ErrorIs(t, empty, validation.ErrTooShort)
	require.ErrorIs(t, long, validation.ErrTooLong)
	require.NoError(t, err)
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, longest)
}

func TestPruneDeletesTheKeysPastTheirLifetime(t *testing.T) {
	_, clock, keys, s := setup(t)
	ctx := t.Context()
	for _, k := range []string{"old1", "old2"} {
		_, err := keys.Run(ctx, s, idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: k, Hash: "h"}, answers(answer))
		require.NoError(t, err)
	}
	clock.Advance(idempotencykeys.Lifetime + time.Hour)
	_, err := keys.Run(ctx, s, idempotencykeys.Request{TokenID: fixtures.ProductionTokenID, Key: "fresh", Hash: "h"}, answers(answer))
	require.NoError(t, err)

	_, err = keys.Prune(ctx)
	require.NoError(t, err)
	left, err := s.IdempotencyKey().Query().Where(idempotencykey.APITokenID(fixtures.ProductionTokenID)).Select(idempotencykey.FieldKey).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"fresh"}, left, "the two old keys went and the fresh one stays")
}
