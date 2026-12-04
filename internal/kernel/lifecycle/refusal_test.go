package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

var (
	errGone  = errors.New("gone")
	errEmpty = errors.New("empty")
)

func never(context.Context, ...any) bool { return false }

func TestAnUnlessGuardNamesTheRefusal(t *testing.T) {
	r := &row{state: draft}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).Permit(send, sent, refuse.Unless(true, errGone))

	err := m.FireCtx(t.Context(), send)

	require.ErrorIs(t, err, errGone)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.Equal(t, draft, r.state)
}

func TestTheFirstDeclaredRefusalWins(t *testing.T) {
	r := &row{state: draft}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).
		Permit(send, sent, refuse.Unless(true, errGone), refuse.Unless(true, errEmpty)).
		Permit(send, failed, refuse.Unless(true, errEmpty))

	err := m.FireCtx(t.Context(), send)

	require.ErrorIs(t, err, errGone)
	assert.NotErrorIs(t, err, errEmpty)
}

func TestAPlainGuardAloneIsABareRefusal(t *testing.T) {
	r := &row{state: draft}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).Permit(send, sent, refuse.Unless(false, errGone), never)

	err := m.FireCtx(t.Context(), send)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.NotErrorIs(t, err, errGone)
}

func TestARefusedSiblingDoesNotStopTheMoveThatTakesTheTrigger(t *testing.T) {
	r := &row{state: draft}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).
		Permit(send, failed, refuse.Unless(true, errGone)).
		Permit(send, sent, refuse.Unless(false, errEmpty))

	require.NoError(t, m.FireCtx(t.Context(), send))
	assert.Equal(t, sent, r.state)
}

func TestALostRaceIsABareRefusal(t *testing.T) {
	r := &row{state: draft, lost: true}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).Permit(send, sent, refuse.Unless(false, errGone))

	err := m.FireCtx(t.Context(), send)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.NotErrorIs(t, err, errGone)
}

func TestANamedRefusalReadsAsTheRefusal(t *testing.T) {
	r := &row{state: draft}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).Permit(send, sent, refuse.Unless(true, errGone))

	err := m.FireCtx(t.Context(), send)

	assert.EqualError(t, err, errGone.Error())
}

func TestAStateNamesTheRefusalOfATriggerItHasNoMoveFor(t *testing.T) {
	r := &row{state: sent}
	m := lifecycle.New(r.storage())
	refuse := lifecycle.Refusing(m)
	m.Configure(draft).Permit(send, sent)
	m.Configure(sent).Ignore(send, refuse.Refuse(errGone))

	can, err := m.CanFireCtx(t.Context(), send)
	require.NoError(t, err)
	fired := m.FireCtx(t.Context(), send)

	assert.False(t, can, "the trigger is refused, not ignored")
	require.ErrorIs(t, fired, errGone)
	require.ErrorIs(t, fired, lifecycle.ErrInvalidTransition)
	assert.Equal(t, sent, r.state)
}
