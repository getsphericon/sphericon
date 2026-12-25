package inboundfacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

func valid[T any](*T) {}

func TestABuilderKeepsTheNormalFormOfEachFact(t *testing.T) {
	var b inboundfacts.Builder

	require.NoError(t, b.Notice(bounce(func(n *inboundfacts.DeliveryNotice) { n.Destination = "Ann@Example.com" })))
	require.NoError(t, b.Message(written(func(m *inboundfacts.InboundMessage) { m.Destination = " 4242 " })))
	require.NoError(t, b.Reachability(changed(func(c *inboundfacts.ReachabilityChange) { c.Destination = " 4242 " })))

	assert.Equal(t, inboundfacts.Result{
		Notices:             []inboundfacts.DeliveryNotice{bounce(valid)},
		InboundMessages:     []inboundfacts.InboundMessage{written(valid)},
		ReachabilityChanges: []inboundfacts.ReachabilityChange{changed(valid)},
	}, b.Result())
}

// A fact the adapter got wrong is the adapter's fault, told by the fact's place in the request, and
// is not among the facts.
func TestABuilderRefusesAnInvalidFactByItsPlace(t *testing.T) {
	tests := map[string]func(*inboundfacts.Builder) error{
		"a Delivery notice": func(b *inboundfacts.Builder) error {
			return b.Notice(bounce(func(n *inboundfacts.DeliveryNotice) { n.ID = "" }))
		},
		"an Inbound message": func(b *inboundfacts.Builder) error {
			return b.Message(written(func(m *inboundfacts.InboundMessage) { m.ID = "" }))
		},
		"a Reachability change": func(b *inboundfacts.Builder) error {
			return b.Reachability(changed(func(c *inboundfacts.ReachabilityChange) { c.ID = "" }))
		},
	}
	for name, add := range tests {
		t.Run(name, func(t *testing.T) {
			var b inboundfacts.Builder
			require.NoError(t, b.Notice(bounce(valid)))

			err := add(&b)

			require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
			require.ErrorContains(t, err, "fact 1: id must be")
			assert.Equal(t, inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{bounce(valid)}}, b.Result())
		})
	}
}

func TestABuilderCountsFactsOfEveryKindTogether(t *testing.T) {
	var b inboundfacts.Builder
	for range inboundfacts.MaxFacts / 2 {
		require.NoError(t, b.Notice(bounce(valid)))
		require.NoError(t, b.Message(written(valid)))
	}

	err := b.Reachability(changed(valid))

	require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
	require.ErrorContains(t, err, "more than 5000 facts")
}

func TestAResultIsEmptyOnlyWithoutAFactOfAnyKind(t *testing.T) {
	tests := []struct {
		name   string
		result inboundfacts.Result
		want   bool
	}{
		{"nothing", inboundfacts.Result{}, true},
		{"an answer and an action alone", inboundfacts.Result{Action: &inboundfacts.Action{Kind: inboundfacts.ActionConfirm}, Answer: &inboundfacts.Answer{StatusCode: 200}}, true},
		{"a Delivery notice", inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{bounce(valid)}}, false},
		{"an Inbound message", inboundfacts.Result{InboundMessages: []inboundfacts.InboundMessage{written(valid)}}, false},
		{"a Reachability change", inboundfacts.Result{ReachabilityChanges: []inboundfacts.ReachabilityChange{changed(valid)}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.result.Empty())
		})
	}
}
