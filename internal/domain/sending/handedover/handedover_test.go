package handedover_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

func TestHandedOverAreTheSentAndTheUnconfirmed(t *testing.T) {
	assert.Equal(t, []deliverystate.State{deliverystate.Sent, deliverystate.Unconfirmed}, handedover.States())
	assert.Equal(t, []deliverystate.State{deliverystate.Sent, deliverystate.Unconfirmed, deliverystate.Skipped},
		handedover.With(deliverystate.Skipped))
}
