package mailboxproviders_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const day = 24 * time.Hour

// The hosts Wayne's recipient domains publish (events.yml 60100 and up).
func waynesExchangers() *testhelper.MailExchangers {
	return testhelper.NewMailExchangers(map[string]string{
		"hosted-by-google.test": "aspmx.l.google.com",
		"outlook.com":           "outlook-com.olc.protection.outlook.com",
		"hosted-by-yahoo.test":  "mta6.am0.yahoodns.net",
		"fresh.test":            "aspmx.l.google.com",
		"stale.test":            "mta5.am0.yahoodns.net",
		"lapsed.test":           "mx01.mail.icloud.com",
	})
}

// waynesEvents is the ids of Wayne's Events that where selects, in id order: the reads by Mailbox
// provider join an Event to its recipient domain's record through these predicates.
func waynesEvents(t *testing.T, env *testhelper.TestEnv, where predicate.Event) []int64 {
	t.Helper()
	ids, err := scoped.New(env.DB, fixtures.WayneID).Event().Query().Where(where).Order(ent.Asc(event.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// A custom domain whose mail Google hosts is Gmail and Google Workspace's, whatever its name; an
// Outlook.com domain is Microsoft's consumer mail and a Yahoo-hosted one the Yahoo family's, and
// only those two count as reporting complaints (ADR 0185).
func TestTheJobRecordsEachDomainByWhereItsMailGoes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()))

	env.LookUpMailboxProviders(t)

	gmail := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Gmail))
	consumer := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.MicrosoftConsumer))
	yahoo := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Yahoo))
	reporting := waynesEvents(t, env, mailboxproviders.Reporting())
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, gmail)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredOutlookComID}, consumer)
	assert.Equal(t, []int64{fixtures.EventWayneComplainedYahooHostedID, fixtures.EventWayneSentStaleID}, yahoo)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredOutlookComID, fixtures.EventWayneComplainedYahooHostedID, fixtures.EventWayneSentStaleID}, reporting)
}

// Until the job has looked a domain up, its Events are at no provider: they are not counted, and
// are counted once it has (ADR 0185).
func TestADomainNotYetLookedUpIsAtNoProviderUntilTheJobRuns(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()))

	before := waynesEvents(t, env, mailboxproviders.NotLookedUp())
	env.LookUpMailboxProviders(t)
	after := waynesEvents(t, env, mailboxproviders.NotLookedUp())

	assert.Equal(t, []int64{
		fixtures.EventWayneDeliveredGoogleHostedID, fixtures.EventWayneDeliveredOutlookComID,
		fixtures.EventWayneComplainedYahooHostedID, fixtures.EventWayneDeliveredErasedID,
	}, before)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredErasedID}, after, "only the Event that names no domain")
}

// The lookup finds a delivery Event by when it was recorded, not by when it happened (ADR 0215):
// Wayne's delivery at hosted-by-google.test, recorded within the hour with a time a year ago (a
// backfill), names its domain to the next lookup, which records its provider.
func TestADeliveryRecordedNowWithAnOldTimeNamesItsDomainToTheNextLookup(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()))

	env.LookUpMailboxProviders(t)

	gmail := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Gmail))
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, gmail)
}

// A Mailbox provider record is never deleted (ADR 0215): lapsed.test, which only a delivery of
// 500 days ago names, keeps its record three years on, and the lookup refreshes it as any other.
func TestARecordNoDeliveryHasNamedForYearsIsKept(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()), testhelper.WithClock(clock.Now))

	clock.Advance(3 * 365 * day)
	env.LookUpMailboxProviders(t)

	icloud := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.ICloud))
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID}, icloud)
}

// A domain the job has looked up is not looked up again until its record is older than the
// period: a domain that moves to another provider keeps its old one until then, and is
// reclassified after (user story 17). A record past the period is refreshed at once.
func TestADomainIsLookedUpAgainOnlyOnceItsRecordIsPastThePeriod(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	dns := waynesExchangers()
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns), testhelper.WithClock(clock.Now))

	env.LookUpMailboxProviders(t)
	dns.Serve("hosted-by-google.test", "contoso.mail.protection.outlook.com")
	clock.Advance(day)
	env.LookUpMailboxProviders(t)
	unchanged := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Gmail))
	freshKept := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Other))
	clock.Advance(7 * day)
	env.LookUpMailboxProviders(t)
	moved := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Microsoft365))

	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, unchanged)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredFreshID}, freshKept, "fresh.test was looked up a day before, so its new answer waits")
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, moved)
}

// The split of the messages puts a message at the provider of its domain once a lookup has read
// the delivery that names it: Gotham's message to not-looked-up.test, whose delivery was recorded
// 20 hours ago, is at iCloud after the run of the hour that followed it.
func TestAMessageIsSplitAtTheProviderItsDeliveryNamed(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	dns := testhelper.NewMailExchangers(map[string]string{"not-looked-up.test": "mx01.mail.icloud.com"})
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns), testhelper.WithClock(clock.Now))
	message := outboundmessage.ID(fixtures.OutboundMessageGothamNotLookedUpID)

	clock.Set(env.FixturesNow().Add(-19 * time.Hour))
	env.LookUpMailboxProviders(t)
	rows, err := mailboxproviders.NewSplit().Of(t.Context(), scoped.New(env.DB, fixtures.GothamID), message)
	require.NoError(t, err)

	sent := make([]int, 0, len(rows))
	for _, r := range rows {
		sent = append(sent, r.Delivered.Denominator)
	}
	assert.Equal(t, []int{0, 0, 0, 0, 1, 0, 0}, sent,
		"the messages sent to Gmail, Microsoft's consumer mail, Microsoft 365, Yahoo, iCloud, other, and not looked up")
}

// A lookup that gets no answer (a server failure, a timeout) records nothing: a domain never looked
// up stays at no provider and a known one keeps its provider, while the other domains of the run
// are recorded.
func TestALookupWithoutAnAnswerKeepsWhatWasKnown(t *testing.T) {
	dns := waynesExchangers()
	dns.Fail("outlook.com")
	dns.Fail("stale.test")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))

	env.LookUpMailboxProviders(t)

	unanswered := waynesEvents(t, env, mailboxproviders.NotLookedUp())
	kept := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Other))
	gmail := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Gmail))
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredOutlookComID, fixtures.EventWayneDeliveredErasedID}, unanswered)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredFreshID, fixtures.EventWayneSentStaleID}, kept)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, gmail)
}

// A definite "no such domain" is an answer: the domain takes no mail at a provider of the table, so
// it is other.
func TestADomainThatDoesNotExistIsOther(t *testing.T) {
	dns := waynesExchangers()
	dns.Missing("hosted-by-google.test")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))

	env.LookUpMailboxProviders(t)

	other := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Other))
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID, fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredFreshID}, other)
}

// Each Event is at exactly one provider or at none yet, an Event whose address an Erasure cleared
// included, so figures split by Mailbox provider sum to the total (ADR 0185).
func TestEveryEventIsInExactlyOneRow(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()))
	env.LookUpMailboxProviders(t)

	rows := waynesEvents(t, env, mailboxproviders.NotLookedUp())
	for _, p := range mailboxproviders.Providers() {
		rows = append(rows, waynesEvents(t, env, mailboxproviders.AtProvider(p))...)
	}
	slices.Sort(rows)

	assert.Equal(t, []int64{
		fixtures.EventWayneDeliveredGoogleHostedID, fixtures.EventWayneDeliveredOutlookComID,
		fixtures.EventWayneComplainedYahooHostedID, fixtures.EventWayneDeliveredLapsedID,
		fixtures.EventWayneDeliveredFreshID, fixtures.EventWayneSentStaleID, fixtures.EventWayneDeliveredErasedID,
	}, rows)
}

// A message whose provider never answered (ADR 0245) is its own figure of its row, and in no rate:
// Meter's month 21 holds an Unconfirmed email beside three sent ones, all to domains not looked up.
func TestAnUnconfirmedMessageIsItsOwnFigureAndEntersNoRate(t *testing.T) {
	env := testhelper.Setup(t)
	month21 := outboundmessage.IdempotencyKeyHasPrefix("meter:month21-")

	rows, err := mailboxproviders.NewSplit().Of(t.Context(), scoped.New(env.DB, fixtures.MeterID), month21)

	require.NoError(t, err)
	notLookedUp := rows[len(rows)-1]
	assert.Nil(t, notLookedUp.Provider)
	assert.Equal(t, 1, notLookedUp.Unconfirmed)
	assert.Equal(t, 3, notLookedUp.Delivered.Denominator, "the sent emails only: the Broadcast's, the Confirmation request's and the captured one")
}
