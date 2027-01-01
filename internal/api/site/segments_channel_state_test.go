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
		channel, operator, states string
		count                     int32
	}{
		"email may_receive":           {"email", "is", `"may_receive"`, 2}, // reachable, opted out of one Automation alone
		"email needs_confirmation":    {"email", "is", `"needs_confirmation"`, 0},
		"email not_verified":          {"email", "is", `"not_verified"`, 1},
		"email opted_out":             {"email", "is", `"opted_out"`, 2}, // of everything, of Broadcasts
		"email suppressed":            {"email", "is", `"suppressed"`, 1},
		"email none":                  {"email", "is", `"none"`, 0},
		"sms may_receive":             {"sms", "is", `"may_receive"`, 1},
		"sms needs_confirmation":      {"sms", "is", `"needs_confirmation"`, 1},
		"sms opted_out":               {"sms", "is", `"opted_out"`, 1},
		"sms suppressed":              {"sms", "is", `"suppressed"`, 1},
		"sms none":                    {"sms", "is", `"none"`, 2},
		"telegram may_receive":        {"telegram", "is", `"may_receive"`, 2},
		"telegram needs_confirmation": {"telegram", "is", `"needs_confirmation"`, 0}, // a chat is the opt-in
		"telegram opted_out":          {"telegram", "is", `"opted_out"`, 2},
		"telegram suppressed":         {"telegram", "is", `"suppressed"`, 1},
		"telegram none":               {"telegram", "is", `"none"`, 1},

		"email in one of two states": {"email", "is", `"opted_out","suppressed"`, 3},
		"email in neither of them":   {"email", "isNot", `"opted_out","suppressed"`, 3}, // the reachable, the Automation-only opted out and the unconfirmed
		"sms in neither of two":      {"sms", "isNot", `"none","may_receive"`, 3},       // the unconfirmed, the opted out and the suppressed phone
		"telegram not in a state":    {"telegram", "isNot", `"may_receive"`, 4},         // the suppressed, the two opted out and the one with no chat
	} {
		t.Run(name, func(t *testing.T) {
			form := previewForm(t, `{"kind":"channelState","channel":"`+tc.channel+`","operator":"`+tc.operator+`","states":[`+tc.states+`]}`)

			preview, err := vera.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}
