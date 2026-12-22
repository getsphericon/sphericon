package jobs_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The senders of these tests are the generated DefaultFromSenderMock: it answers a From, which the
// verified-domain gate reads before every send. A test that asks what was sent reads a mailbox, which
// the mock's SendFunc fills: the mock's own recorded calls are not read (rule 11).

// acmeFrom is a default From on the fixtures' verified Sending domain, so sends without an explicit
// From pass the verified-domain gate.
func acmeFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

// acceptingSender accepts every message and keeps none.
func acceptingSender() *DefaultFromSenderMock {
	return &DefaultFromSenderMock{
		DefaultFromFunc: acmeFrom,
		SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
			return messaging.Receipt{}, nil
		},
	}
}

// erroringSender fails every send, to exercise the delivery-failure path.
func erroringSender() *DefaultFromSenderMock {
	return &DefaultFromSenderMock{
		DefaultFromFunc: acmeFrom,
		SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
			return messaging.Receipt{}, errors.New("smtp unavailable")
		},
	}
}

// mailbox keeps every message its sender was asked to send, in order, and answers each with err.
type mailbox struct {
	sender *DefaultFromSenderMock
	// err answers every send; a test that fixes the provider clears it.
	err error

	mu   sync.Mutex
	msgs []messaging.EmailMessage
}

// newMailbox is a mailbox whose sender accepts every message.
func newMailbox() *mailbox {
	box := &mailbox{}
	box.sender = &DefaultFromSenderMock{
		DefaultFromFunc: acmeFrom,
		SendFunc: func(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
			box.mu.Lock()
			defer box.mu.Unlock()
			box.msgs = append(box.msgs, msg)
			return messaging.Receipt{}, box.err
		},
	}
	return box
}

// refusingMailbox is a mailbox whose sender answers every send with err.
func refusingMailbox(err error) *mailbox {
	box := newMailbox()
	box.err = err
	return box
}

// takenOverMailbox is a mailbox whose sender fails every send after another attempt took over the claim
// for an hour of now, as an attempt that outlived its lease finds: its failure cannot release a claim
// that is no longer its own.
func takenOverMailbox(env *testhelper.TestEnv, now func() time.Time) *mailbox {
	box := refusingMailbox(errors.New("smtp unavailable"))
	send := box.sender.SendFunc
	box.sender.SendFunc = func(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
		// test writes: another attempt taking over the claim while this send is in flight is the race under test.
		env.Unscoped.OutboundMessage.Update().
			Where(outboundmessage.Destination(msg.To), outboundmessage.DeliveryStateEQ(deliverystate.Pending)).
			AddAttempt(1).SetLeaseEndsAt(now().Add(time.Hour)).ExecX(ctx)
		return send(ctx, msg)
	}
	return box
}

// sent is every message the sender was asked to send, in order.
func (b *mailbox) sent() []messaging.EmailMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]messaging.EmailMessage(nil), b.msgs...)
}

// asked is how many sends the sender was asked for.
func (b *mailbox) asked() int { return len(b.sent()) }

// recipients is the address of every message sent, in order.
func (b *mailbox) recipients() []string {
	return lo.Map(b.sent(), func(m messaging.EmailMessage, _ int) string { return m.To })
}
