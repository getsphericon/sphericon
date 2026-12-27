package whatsapp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func TestPhoneNumber(t *testing.T) {
	api, received := graphAPI(t, ok(`{
	  "id": "106540352242922", "display_phone_number": "+1 555-010-0100", "status": "CONNECTED", "throughput": {"level": "STANDARD"},
	  "whatsapp_business_manager_messaging_limit": "TIER_250"}`))

	number, err := api.PhoneNumber(t.Context(), "token-1", "106540352242922")

	require.NoError(t, err)
	assert.Equal(t, whatsapp.PhoneNumber{
		ID: "106540352242922", DisplayPhoneNumber: "+1 555-010-0100", Status: whatsapp.NumberConnected,
		ThroughputLevel: "STANDARD", MessagingLimit: whatsapp.MessagingLimit250,
	}, number)
	assert.Equal(t, []request{{
		Method: "GET", Path: "/v27.0/106540352242922",
		Query: "fields=display_phone_number%2Cstatus%2Cthroughput%2Cwhatsapp_business_manager_messaging_limit", Authorization: "Bearer token-1",
	}}, *received)
}

func TestMessagingLimitRecipients(t *testing.T) {
	cases := map[whatsapp.MessagingLimit]struct {
		recipients int
		known      bool
	}{
		"TIER_50": {50, true}, "TIER_250": {250, true}, "TIER_1K": {1000, true}, "TIER_2K": {2000, true},
		"TIER_10K": {10_000, true}, "TIER_100K": {100_000, true},
		"TIER_UNLIMITED": {0, false}, "TIER_NOT_SET": {0, false}, "": {0, false},
	}
	for limit, want := range cases {
		t.Run(string(limit), func(t *testing.T) {
			recipients, known := limit.Recipients()

			assert.Equal(t, want.recipients, recipients)
			assert.Equal(t, want.known, known)
		})
	}
}
