package retryable_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/retryable"
)

var errHold = errors.New("held")

func TestAMarkedErrorKeepsItsChainAndIsRecordedWhereItIsAnswered(t *testing.T) {
	ctx, seen := retryable.WithRecorder(t.Context())
	err := fmt.Errorf("send: %w", retryable.Mark(errHold))

	retryable.Note(ctx, errors.New("plain"))
	assert.False(t, seen.Load())
	retryable.Note(ctx, err)

	assert.True(t, seen.Load())
	require.ErrorIs(t, err, errHold)
	assert.True(t, retryable.Is(err))
	assert.False(t, retryable.Is(errHold))
	assert.NoError(t, retryable.Mark(nil))
}

func TestNoteWithoutARecorderDoesNothing(t *testing.T) {
	assert.NotPanics(t, func() { retryable.Note(t.Context(), retryable.Mark(errHold)) })
}
