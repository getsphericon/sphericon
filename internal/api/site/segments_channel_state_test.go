package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// previewVantage previews, in Vantage, a Condition of one leaf, for a test that may expect the
// refusal.
func previewVantage(t *testing.T, c *siteapi.Client, leaf string) (*siteapi.SitePreviewSegmentResult, error) {
	t.Helper()
	def := `{"kind":"group","combinator":"and","entries":[` + leaf + `]}`
	return c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VantageID)})
}

// countVantage is the count of the Vantage Contacts a channelState leaf selects.
func countVantage(t *testing.T, c *siteapi.Client, leaf string) int32 {
	t.Helper()
	res, err := previewVantage(t, c, leaf)
	require.NoError(t, err)
	return res.Count
}

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): reachable everywhere,
// suppressed everywhere, opted out of everything everywhere, opted out of Broadcasts by email and on
// Telegram (no phone), opted out of one Automation alone by email and on Telegram (no phone), and an
// unconfirmed address and phone (no chat). A leaf counts the Contacts in its states on its Channel.
func TestASegmentCountsTheContactsInEachChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	counts := map[string]int32{
		"email may_receive":           countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["may_receive"]}`),
		"email needs_confirmation":    countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["needs_confirmation"]}`),
		"email opted_out":             countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["opted_out"]}`),
		"email suppressed":            countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["suppressed"]}`),
		"email none":                  countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["none"]}`),
		"sms may_receive":             countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"is","states":["may_receive"]}`),
		"sms needs_confirmation":      countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"is","states":["needs_confirmation"]}`),
		"sms opted_out":               countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"is","states":["opted_out"]}`),
		"sms suppressed":              countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"is","states":["suppressed"]}`),
		"sms none":                    countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"is","states":["none"]}`),
		"telegram may_receive":        countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"is","states":["may_receive"]}`),
		"telegram needs_confirmation": countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"is","states":["needs_confirmation"]}`),
		"telegram opted_out":          countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"is","states":["opted_out"]}`),
		"telegram suppressed":         countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"is","states":["suppressed"]}`),
		"telegram none":               countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"is","states":["none"]}`),
	}

	assert.Equal(t, map[string]int32{
		"email may_receive":           2, // reachable, opted out of one Automation alone
		"email needs_confirmation":    1,
		"email opted_out":             2, // of everything, of Broadcasts
		"email suppressed":            1,
		"email none":                  0,
		"sms may_receive":             1,
		"sms needs_confirmation":      1,
		"sms opted_out":               1,
		"sms suppressed":              1,
		"sms none":                    2,
		"telegram may_receive":        2,
		"telegram needs_confirmation": 0, // a chat is the opt-in
		"telegram opted_out":          2,
		"telegram suppressed":         1,
		"telegram none":               1,
	}, counts)
}

// is and isNot take several states, and split every Contact between them.
func TestAChannelStateTestTakesSeveralStatesAndItsNegation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	blocked := countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"is","states":["opted_out","suppressed"]}`)
	notBlocked := countVantage(t, c, `{"kind":"channelState","channel":"email","operator":"isNot","states":["opted_out","suppressed"]}`)
	untextable := countVantage(t, c, `{"kind":"channelState","channel":"sms","operator":"isNot","states":["none","may_receive"]}`)
	unreachable := countVantage(t, c, `{"kind":"channelState","channel":"telegram","operator":"isNot","states":["may_receive"]}`)

	assert.Equal(t, int32(3), blocked)
	assert.Equal(t, int32(3), notBlocked, "the reachable, the Automation-only opted out and the unconfirmed")
	assert.Equal(t, int32(3), untextable, "the unconfirmed, the opted out and the suppressed phone")
	assert.Equal(t, int32(4), unreachable, "the suppressed, the two opted out and the one with no chat")
}

// refusedVantage previews, in Vantage, a Condition that holds the leaf, sent as written past the
// generated client, and returns the refusal.
func refusedVantage(t *testing.T, env *testhelper.TestEnv, leaf string) error {
	t.Helper()
	edited := env.SiteActorVia(t, fixtures.VantageOwnerVeraEmail, testhelper.EditBody(func(body map[string]any) {
		body["condition"] = testhelper.NestedCondition(t, leaf)
	}))
	_, err := previewVantage(t, edited, `{"kind":"tag","name":"vip","operator":"has"}`)
	return err
}

// A leaf names at least one of the contract's states, on one of its Channels.
func TestAChannelStateTestRefusesWhatTheContractDoesNotHold(t *testing.T) {
	env := testhelper.Setup(t)

	noState := refusedVantage(t, env, `{"kind":"channelState","channel":"email","operator":"is","states":[]}`)
	unknownState := refusedVantage(t, env, `{"kind":"channelState","channel":"email","operator":"is","states":["reachable"]}`)
	unknownChannel := refusedVantage(t, env, `{"kind":"channelState","channel":"push","operator":"is","states":["none"]}`)

	testhelper.SiteRefusal(t, noState, http.StatusBadRequest)
	testhelper.SiteRefusal(t, unknownState, http.StatusBadRequest)
	testhelper.SiteRefusal(t, unknownChannel, http.StatusBadRequest)
}

// The `sms` and `telegram` leaves are gone from the grammar: a tree that holds one is refused.
func TestASegmentRefusesTheRemovedSmsAndTelegramLeaves(t *testing.T) {
	env := testhelper.Setup(t)

	sms := refusedVantage(t, env, `{"kind":"sms","operator":"has"}`)
	telegram := refusedVantage(t, env, `{"kind":"telegram","operator":"has"}`)

	testhelper.SiteRefusal(t, sms, http.StatusBadRequest)
	testhelper.SiteRefusal(t, telegram, http.StatusBadRequest)
}
