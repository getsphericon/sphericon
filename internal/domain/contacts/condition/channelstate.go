package condition

import (
	"fmt"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/conditionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// channelStateLeaf tests the Contact's Channel state on channel (ADR 0213), as Send eligibility
// reads it for a Broadcast: whether it is one of states, or, negated, none of them.
type channelStateLeaf struct {
	channel channels.Channel
	states  []eligibility.State
	negated bool
}

// decodeChannelState reads a `channelState` leaf: the Channel, is or isNot, and at least one of the
// contract's Channel states.
func decodeChannelState(e entry) (node, error) {
	channel, err := stateChannelOf(e.Channel)
	if err != nil {
		return nil, err
	}
	op, ok := closedset.Parse(e.Operator, conditiontree.ChannelStateOperators)
	if !ok {
		return nil, fmt.Errorf("a channel state is compared by one of %v, not %q", conditiontree.ChannelStateOperators, e.Operator)
	}
	if err := validation.MinItems(fieldname.States, len(e.States), conditionbounds.ChannelStatesMinItems); err != nil {
		return nil, err
	}
	states := make([]eligibility.State, 0, len(e.States))
	for _, st := range e.States {
		state, err := eligibilityStateOf(st)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return channelStateLeaf{channel: channel, states: states, negated: op == conditiontree.IsNot}, nil
}

// eligibilityStateOf is the Send eligibility state the contract's channel state names.
func eligibilityStateOf(st conditiontree.ChannelState) (eligibility.State, error) {
	switch st {
	case conditiontree.ChannelStateNone:
		return eligibility.StateNone, nil
	case conditiontree.ChannelStateMayReceive:
		return eligibility.StateMayReceive, nil
	case conditiontree.ChannelStateNeedsConfirmation:
		return eligibility.StateNeedsConfirmation, nil
	case conditiontree.ChannelStateNotVerified:
		return eligibility.StateNotVerified, nil
	case conditiontree.ChannelStateOptedOut:
		return eligibility.StateOptedOut, nil
	case conditiontree.ChannelStateSuppressed:
		return eligibility.StateSuppressed, nil
	}
	return "", fmt.Errorf("unknown channel state %q", st)
}

// stateChannelOf is the Channel a channelState leaf names, or a refusal of one outside the contract.
func stateChannelOf(raw string) (channels.Channel, error) {
	c, _ := closedset.Parse(raw, conditiontree.StateChannels)
	switch c {
	case conditiontree.StateEmail:
		return channels.Email, nil
	case conditiontree.StateSms:
		return channels.SMS, nil
	case conditiontree.StateTelegram:
		return channels.Telegram, nil
	case conditiontree.StateWhatsapp:
		return channels.WhatsApp, nil
	}
	return "", fmt.Errorf("unknown channel state channel %q", raw)
}

// contact is the leaf as a predicate, read live through Send eligibility's one expression of the
// state. It is never NULL, so isNot keeps exactly the Contacts is leaves out.
func (l channelStateLeaf) contact() predicate.Contact {
	p := eligibility.StateIn(l.channel, l.states...)
	if l.negated {
		return contact.Not(p)
	}
	return p
}
