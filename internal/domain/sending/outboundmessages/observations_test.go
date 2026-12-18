package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Measurements require a delivery reference, retain the observation time and never turn
// machine engagement or non-measurement facts into report work.
func TestObservationSelectionPreservesAnonymousMeasurementInvariants(t *testing.T) {
	rapid.Check(t, checkObservationSelection)
}

func checkObservationSelection(t *rapid.T) {
	id := rapid.Int64Min(0).Draw(t, "message")
	machine := rapid.Bool().Draw(t, "machine")
	at := time.Unix(rapid.Int64Range(0, 1<<32).Draw(t, "seconds"), 0).UTC()
	noise := rapid.StringMatching(`unrecognized_[a-z]{1,20}`).Draw(t, "unknown action")
	type sample struct {
		event     events.DomainEvent
		action    string
		humanOnly bool
	}
	cases := []sample{
		{&sendingevents.EmailEngagement{Action: systemevent.EmailOpened, OutboundMessageID: id, Machine: machine}, systemevent.EmailOpened, true},
		{&sendingevents.MessageClick{Channel: channels.Email, OutboundMessageID: id, Machine: machine}, systemevent.MessageClicked, true},
		{&sendingevents.MessageClick{Channel: channels.SMS, OutboundMessageID: id, Machine: machine}, systemevent.MessageClicked, true},
		{&sendingevents.MessageClick{Channel: channels.Telegram, OutboundMessageID: id, Machine: machine}, systemevent.MessageClicked, true},
		{&sendingevents.MessageDelivery{Action: systemevent.MessageDelivered, OutboundMessageID: id}, systemevent.MessageDelivered, false},
		{&sendingevents.MessageDelivery{Action: systemevent.EmailBounced, OutboundMessageID: id}, systemevent.EmailBounced, false},
		{&sendingevents.MessageDelivery{Action: systemevent.EmailComplained, OutboundMessageID: id}, systemevent.EmailComplained, false},
		{&contactevents.MessageUnsubscribed{OutboundMessageID: id}, contactevents.NameMessageUnsubscribed, false},
		{&sendingevents.EmailEngagement{Action: noise, OutboundMessageID: id}, "", false},
		{&sendingevents.MessageDelivery{Action: noise, OutboundMessageID: id}, "", false},
		{&sendingevents.MessageDelivery{Action: systemevent.EmailDelayed, OutboundMessageID: id}, "", false},
		{&sendingevents.MessageDelivery{Action: systemevent.EmailDropped, OutboundMessageID: id}, "", false},
		{&sendingevents.MessageDelivery{Action: systemevent.MessageDelivered, Channel: channels.SMS, OutboundMessageID: id}, "", false},
		{&sendingevents.SmsStopObserved{OutboundMessageID: id}, "", false},
	}
	selected := rapid.SampledFrom(cases).Draw(t, "event")
	got, accepted := outboundmessages.ObservationOf(events.Envelope{OccurredAt: at}, selected.event)
	want := selected.action != "" && id != 0 && (!selected.humanOnly || !machine)
	require.Equal(t, want, accepted)
	if accepted {
		assert.Equal(t, outboundmessages.Observation{MessageID: id, Action: selected.action, ObservedAt: at}, got)
	}
}
