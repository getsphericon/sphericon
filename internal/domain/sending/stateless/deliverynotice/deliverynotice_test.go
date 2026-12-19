package deliverynotice_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestBounceKindIsSenderForACodeThatRefusesTheSenderWhateverTheAdaptersVerdict(t *testing.T) {
	tests := []struct {
		name string
		hard bool
		code string
		want systemevent.BounceKind
	}{
		{"policy subject", true, "5.7.1", systemevent.BounceKindSender},
		{"policy subject, soft verdict", false, "4.7.0", systemevent.BounceKindSender},
		{"content subject", true, "5.6.1", systemevent.BounceKindSender},
		{"message too large", true, "5.3.4", systemevent.BounceKindSender},
		{"message too large on the mailbox", true, "5.2.3", systemevent.BounceKindSender},
		{"sender address bad", true, "5.1.7", systemevent.BounceKindSender},
		{"sender domain bad", false, "5.1.8", systemevent.BounceKindSender},
		{"unknown mailbox keeps hard", true, "5.1.1", systemevent.BounceKindHard},
		{"mailbox full keeps soft", false, "4.2.2", systemevent.BounceKindSoft},
		{"no code keeps hard", true, "", systemevent.BounceKindHard},
		{"no code keeps soft", false, "", systemevent.BounceKindSoft},
		{"not a code of three parts", true, "5.7", systemevent.BounceKindHard},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, deliverynotice.BounceKind(tt.hard, tt.code))
		})
	}
}

func TestRecipientStatusIsTheAddressAndMailboxSubjects(t *testing.T) {
	assert.True(t, deliverynotice.RecipientStatus("5.1.1"))
	assert.True(t, deliverynotice.RecipientStatus("4.2.2"))
	assert.False(t, deliverynotice.RecipientStatus("5.7.1"))
	assert.False(t, deliverynotice.RecipientStatus("4.4.7"))
	assert.False(t, deliverynotice.RecipientStatus("4.7.1"), "blocked")
	assert.False(t, deliverynotice.RecipientStatus("4.3.4"), "message too large")
	assert.False(t, deliverynotice.RecipientStatus(""))
	assert.False(t, deliverynotice.RecipientStatus("5.1"))
}

func TestActionIsTheEventOfTheNoticeKind(t *testing.T) {
	assert.Equal(t, systemevent.MessageDelivered, deliverynotice.Action(inboundfacts.Delivery))
	assert.Equal(t, systemevent.EmailDelayed, deliverynotice.Action(inboundfacts.Delay))
	assert.Equal(t, systemevent.EmailDropped, deliverynotice.Action(inboundfacts.Drop))
	assert.Equal(t, systemevent.EmailComplained, deliverynotice.Action(inboundfacts.Complaint))
	assert.Equal(t, systemevent.EmailBounced, deliverynotice.Action(inboundfacts.Bounce))
}

func TestRefusalNamesOnlyADeadNumberAndRefusedContent(t *testing.T) {
	assert.Equal(t, smsrefusal.DeadNumber, deliverynotice.Refusal(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER))
	assert.Equal(t, smsrefusal.Content, deliverynotice.Refusal(integrationv1.FailureKind_FAILURE_KIND_CONTENT))
	assert.Equal(t, smsrefusal.Refusal(""), deliverynotice.Refusal(integrationv1.FailureKind_FAILURE_KIND_UNSPECIFIED))
}

func TestSafeCodeKeepsDigitsUpToTheLimitAndDropsAnythingElse(t *testing.T) {
	assert.Equal(t, "30003", deliverynotice.SafeCode("30003"))
	assert.Equal(t, strings.Repeat("1", 32), deliverynotice.SafeCode(strings.Repeat("1", 32)))
	assert.Empty(t, deliverynotice.SafeCode(strings.Repeat("1", 33)))
	assert.Empty(t, deliverynotice.SafeCode("30003 <b>"))
	assert.Empty(t, deliverynotice.SafeCode("E3000"))
}
