package bindings_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
)

// A proven Identify hands a Visitor's Bindings over on every Channel (ADR 0179), so every Channel a
// Binding may have has the System event its hand-over records: a Channel added to the Binding's
// enum without its `<channel>.bound` in the contract would fail the hand-over of the first Visitor
// holding a Binding on it.
func TestEveryChannelOfBindingsHasItsBoundEvent(t *testing.T) {
	values := bindingchannel.Channel("").Values()
	require.NotEmpty(t, values)
	for _, ch := range values {
		_, err := bindings.BoundAction(bindingchannel.Channel(ch))
		assert.NoError(t, err, ch)
	}
}

// A Channel the contract has no bound event of hands nothing over: the hand-over fails instead of
// recording an event no Trigger knows.
func TestAChannelWithoutABoundEventIsRefused(t *testing.T) {
	_, err := bindings.BoundAction(bindingchannel.Channel("pigeon"))
	require.ErrorContains(t, err, `no bound event of channel "pigeon"`)
}
