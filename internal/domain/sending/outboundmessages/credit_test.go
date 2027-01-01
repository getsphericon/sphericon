package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
)

// The credit of an Order (ADR 0064) is the latest human click of a tracked message within the
// window. The clicks are fixture Events of Emporium (fixtures/events.yml), one Contact per click
// history, dated from the fixtures' load.

// clicksStep is the Emporium clicks Automation as its version 1's Step that sent the clicked
// Automation messages (fixtures/outbound_messages.yml, OutboundEmporiumAutomationClick).
var clicksStep = lastclick.AutomationSource{
	AutomationID: fixtures.AutomationEmporiumClicksID,
	VersionID:    fixtures.AutomationEmporiumClicksVersionID,
	StepID:       automationstep.MustParseID("0245f8a8-d748-5892-a036-75c8761fefa4"),
}

var emporiumSale = lastclick.BroadcastSource{BroadcastID: fixtures.BroadcastEmporiumID}

// lastClick is the credit of the Contact's clicks over the five days up to the fixtures' load.
func lastClick(t *testing.T, env *testhelper.TestEnv, contactID int64) *outboundmessages.EarnedClick {
	t.Helper()
	return lastClickIn(t, env, fixtures.EmporiumID, contactID)
}

func lastClickIn(t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64) *outboundmessages.EarnedClick {
	t.Helper()
	until := env.FixturesNow()
	credit, err := outboundmessages.NewMessages().LastClick(t.Context(), scoped.New(env.DB, workspaceID),
		outboundmessages.LastClickInput{ContactID: contactID, Since: until.Add(-5 * 24 * time.Hour), Until: until})
	require.NoError(t, err)
	return credit
}

func TestTheCreditOfABroadcastClickIsTheBroadcastItsMessageAndTheClicksTime(t *testing.T) {
	env := testhelper.Setup(t)
	click := env.Unscoped.Event.GetX(t.Context(), fixtures.EventClickerBroadcastClickID)

	credit := lastClick(t, env, fixtures.ContactClickerBroadcastID)

	require.NotNil(t, credit)
	assert.Equal(t, emporiumSale, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumBroadcastClickID, credit.MessageID, "the email that was clicked")
	assert.WithinDuration(t, click.OccurredAt, credit.At, 0, "the time of the click")
}

// The click names the version and the Step that sent its message (ADR 0191), and the credit
// carries them.
func TestTheCreditOfAnAutomationClickIsTheStepThatSentItsMessage(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerAutomationID)

	require.NotNil(t, credit)
	assert.Equal(t, clicksStep, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumAutomationClickID, credit.MessageID)
}

// Clicks: the Automation 3 and 4 days ago, the Broadcast 2 days ago.
func TestTheLaterOfTwoClicksWinsWhateverCarriedIt(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerLaterWinsID)

	require.NotNil(t, credit)
	assert.Equal(t, emporiumSale, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumLaterWinsID, credit.MessageID)
}

// Clicks: the Broadcast, then the Automation, stored in that order at one time a day ago.
func TestOfTwoClicksAtTheSameTimeTheOneStoredLastWins(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerSameTimeID)

	require.NotNil(t, credit)
	assert.Equal(t, clicksStep, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumSameTimeID, credit.MessageID)
}

// Clicks: the Automation 3 days ago, the Broadcast by software 2 days ago, a Transactional send's,
// which names its message but neither a Broadcast nor an Automation, a day ago.
func TestAClickBySoftwareAndAClickOfNeitherArePassedOver(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerSoftwareID)

	require.NotNil(t, credit)
	assert.Equal(t, clicksStep, credit.Source, "the scanner's click and the click of neither are passed over")
	assert.EqualValues(t, fixtures.OutboundEmporiumSoftwareAutomationID, credit.MessageID)
}

// Clicks: the Broadcast 2 days ago, then a day ago a click that names no Outbound message. It is
// passed over, whatever it carries, for the one before it: only a click of a message sent can earn
// a credit.
func TestAClickOfNoMessageIsPassedOver(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerNoMessageID)

	require.NotNil(t, credit)
	assert.Equal(t, emporiumSale, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumNoMessageClickerID, credit.MessageID, "the click before, which names its message")
}

// Clicks: the Broadcast 6 days ago and a day after the window's end.
func TestAClickBeforeTheWindowOrAfterItsEndCreditsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClick(t, env, fixtures.ContactClickerOutsideWindowID)

	assert.Nil(t, credit)
}

// Each case is a Contact whose last two clicks, 3 days and a day ago, came by two Channels.
func TestTheLastClickIsTheLastWhateverTheChannel(t *testing.T) {
	for _, tc := range []struct {
		name    string
		contact int64
		source  lastclick.Source
		message int64
	}{
		{"a Telegram click after an email click", fixtures.ContactClickerTelegramAfterEmailID, clicksStep, fixtures.OutboundEmporiumTelegramClickID},
		{"an email click after a Telegram click", fixtures.ContactClickerEmailAfterTelegramID, emporiumSale, fixtures.OutboundEmporiumEmailAfterTelegramID},
		{"a Telegram click by software is passed over", fixtures.ContactClickerTelegramMachineID, emporiumSale, fixtures.OutboundEmporiumEmailBeforeTelegramMachineID},
		{"an SMS click after an email click", fixtures.ContactClickerSmsAfterEmailID, clicksStep, fixtures.OutboundEmporiumSmsClickID},
		{"an email click after an SMS click", fixtures.ContactClickerEmailAfterSmsID, emporiumSale, fixtures.OutboundEmporiumEmailAfterSmsID},
		{"an SMS link preview fetch is passed over", fixtures.ContactClickerSmsMachineID, emporiumSale, fixtures.OutboundEmporiumEmailBeforeSmsMachineID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			credit := lastClick(t, env, tc.contact)

			require.NotNil(t, credit)
			assert.Equal(t, tc.source, credit.Source)
			assert.Equal(t, tc.message, credit.MessageID, "the message whose click it was")
		})
	}
}

// The later Broadcast click's message has its tracking withdrawn (ADR 0120): its click stays in the
// Event log, and the earlier click of the still-tracked Automation message wins. EmporiumWithdrawn
// holds the Contact in that state.
func TestAClickOfAMessageWhoseTrackingWasWithdrawnIsPassedOver(t *testing.T) {
	env := testhelper.Setup(t)

	credit := lastClickIn(t, env, fixtures.EmporiumWithdrawnID, fixtures.ContactClickerWithdrawnID)

	require.NotNil(t, credit)
	assert.Equal(t, lastclick.AutomationSource{
		AutomationID: fixtures.AutomationEmporiumWithdrawnID,
		VersionID:    fixtures.AutomationEmporiumWithdrawnVersionID,
		StepID:       automationstep.MustParseID("7a3b8f10-3a6f-5c0e-9b5e-2f4d9a1c6e21"),
	}, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumWithdrawnAutomationID, credit.MessageID)
}
