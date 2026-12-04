package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The credit of an Order (ADR 0064) is the latest human click of a tracked message within the
// window. The clicks are fixture Events of Emporium (fixtures/events.yml), one Contact per click
// history, dated from the fixtures' load.

// clicksStep is the Emporium clicks Automation as its version 1's Step that sent the clicked
// Automation messages (fixtures/outbound_messages.yml, OutboundEmporiumAutomationClick).
var clicksStep = orders.AutomationSource{
	AutomationID: fixtures.AutomationEmporiumClicksID,
	VersionID:    fixtures.AutomationEmporiumClicksVersionID,
	StepID:       automationstep.MustParseID("0245f8a8-d748-5892-a036-75c8761fefa4"),
}

var emporiumSale = orders.BroadcastSource{BroadcastID: fixtures.BroadcastEmporiumID}

// lastClick is the credit of the Contact's clicks over the five days up to the fixtures' load.
func lastClick(t *testing.T, env *testhelper.TestEnv, contactID int64) *orders.Credit {
	t.Helper()
	until := env.FixturesNow()
	credit, err := testhelper.Module[*outboundmessages.Module](env).LastClick(t.Context(), env.DB.Scoped(fixtures.EmporiumID),
		outboundmessages.LastClickInput{ContactID: contactID, Since: until.Add(-5 * 24 * time.Hour), Until: until})
	require.NoError(t, err)
	return credit
}

func TestTheCreditOfABroadcastClickIsTheBroadcastItsMessageAndTheClicksTime(t *testing.T) {
	env := testhelper.Setup(t)
	click := env.DB.Event.GetX(t.Context(), fixtures.EventClickerBroadcastClickID)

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

// A click that names no Outbound message is passed over, whatever it carries, for the one before
// it: only a click of a message sent can earn a credit.
func TestAClickOfNoMessageIsPassedOver(t *testing.T) {
	env := testhelper.Setup(t)
	click := func(ago time.Duration, messageID int64) *events.EmailEngagement {
		return &events.EmailEngagement{
			ObservedAt: env.FixturesNow().Add(-ago), Action: systemevent.EmailClicked, WorkspaceID: fixtures.EmporiumID,
			BroadcastID: fixtures.BroadcastEmporiumID, ContactID: fixtures.ContactClickerNoneID,
			Email: fixtures.ContactClickerNoneEmail, URL: "https://shop.test/", OutboundMessageID: messageID,
		}
	}
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		if err := pub.Publish(t.Context(), click(2*time.Hour, fixtures.OutboundEmporiumClickerNoneID)); err != nil {
			return err
		}
		return pub.Publish(t.Context(), click(time.Hour, 0))
	}))

	credit := lastClick(t, env, fixtures.ContactClickerNoneID)

	require.NotNil(t, credit)
	assert.Equal(t, emporiumSale, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumClickerNoneID, credit.MessageID, "the click before, which names its message")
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
		source  orders.Source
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
// Event log, and the earlier click of the still-tracked Automation message wins.
func TestAClickOfAMessageWhoseTrackingWasWithdrawnIsPassedOver(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.EmporiumID)
	withdrawn, err := testhelper.Module[*outboundmessages.Module](env).WithdrawTracking(t.Context(), s, outboundmessages.WithdrawalBatch{
		Messages: outboundmessage.ID(fixtures.OutboundEmporiumLaterWinsID), Limit: 1,
	})
	require.NoError(t, err)
	require.NotEmpty(t, withdrawn)

	credit := lastClick(t, env, fixtures.ContactClickerLaterWinsID)

	require.NotNil(t, credit)
	assert.Equal(t, clicksStep, credit.Source)
}

// pruneAutomationMessages deletes Emporium's Automation messages as message retention does (ADR
// 0143), long after the fixtures' load.
func pruneAutomationMessages(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	gone, err := outboundmessagesunchecked.New().TakeExpired(t.Context(), env.DB.Scoped(fixtures.EmporiumID), outboundmessagesunchecked.TakeExpiredInput{
		Kind: outboundmessage.KindAutomation, Cutoff: env.FixturesNow().Add(1000 * 24 * time.Hour), Limit: 1000,
	})
	require.NoError(t, err)
	require.NotEmpty(t, gone, "the Automation messages are gone")
}

// The clicked message is gone, its click is kept, and the click names its version and Step: the
// credit is the Step's.
func TestAClickOfAMessageThatIsGoneStillCreditsItsStep(t *testing.T) {
	env := testhelper.Setup(t)
	pruneAutomationMessages(t, env)

	credit := lastClick(t, env, fixtures.ContactClickerAutomationID)

	require.NotNil(t, credit)
	assert.Equal(t, clicksStep, credit.Source)
	assert.EqualValues(t, fixtures.OutboundEmporiumAutomationClickID, credit.MessageID, "the message the kept click names")
}

// The clicked message's tracking was withdrawn before it went: the tombstone message retention kept
// says so, and its click credits nothing.
func TestAClickOfAMessageWithdrawnBeforeItWentCreditsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.EmporiumID)
	_, err := testhelper.Module[*outboundmessages.Module](env).WithdrawTracking(t.Context(), s, outboundmessages.WithdrawalBatch{
		Messages: outboundmessage.ID(fixtures.OutboundEmporiumAutomationClickID), Limit: 1,
	})
	require.NoError(t, err)
	pruneAutomationMessages(t, env)

	credit := lastClick(t, env, fixtures.ContactClickerAutomationID)

	assert.Nil(t, credit)
}
