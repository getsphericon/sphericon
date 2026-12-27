package whatsappcallback_test

import (
	"errors"
	"strings"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/whatsappcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

const whatsAppNumber = "1111111111"

func events(e *v1.WhatsAppEvents) *v1.VerifyCallbackResponse {
	return &v1.VerifyCallbackResponse{Result: &v1.VerifyCallbackResponse_Whatsapp{Whatsapp: e}}
}

func notice(status v1.DeliveryStatus) *v1.DeliveryNotice {
	return &v1.DeliveryNotice{
		EventId: "wamid.1:" + status.String(), MessageId: "wamid.1", Status: status, Destination: "+13125550100",
		Whatsapp: &v1.WhatsAppDeliveryDetails{BusinessPhoneNumberId: whatsAppNumber},
	}
}

func TestReadTurnsStatusesIntoNotices(t *testing.T) {
	undelivered := notice(v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED)
	undelivered.Code, undelivered.Whatsapp.Diagnostic = "132015", v1.Diagnostic_DIAGNOSTIC_TEMPLATE_UNAVAILABLE

	got, err := whatsappcallback.Read(events(&v1.WhatsAppEvents{Notices: []*v1.DeliveryNotice{
		notice(v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED), notice(v1.DeliveryStatus_DELIVERY_STATUS_READ), undelivered,
	}}))

	require.NoError(t, err)
	kinds := lo.Map(got.Notices, func(n inboundfacts.DeliveryNotice, _ int) inboundfacts.Kind { return n.Kind })
	assert.Equal(t, []inboundfacts.Kind{inboundfacts.Delivery, inboundfacts.Read, inboundfacts.Undelivered}, kinds)
	codes := lo.Map(got.Notices, func(n inboundfacts.DeliveryNotice, _ int) string { return n.ErrorCode })
	assert.Equal(t, []string{"", "", "132015"}, codes)
	refusals := lo.Map(got.Notices, func(n inboundfacts.DeliveryNotice, _ int) bool { return n.WhatsAppRefusal != "" })
	assert.Equal(t, []bool{false, false, true}, refusals)
}

func TestReadTurnsWhatAPersonSentIntoMessages(t *testing.T) {
	got, err := whatsappcallback.Read(events(&v1.WhatsAppEvents{Updates: []*v1.WhatsAppUpdate{
		{EventId: "wamid.text", Phone: "+13125550100", Kind: &v1.WhatsAppUpdate_Text{Text: "STOP"}},
		{EventId: "wamid.button", UserId: "US.1", Kind: &v1.WhatsAppUpdate_Button{Button: &v1.WhatsAppButtonReply{Text: "Stop", Payload: "Stop"}}},
		{EventId: "wamid.nobody", Kind: &v1.WhatsAppUpdate_Text{Text: "STOP"}},
	}}))

	require.NoError(t, err)
	ids := lo.Map(got.InboundMessages, func(m inboundfacts.InboundMessage, _ int) string { return m.ID })
	assert.Equal(t, []string{"wamid.text", "wamid.button"}, ids, "an update that names nobody is left out")
}

func TestReadRefusesWhatItCannotRead(t *testing.T) {
	spaced := notice(v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED)
	spaced.EventId = "two words"
	long := notice(v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED)
	long.Destination = strings.Repeat("1", 65)
	for name, reply := range map[string]*v1.VerifyCallbackResponse{
		"a status it does not know": events(&v1.WhatsAppEvents{Notices: []*v1.DeliveryNotice{notice(v1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED)}}),
		"an id with a space":        events(&v1.WhatsAppEvents{Notices: []*v1.DeliveryNotice{spaced}}),
		"a number too long":         events(&v1.WhatsAppEvents{Notices: []*v1.DeliveryNotice{long}}),
		"too many facts":            events(&v1.WhatsAppEvents{Notices: make([]*v1.DeliveryNotice, inboundfacts.MaxFacts+1)}),
		"another kind of callback":  {Result: &v1.VerifyCallbackResponse_Notices{}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := whatsappcallback.Read(reply)

			require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
		})
	}
}

// FuzzRead reads any reply an adapter can send: facts within their bounds, or a refusal of a known
// kind.
func FuzzRead(f *testing.F) {
	for _, reply := range []*v1.VerifyCallbackResponse{
		events(&v1.WhatsAppEvents{Notices: []*v1.DeliveryNotice{notice(v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED)}}),
		events(&v1.WhatsAppEvents{Updates: []*v1.WhatsAppUpdate{{EventId: "wamid.text", Phone: "+13125550100", Kind: &v1.WhatsAppUpdate_Text{Text: "START abc"}}}}),
		{Result: &v1.VerifyCallbackResponse_Challenge{Challenge: &v1.CallbackChallenge{Body: []byte("ok")}}},
	} {
		seed, err := proto.Marshal(reply)
		require.NoError(f, err)
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		reply := &v1.VerifyCallbackResponse{}
		// Bytes that are no reply leave it partly filled, which Read takes as any other.
		t.Log(proto.Unmarshal(data, reply))
		got, err := whatsappcallback.Read(reply)

		assert.True(t, err == nil || errors.Is(err, inboundfacts.ErrUnreadable), "%v", err)
		assert.True(t, err == nil || factsOf(got) == 0, "a refused reply reads as nothing")
		assert.LessOrEqual(t, factsOf(got), inboundfacts.MaxFacts)
		assert.True(t, lo.EveryBy(got.Notices, func(n inboundfacts.DeliveryNotice) bool { return n.ID != "" && n.MessageID != "" }))
		assert.True(t, lo.EveryBy(got.InboundMessages, func(m inboundfacts.InboundMessage) bool {
			return m.ID != "" && m.Destination+m.UserID != ""
		}))
	})
}

func factsOf(read inboundfacts.Result) int { return len(read.Notices) + len(read.InboundMessages) }
