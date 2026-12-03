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
	ids, err := env.DB.Scoped(fixtures.WayneID).Event().Query().Where(where).Order(ent.Asc(event.FieldID)).IDs(t.Context())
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
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredErasedID}, after,
		"only the domain past the retention window is left without a record, and the Event that names none")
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
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredFreshID}, freshKept, "fresh.test was looked up a day before, so its new answer waits")
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID}, moved)
}

// A record no delivery Event named within the Event retention window is deleted: lapsed.test is
// named only by a delivery older than the window, so its Event is left at no provider.
func TestADomainNoDeliveryNamedWithinTheRetentionWindowIsDeleted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(waynesExchangers()))

	before := waynesEvents(t, env, mailboxproviders.AtProvider(mailboxproviders.Other))
	env.LookUpMailboxProviders(t)
	lapsed := waynesEvents(t, env, mailboxproviders.NotLookedUp())

	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredFreshID, fixtures.EventWayneSentStaleID}, before)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredErasedID}, lapsed)
}

// Outbound messages follow a retention of their own, which can outlast the Events': a domain that
// only a retained sent message names (Gotham's not-looked-up.test, which no Event names) is recorded
// and looked up, and every later sweep keeps it, so the split of the messages puts it at its
// provider rather than among the domains not looked up.
func TestADomainOnlyARetainedMessageNamesIsKeptAndLookedUp(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	dns := testhelper.NewMailExchangers(map[string]string{"not-looked-up.test": "mx01.mail.icloud.com"})
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns), testhelper.WithClock(clock.Now))
	message := outboundmessage.ID(fixtures.OutboundMessageGothamNotLookedUpID)

	env.LookUpMailboxProviders(t)
	clock.Advance(day)
	env.LookUpMailboxProviders(t)
	rows, err := mailboxproviders.NewSplit().Of(t.Context(), env.DB.Scoped(fixtures.GothamID), message)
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
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredOutlookComID, fixtures.EventWayneDeliveredLapsedID, fixtures.EventWayneDeliveredErasedID}, unanswered)
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredFreshID, fixtures.EventWayneSentStaleID}, kept)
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
	assert.Equal(t, []int64{fixtures.EventWayneDeliveredGoogleHostedID, fixtures.EventWayneDeliveredFreshID}, other)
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
