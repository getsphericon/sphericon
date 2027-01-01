package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// previewCountIn is how many Contacts of a Workspace a Condition of one leaf matches.
func previewCountIn(t *testing.T, c *siteapi.Client, workspace int64, leaf string) int32 {
	t.Helper()
	// test writes: the Segment preview stores nothing: every caller asserts the count it reads
	out, err := c.SiteSegmentsPreview(t.Context(), previewForm(t, leaf), siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(workspace)})
	require.NoError(t, err)
	return out.Count
}

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): reachable everywhere,
// suppressed everywhere, opted out of everything everywhere, opted out of Broadcasts by email and on
// Telegram (no phone), opted out of one Automation alone by email and on Telegram (no phone), and an
// unconfirmed address and phone (no chat). A leaf counts the Contacts in its states on its Channel;
// is and isNot take several states, and split every Contact between them.
func TestASegmentCountsTheContactsInEachChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.VantageID)}

	for name, tc := range map[string]struct {
		channel  siteapi.ChannelStateChannel
		operator siteapi.ChannelStateOperator
		states   []siteapi.ChannelState
		count    int32
	}{
		"email may_receive":           {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"may_receive"}, 2}, // reachable, opted out of one Automation alone
		"email needs_confirmation":    {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"needs_confirmation"}, 0},
		"email not_verified":          {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"not_verified"}, 1},
		"email opted_out":             {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"opted_out"}, 2}, // of everything, of Broadcasts
		"email suppressed":            {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"suppressed"}, 1},
		"email none":                  {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"none"}, 0},
		"sms may_receive":             {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"may_receive"}, 1},
		"sms needs_confirmation":      {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"needs_confirmation"}, 1},
		"sms opted_out":               {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"opted_out"}, 1},
		"sms suppressed":              {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"suppressed"}, 1},
		"sms none":                    {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"none"}, 2},
		"telegram may_receive":        {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"may_receive"}, 2},
		"telegram needs_confirmation": {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"needs_confirmation"}, 0}, // a chat is the opt-in
		"telegram opted_out":          {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"opted_out"}, 2},
		"telegram suppressed":         {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"suppressed"}, 1},
		"telegram none":               {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"none"}, 1},

		"email in one of two states": {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIs, []siteapi.ChannelState{"opted_out", "suppressed"}, 3},
		"email in neither of them":   {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOperatorIsNot, []siteapi.ChannelState{"opted_out", "suppressed"}, 3}, // the reachable, the Automation-only opted out and the unconfirmed
		"sms in neither of two":      {siteapi.ChannelStateChannelSMS, siteapi.ChannelStateOperatorIsNot, []siteapi.ChannelState{"none", "may_receive"}, 3},       // the unconfirmed, the opted out and the suppressed phone
		"telegram not in a state":    {siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateOperatorIsNot, []siteapi.ChannelState{"may_receive"}, 4},          // the suppressed, the two opted out and the one with no chat
	} {
		t.Run(name, func(t *testing.T) {
			form := previewForm(t, testhelper.JSONOf(t, &siteapi.ChannelStateLeafInput{
				Kind: siteapi.ChannelStateLeafInputKindChannelState, Channel: tc.channel, Operator: tc.operator, States: tc.states,
			}))

			preview, err := vera.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}
