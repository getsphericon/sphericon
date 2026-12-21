package callbackinterpretation_test

import (
	"context"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestCallbacksThatArriveDuringErasureSeeAnUnknownDestination(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.AcmeID)
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsErase))
	email := env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeDefaultID)
	sms := env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSmsID)
	u := testhelper.Module[*callbackinterpretation.Module](env)
	entered, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, e events.DomainEvent) bool {
			_, ok := e.(*contactevents.ContactErased)
			return ok
		},
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			close(entered)
			<-release
			return nil
		},
	})
	done := make(chan error, 1)
	go func() {
		// test writes: the Contact erasure is the operation under test: callbacks arriving during it must see an unknown destination
		done <- client.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactId: testhelper.EID[externalapi.EntityId](fixtures.ContactTexterID)})
	}()
	testhelper.Receive(t, entered, "the Contact has been erased in the open transaction")

	results := env.QueueBehind(t, unblock, testhelper.Writer{Name: "delivery", Run: func() error {
		return u.Interpret(ctx, scope, callbackinterpretation.InterpretInput{Integration: email, Result: inboundfacts.Result{
			Notices: []inboundfacts.DeliveryNotice{{Channel: "email", Kind: inboundfacts.Delivery, Destination: fixtures.ContactTexterEmail, ID: "delivery"}},
		}})
	}}, testhelper.Writer{Name: "reply", Run: func() error {
		return u.Interpret(ctx, scope, callbackinterpretation.InterpretInput{Integration: sms, Result: inboundfacts.Result{
			InboundMessages: []inboundfacts.InboundMessage{{Channel: "sms", Destination: fixtures.ContactTexterPhone, ID: "reply", Text: "Hello"}},
		}})
	}})
	erased := testhelper.Receive(t, done, "Erasure commits")
	require.NoError(t, erased)
	require.NoError(t, results["delivery"])
	require.NoError(t, results["reply"])
	got := testhelper.Queued[*sendingevents.MessageDelivery](t, env, systemevent.MessageDelivered)
	addresses := lo.Map(got, func(e *sendingevents.MessageDelivery, _ int) string { return e.Email })
	require.Equal(t, []string{fixtures.ContactTexterEmail}, addresses)
	assert.Zero(t, got[0].ContactID)
	replies := env.QueuedEvents(t, systemevent.SmsReceived)
	assert.Empty(t, replies)
}
