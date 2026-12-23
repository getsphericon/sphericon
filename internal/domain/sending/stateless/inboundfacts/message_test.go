package inboundfacts_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// written is a valid Inbound message with change applied.
func written(change func(*inboundfacts.InboundMessage)) inboundfacts.InboundMessage {
	m := inboundfacts.InboundMessage{ID: "upd-1", Channel: "telegram", Destination: "4242", Text: "hello"}
	change(&m)
	return m
}

// changed is a valid Reachability change with change applied.
func changed(change func(*inboundfacts.ReachabilityChange)) inboundfacts.ReachabilityChange {
	c := inboundfacts.ReachabilityChange{ID: "upd-1", Destination: "4242", Reason: inboundfacts.Blocked}
	change(&c)
	return c
}

func TestAnInboundMessageKeepsWhatThePersonWroteAndTrimsWhereItCameFrom(t *testing.T) {
	occurred := time.Date(2026, 11, 1, 12, 0, 0, 0, time.FixedZone("CET", 3600))

	got, err := inboundfacts.NormalizeMessage(inboundfacts.InboundMessage{
		ID: "upd-1", Channel: "sms", Destination: " +15550100 ", Country: "US", ChatID: "7", MessageID: "m-1", CallbackID: "c-1",
		Text: " STOP \n", Payload: " p ", OccurredAt: occurred,
	})

	require.NoError(t, err)
	assert.Equal(t, inboundfacts.InboundMessage{
		ID: "upd-1", Channel: "sms", Destination: "+15550100", Country: "US", ChatID: "7", MessageID: "m-1", CallbackID: "c-1",
		Text: " STOP \n", Payload: " p ", OccurredAt: time.Date(2026, 11, 1, 11, 0, 0, 0, time.UTC),
	}, got)
}

// A person's text over the limit is cut and not refused: a refusal would have the provider redeliver
// it forever.
func TestAPersonsLongTextIsCutByCharacters(t *testing.T) {
	got, err := inboundfacts.NormalizeMessage(written(func(m *inboundfacts.InboundMessage) {
		m.Text, m.Payload = strings.Repeat("é", 4096)+"!", strings.Repeat("é", 1024)+"!"
	}))

	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("é", 4096), got.Text)
	assert.Equal(t, strings.Repeat("é", 1024), got.Payload)
}

func TestAnInboundMessageAtItsBoundsIsTaken(t *testing.T) {
	longest := strings.Repeat("x", 255)
	m := inboundfacts.InboundMessage{
		ID: longest, Channel: "whatsapp", Destination: strings.Repeat("d", 254),
		Country: longest, ChatID: longest, MessageID: longest, CallbackID: longest,
	}

	got, err := inboundfacts.NormalizeMessage(m)

	require.NoError(t, err)
	assert.Equal(t, m, got)
}

func TestAnInboundMessageThatIsNotOneIsRefusedByWhatIsWrong(t *testing.T) {
	long := strings.Repeat("x", 256)
	tests := map[string]struct {
		message inboundfacts.InboundMessage
		names   string
	}{
		"no id":                         {written(func(m *inboundfacts.InboundMessage) { m.ID = "" }), "id must be"},
		"no Channel":                    {written(func(m *inboundfacts.InboundMessage) { m.Channel = "" }), `channel ""`},
		"a Channel nobody has":          {written(func(m *inboundfacts.InboundMessage) { m.Channel = "pigeon" }), `channel "pigeon"`},
		"nobody it came from":           {written(func(m *inboundfacts.InboundMessage) { m.Destination = " " }), "destination must be"},
		"a Destination over its bound":  {written(func(m *inboundfacts.InboundMessage) { m.Destination = strings.Repeat("d", 255) }), "destination must be"},
		"a Destination that is no text": {written(func(m *inboundfacts.InboundMessage) { m.Destination = notUTF8 }), "destination must be"},
		"a country over its bound":      {written(func(m *inboundfacts.InboundMessage) { m.Country = long }), "country must be"},
		"a chat over its bound":         {written(func(m *inboundfacts.InboundMessage) { m.ChatID = long }), "chat_id must be"},
		"a message id over its bound":   {written(func(m *inboundfacts.InboundMessage) { m.MessageID = long }), "message_id must be"},
		"a callback over its bound":     {written(func(m *inboundfacts.InboundMessage) { m.CallbackID = long }), "callback_id must be"},
		"a text that is no text":        {written(func(m *inboundfacts.InboundMessage) { m.Text = notUTF8 }), "text is not valid"},
		"a payload that is no text":     {written(func(m *inboundfacts.InboundMessage) { m.Payload = notUTF8 }), "payload is not valid"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := inboundfacts.NormalizeMessage(tt.message)
			require.ErrorContains(t, err, tt.names)
			assert.Zero(t, got)
		})
	}
}

func TestAReachabilityChangeHasAReasonExactlyWhenItEndsReach(t *testing.T) {
	occurred := time.Date(2026, 11, 1, 12, 0, 0, 0, time.FixedZone("CET", 3600))
	tests := map[string]struct {
		reachable bool
		reason    inboundfacts.Unreachability
	}{
		"reachable again":     {true, ""},
		"the bot is blocked":  {false, inboundfacts.Blocked},
		"the account is gone": {false, inboundfacts.Deactivated},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := inboundfacts.NormalizeReachability(inboundfacts.ReachabilityChange{
				ID: "upd-1", Destination: " 4242 ", Reachable: tt.reachable, Reason: tt.reason, OccurredAt: occurred,
			})
			require.NoError(t, err)
			assert.Equal(t, inboundfacts.ReachabilityChange{
				ID: "upd-1", Destination: "4242", Reachable: tt.reachable, Reason: tt.reason,
				OccurredAt: time.Date(2026, 11, 1, 11, 0, 0, 0, time.UTC),
			}, got)
		})
	}
}

func TestAReachabilityChangeThatIsNotOneIsRefusedByWhatIsWrong(t *testing.T) {
	tests := map[string]struct {
		change inboundfacts.ReachabilityChange
		names  string
	}{
		"no id":                      {changed(func(c *inboundfacts.ReachabilityChange) { c.ID = "" }), "id must be"},
		"nobody it is about":         {changed(func(c *inboundfacts.ReachabilityChange) { c.Destination = "" }), "destination must be"},
		"reachable with a reason":    {changed(func(c *inboundfacts.ReachabilityChange) { c.Reachable = true }), "has no reason"},
		"unreachable with no reason": {changed(func(c *inboundfacts.ReachabilityChange) { c.Reason = "" }), `reason ""`},
		"a reason nobody has":        {changed(func(c *inboundfacts.ReachabilityChange) { c.Reason = "asleep" }), `reason "asleep"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := inboundfacts.NormalizeReachability(tt.change)
			require.ErrorContains(t, err, tt.names)
			assert.Zero(t, got)
		})
	}
}
