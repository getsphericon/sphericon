//go:build e2e

package e2e

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// Each mailbox provider's encoding of the one-click POST opts its recipient out; a scanner that
// fetches the same URL with HEAD and GET opts nobody out.
func TestOneClickUnsubscribeStopsTheNextBroadcast(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	multipartLeaver, urlEncodedLeaver, scanned := w.NewRecipient(), w.NewRecipient(), w.NewRecipient()
	w.ImportContacts(multipartLeaver, urlEncodedLeaver, scanned)

	first := "First " + uniq()
	w.SendBroadcast(Broadcast{Subject: first, Doc: Paragraph("First issue")})
	toMultipart := w.Inbox.Wait(Match{To: multipartLeaver, Subject: first})
	toURLEncoded := w.Inbox.Wait(Match{To: urlEncodedLeaver, Subject: first})
	toScanned := w.Inbox.Wait(Match{To: scanned, Subject: first})

	// Only what the email itself carries: URL and body from its headers.
	w.PrefetchUnsubscribe(toScanned)
	w.OneClickUnsubscribe(toMultipart, OneClickMultipart)
	w.OneClickUnsubscribe(toURLEncoded, OneClickURLEncoded)
	w.RequireUnsubscribed(multipartLeaver)
	w.RequireUnsubscribed(urlEncodedLeaver)

	second := "Second " + uniq()
	w.SendBroadcast(Broadcast{Subject: second, Doc: Paragraph("Second issue")})
	w.Inbox.Wait(Match{To: scanned, Subject: second}) // the send ran, and the scan opted nobody out
	w.Inbox.RequireNone(Match{To: multipartLeaver, Subject: second}, Match{To: urlEncodedLeaver, Subject: second})
	assert.NotEmpty(t, toMultipart.Header("List-Unsubscribe"))
}

// The unsubscribe link in a Broadcast's footer, pressed and confirmed on the page it opens, opts
// its recipient out: the next Broadcast reaches everyone else, not them.
func TestFooterUnsubscribeLinkStopsTheNextBroadcast(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	leaver, stayer := w.NewRecipient(), w.NewRecipient()
	w.ImportContacts(leaver, stayer)

	first := "First " + uniq()
	w.SendBroadcast(Broadcast{Subject: first, Doc: Paragraph("First issue")})
	toLeaver := w.Inbox.Wait(Match{To: leaver, Subject: first})
	w.Inbox.Wait(Match{To: stayer, Subject: first})

	w.UnsubscribeFromFooter(toLeaver)
	w.RequireUnsubscribed(leaver)

	second := "Second " + uniq()
	w.SendBroadcast(Broadcast{Subject: second, Doc: Paragraph("Second issue")})
	w.Inbox.Wait(Match{To: stayer, Subject: second})
	w.Inbox.RequireNone(Match{To: leaver, Subject: second})
}

// An opt-out of one Automation by its email's link is seen where a member looks (ADR 0213): the
// Contact's email section still reads that a Broadcast reaches the address, with a row naming the
// Automation, the link and the message it answered. The Automation's next send to the address is
// Skipped, while a Broadcast still reaches it.
// A recent link restores the next send from that Automation.
func TestAnOptOutOfAnAutomationIsSeenOnTheContactAndSkipsOnlyItsSends(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	leaver, stayer := w.NewRecipient(), w.NewRecipient()
	contactIDs := w.ImportContacts(leaver, stayer)
	// Keyed by order (ADR 0165): the second order starts its own Enrollment. The refusal
	// covers both Enrollments' email Steps.
	automationID := w.PublishKeyedAutomation(KeyedAutomation{
		TriggerEvent: "e2e.order_placed", Key: "order_id", ExitEvent: "e2e.order_cancelled",
		Subject: "Order {{ event.properties.order_id }} confirmed",
	})

	w.RecordEventWith(leaver, "e2e.order_placed", map[string]string{"order_id": "A-1"})
	first := w.Inbox.Wait(Match{To: leaver, Subject: "Order A-1 confirmed"})
	w.UnsubscribeFromFooter(first)

	email := w.RequireEmailOptedOutOfAutomation(contactIDs[0], automationID)
	assert.Equal(t, siteapi.ChannelStateMayReceive, email.State, "an opt-out of one Automation leaves Broadcasts")

	w.RecordEventWith(leaver, "e2e.order_placed", map[string]string{"order_id": "B-2"})
	w.RequireSkippedSend(leaver, automationID, externalapi.SkippedReasonUnsubscribedSource)
	w.Inbox.RequireNone(Match{To: leaver, Subject: "Order B-2 confirmed"})

	news := "News " + uniq()
	w.SendBroadcast(Broadcast{Subject: news, Doc: Paragraph("Still on the list")})
	w.Inbox.Wait(Match{To: leaver, Subject: news})

	w.ReturnToSourceFromFooter(first)
	w.RecordEventWith(leaver, "e2e.order_placed", map[string]string{"order_id": "C-3"})
	w.Inbox.Wait(Match{To: leaver, Subject: "Order C-3 confirmed"})
}

// The customer's server clears the box for marketing email and ticks it again (ADR 0270): the
// Broadcast between skips the Contact, and the next one after the lift reaches them.
func TestTheServerLiftingItsOwnOptOutBringsTheNextBroadcastBack(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	person, stayer := w.NewRecipient(), w.NewRecipient()
	w.ImportContacts(person, stayer)

	w.ServerUnsubscribes(person)
	w.RequireUnsubscribed(person)
	skipped := "Skipped " + uniq()
	w.SendBroadcast(Broadcast{Subject: skipped, Doc: Paragraph("While the box is clear")})
	w.Inbox.Wait(Match{To: stayer, Subject: skipped})
	w.Inbox.RequireNone(Match{To: person, Subject: skipped})

	w.ServerLiftsUnsubscribe(person)
	back := "Back " + uniq()
	w.SendBroadcast(Broadcast{Subject: back, Doc: Paragraph("The box is ticked")})
	w.Inbox.Wait(Match{To: person, Subject: back})
}

// One-click on an email of an Automation with a Topic leaves the Topic (ADR 0276): a second
// Automation of it is Skipped for that address and a Broadcast of it is not planned for it (the plan
// takes the Topic), while a Broadcast without the Topic still arrives.
func TestAOneClickOnAnAutomationOfATopicStopsItsBroadcastsAndAutomations(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	leaver := w.NewRecipient()
	w.ImportContacts(leaver)
	topic := w.CreateTopic()
	w.PublishAutomation(Automation{TriggerEvent: "e2e.first_signal", Subject: "First of the topic " + uniq(), Text: "One", Topic: topic})
	second := "Second of the topic " + uniq()
	w.PublishAutomation(Automation{TriggerEvent: "e2e.second_signal", Subject: second, Text: "Two", Topic: topic})

	w.RecordEvent(leaver, "e2e.first_signal")
	first := w.Inbox.Wait(Match{To: leaver})
	w.OneClickUnsubscribe(first, OneClickMultipart)

	w.RecordEvent(leaver, "e2e.second_signal")
	inTopic := "Broadcast of the topic " + uniq()
	w.SendBroadcast(Broadcast{Subject: inTopic, Doc: Paragraph("Of the topic"), Topic: topic})
	w.RequireSkippedSendsUnderTopic(leaver, topic, externalapi.SkippedReasonUnsubscribedSource, 1)
	plain := "Broadcast without a topic " + uniq()
	w.SendBroadcast(Broadcast{Subject: plain, Doc: Paragraph("Of none")})

	w.Inbox.Wait(Match{To: leaver, Subject: plain})
	w.Inbox.RequireNone(Match{To: leaver, Subject: inTopic}, Match{To: leaver, Subject: second})
}

func TestThePreferencePageOffersTheMessagesTopicFirst(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	address := w.NewRecipient()
	w.ImportContacts(address)
	topic := w.CreateTopic()
	subject := "First of the topic " + uniq()
	w.PublishAutomation(Automation{TriggerEvent: "e2e.topic_first", Subject: subject, Text: "One", Topic: topic})
	w.PublishAutomation(Automation{TriggerEvent: "e2e.topic_second", Subject: "Second of the topic " + uniq(), Text: "Two", Topic: topic})

	w.RecordEvent(address, "e2e.topic_first")
	message := w.Inbox.Wait(Match{To: address, Subject: subject})
	token := w.linkedPageToken(message, "/e/u/", "/preferences")
	visitor := w.anonymousSite()
	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	first, ok := page.FirstAction.Get()
	require.True(t, ok, "the message's source is offered first")
	require.Equal(t, siteapi.SendingSourceKindTopic, first.Kind)
	require.Equal(t, siteapi.NewOptEntityID(siteapi.EntityID(topic)), first.TopicID)

	w.UnsubscribeFromFooter(message)
	w.RecordEvent(address, "e2e.topic_second")
	w.RequireSkippedSendsUnderTopic(address, topic, externalapi.SkippedReasonUnsubscribedSource, 1)
}

func TestAnOptOutOfATopicStillStopsDeliveryAfterRestoration(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	leaver, stayer := w.NewRecipient(), w.NewRecipient()
	contacts := w.ImportContacts(leaver, stayer)
	topic := w.CreateTopic()
	first := "Before opting out " + uniq()
	sent := w.createBroadcast(Broadcast{Subject: first, Doc: Paragraph("An update"), Topic: topic})
	w.ActivateBroadcast(sent)
	w.Inbox.Wait(Match{To: leaver, Subject: first})
	w.Inbox.Wait(Match{To: stayer, Subject: first})
	// Delivery may be observed before the Broadcast leaves the Sending state.
	require.EventuallyWithT(t, func(check *assert.CollectT) {
		result, err := w.api.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{BroadcastID: sent})
		if assert.NoError(check, err) {
			if read, ok := result.(*externalapi.BroadcastSummaryHeaders); assert.True(check, ok) {
				assert.Equal(check, externalapi.BroadcastSendStateSent, read.Response.SendState)
			}
		}
	}, 30*time.Second, 250*time.Millisecond)

	w.RecordEmailOptOutOfTopic(contacts[0], topic)

	w.ArchiveTopic(topic)
	w.RestoreTopic(topic)

	subject := "From the restored Topic " + uniq()
	w.SendBroadcast(Broadcast{Subject: subject, Doc: Paragraph("An update"), Topic: topic})

	w.Inbox.Wait(Match{To: stayer, Subject: subject})
	plain := "Without a Topic " + uniq()
	w.SendBroadcast(Broadcast{Subject: plain, Doc: Paragraph("General news")})
	w.Inbox.Wait(Match{To: leaver, Subject: plain})
	w.Inbox.RequireNone(Match{To: leaver, Subject: subject})
}
