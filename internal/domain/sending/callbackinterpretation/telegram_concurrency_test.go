package callbackinterpretation_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSimultaneousTelegramSTOPCallbacksConsumeOneObservation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	scope := env.DB.Scoped(fixtures.AcmeID)
	entered, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	var first sync.Once
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.TelegramStopObserved)
			return ok
		},
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			first.Do(func() { close(entered); <-release })
			return nil
		},
	})
	bot, err := scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeTelegramID)
	require.NoError(t, err)
	u := testhelper.Module[*callbackinterpretation.Module](env)
	in := callbackinterpretation.InterpretInput{Integration: bot, Adapter: inboundadapter.Adapter("telegram"), Result: inboundfacts.Result{
		InboundMessages: []inboundfacts.InboundMessage{{ID: "1", Channel: "telegram", Destination: fixtures.BindingLiamDestination, Text: "/stop"}},
	}}
	done := make(chan error, 1)
	go func() { done <- u.Interpret(t.Context(), scope, in) }()
	testhelper.Receive(t, entered, "the first observation holds its receipt and consent change")
	results := env.QueueBehind(t, unblock, testhelper.Writer{Name: "duplicate", Run: func() error {
		return u.Interpret(t.Context(), scope, in)
	}})
	committed := testhelper.Receive(t, done, "first callback commits")
	require.NoError(t, committed)
	require.NoError(t, results["duplicate"])
	stopped, err := unsubscribes.New(env.Bus).Get(t.Context(), scope, unsubscribes.Key{Channel: channels.Telegram, Destination: fixtures.BindingLiamDestination, Source: sendingsource.Everything()})
	require.NoError(t, err)
	require.NotNil(t, stopped)
	transition, err := scope.Event().Query().Where(event.Action(systemevent.TelegramUnsubscribed), event.ContactID(fixtures.ContactLiamID)).Only(t.Context())
	require.NoError(t, err, "one transition")
	assert.Equal(t, systemevent.TelegramUnsubscribed, transition.Action)
}
