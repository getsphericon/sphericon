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
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// tokenID mints an API token of the Acme Workspace and returns its id.
func tokenID(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, name string) int64 {
	t.Helper()
	got, err := testhelper.Module[*apitokens.Module](env).Mint(t.Context(), s, apitokens.Input{Name: name, Scopes: []string{"contacts:write"}})
	require.NoError(t, err)
	return got.Token.ID
}

func setup(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock, *idempotencykeys.Module, *ent.Scoped) {
	t.Helper()
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	return env, clock, testhelper.Module[*idempotencykeys.Module](env), env.DB.Scoped(fixtures.AcmeID)
}

var answer = idempotencykeys.Answer{Status: 201, Headers: map[string][]string{"Location": {"/api/v1/contacts/7"}}, Body: []byte(`{"id":"7"}`)}

// finishes is a request that answers answer and asks for it to be kept, counting how often it ran.
func finishes(ran *int) func(context.Context) (idempotencykeys.Answer, bool) {
	return func(context.Context) (idempotencykeys.Answer, bool) {
		*ran++
		return answer, true
	}
}

func TestTheFirstRequestOfAKeyRunsAndItsRepeatGetsTheStoredAnswer(t *testing.T) {
	env, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	ran := 0

	first, err := keys.Run(t.Context(), s, req, finishes(&ran))
	require.NoError(t, err)
	repeat, err := keys.Run(t.Context(), s, req, finishes(&ran))
	require.NoError(t, err)

	assert.Equal(t, idempotencykeys.Outcome{Answer: answer}, first, "the first request runs and answers")
	assert.Equal(t, idempotencykeys.Outcome{Answer: answer, Replayed: true}, repeat, "the repeat gets the stored answer")
	assert.Equal(t, 1, ran, "the repeat runs nothing")
}

func TestARepeatWithAnotherRequestIsRefusedWithItsCodeOnceTheFirstHasFinished(t *testing.T) {
	env, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	ran := 0
	_, err := keys.Run(t.Context(), s, req, finishes(&ran))
	require.NoError(t, err)

	_, err = keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another"}, finishes(&ran))

	require.ErrorIs(t, err, idempotencykeys.ErrReused)
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	assert.Equal(t, validation.CodeIdempotencyKeyReused, refusal.Code())
	assert.Equal(t, validation.KindUnprocessable, refusal.Kind())
	assert.Equal(t, 1, ran, "the other request did not run")
}

// While the first request runs, a repeat of it is a conflict, and a request that is not the same is
// refused as it is once the first has finished.
func TestARepeatWhileTheFirstRequestRunsIsRefused(t *testing.T) {
	env, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	var same, other error

	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		_, same = keys.Run(ctx, s, req, finishes(new(int)))
		_, other = keys.Run(ctx, s, idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another"}, finishes(new(int)))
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
	env, _, keys, s := setup(t)
	a := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "shared", Hash: "h1"}
	b := idempotencykeys.Request{TokenID: tokenID(t, env, s, "b"), Key: "shared", Hash: "h2"}
	ran := 0

	_, err := keys.Run(t.Context(), s, a, finishes(&ran))
	require.NoError(t, err)
	second, err := keys.Run(t.Context(), s, b, finishes(&ran))

	require.NoError(t, err, "the other token's key is its own, whatever the first asked for")
	assert.False(t, second.Replayed)
	assert.Equal(t, 2, ran)
}

func TestAKeyOlderThan24HoursIsForgotten(t *testing.T) {
	env, clock, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	ran := 0
	_, err := keys.Run(t.Context(), s, req, finishes(&ran))
	require.NoError(t, err)

	clock.Advance(idempotencykeys.Lifetime - time.Minute)
	kept, err := keys.Run(t.Context(), s, req, finishes(&ran))
	require.NoError(t, err)
	clock.Advance(time.Minute)
	another := idempotencykeys.Request{TokenID: req.TokenID, Key: "k1", Hash: "another request"}
	forgotten, err := keys.Run(t.Context(), s, another, finishes(&ran))

	require.NoError(t, err, "forgotten: the key is free for another request")
	assert.True(t, kept.Replayed, "still kept just short of 24 hours")
	assert.False(t, forgotten.Replayed, "and the request is a first one again")
	assert.Equal(t, 2, ran)
}

func TestAClaimWhoseRequestIsGoneFreesItself(t *testing.T) {
	env, clock, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	var retried idempotencykeys.Outcome
	var retryErr error

	_, err := keys.Run(t.Context(), s, req, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		clock.Advance(idempotencykeys.Lease + time.Second)
		retried, retryErr = keys.Run(ctx, s, req, finishes(new(int)))
		return answer, false
	})

	require.NoError(t, err)
	require.NoError(t, retryErr, "a retry meets no conflict once the lease has run out")
	assert.False(t, retried.Replayed, "it runs the request again")
}

func TestAnAnswerNotWorthKeepingFreesTheKey(t *testing.T) {
	env, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}
	ran := 0
	serverFault := func(context.Context) (idempotencykeys.Answer, bool) {
		ran++
		return idempotencykeys.Answer{Status: 500}, false
	}

	_, err := keys.Run(t.Context(), s, req, serverFault)
	require.NoError(t, err)
	retry, err := keys.Run(t.Context(), s, req, finishes(&ran))

	require.NoError(t, err)
	assert.False(t, retry.Replayed)
	assert.Equal(t, 2, ran, "the retry ran the request again")
}

func TestARequestThatPanicsFreesItsKey(t *testing.T) {
	env, _, keys, s := setup(t)
	req := idempotencykeys.Request{TokenID: tokenID(t, env, s, "a"), Key: "k1", Hash: "h1"}

	assert.Panics(t, func() {
		_, err := keys.Run(t.Context(), s, req, func(context.Context) (idempotencykeys.Answer, bool) { panic("boom") })
		assert.NoError(t, err)
	})
	ran := 0
	retry, err := keys.Run(t.Context(), s, req, finishes(&ran))

	require.NoError(t, err)
	assert.False(t, retry.Replayed)
	assert.Equal(t, 1, ran)
}

func TestAnEmptyBlankOrTooLongKeyIsRefused(t *testing.T) {
	env, _, keys, s := setup(t)
	id := tokenID(t, env, s, "a")
	ran := 0

	_, empty := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: id, Key: "", Hash: "h"}, finishes(&ran))
	_, blank := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: id, Key: "  ", Hash: "h"}, finishes(&ran))
	_, long := keys.Run(t.Context(), s, idempotencykeys.Request{TokenID: id, Key: strings.Repeat("k", idempotencykeys.MaxKeyLength+1), Hash: "h"}, finishes(&ran))

	require.ErrorIs(t, empty, idempotencykeys.ErrInvalidKey)
	require.ErrorIs(t, blank, idempotencykeys.ErrInvalidKey)
	require.ErrorIs(t, long, idempotencykeys.ErrInvalidKey)
	assert.Zero(t, ran)
}

func TestPruneDeletesTheKeysPastTheirLifetime(t *testing.T) {
	env, clock, keys, s := setup(t)
	ctx := t.Context()
	id := tokenID(t, env, s, "a")
	ran := 0
	for _, k := range []string{"old1", "old2"} {
		_, err := keys.Run(ctx, s, idempotencykeys.Request{TokenID: id, Key: k, Hash: "h"}, finishes(&ran))
		require.NoError(t, err)
	}
	clock.Advance(idempotencykeys.Lifetime + time.Hour)
	_, err := keys.Run(ctx, s, idempotencykeys.Request{TokenID: id, Key: "fresh", Hash: "h"}, finishes(&ran))
	require.NoError(t, err)

	_, err = keys.Prune(ctx)
	require.NoError(t, err)
	left, err := s.IdempotencyKey().Query().Where(idempotencykey.APITokenID(id)).Select(idempotencykey.FieldKey).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"fresh"}, left, "the two old keys went and the fresh one stays")
}
