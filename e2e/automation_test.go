//go:build e2e

package e2e

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// A collected Event enrolls its Contact in the Automation it triggers: the ingest publishes it,
// its automations job queues the evaluation, which makes the Enrollment, whose email step sends.
func TestRecordedEventTriggersAutomationEmail(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	matching, other := w.NewRecipient(), w.NewRecipient()
	w.ImportContacts(matching, other)
	w.PublishAutomation(Automation{
		TriggerEvent: "e2e.signed_up",
		Subject:      "Welcome from the automation",
		Text:         "Glad you signed up",
	})

	// A non-matching event first, for a Contact the matching event never touches.
	w.RecordEvent(other, "e2e.something_else")
	w.RecordEvent(matching, "e2e.signed_up")

	msg := w.Inbox.Wait(Match{To: matching})
	assert.Equal(t, w.FromEmail, msg.From.Address)
	assert.Equal(t, "Welcome from the automation", msg.Subject)
	assert.Contains(t, msg.HTML, "Glad you signed up")

	// The matching event's email has arrived, so the earlier non-matching event has
	// long been through the same pipeline: its Contact must have received nothing.
	w.Inbox.RequireNone(Match{To: other})
}

// A recorded Event with a plan enters an Automation whose Steps copy the plan into the Contact's
// Custom field, enroll the Contact in a second Automation and notify the Workspace's owner: the plan
// reads through the API, the second Automation's email arrives, and the owner's Notice comes from the
// System sender, names the Automation and links to the Contact (ADR 0125).
func TestAnAutomationSetsAFieldEnrollsInASecondAutomationAndNotifiesTheOwner(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	contact := w.ImportContactWithField(to, "plan", "free")
	second := w.PublishAutomation(Automation{
		TriggerEvent: "e2e.second_never_fired",
		Subject:      "From the second automation",
		Text:         "Handed over",
	})
	first := w.PublishEffectsAutomation(EffectsAutomation{
		TriggerEvent: "e2e.demo_requested", Field: "plan", Property: "plan", Next: second, NoticeText: "Wants a demo on the {{ event.properties.plan }} plan",
	})

	w.RecordEventWith(to, "e2e.demo_requested", map[string]string{"plan": "pro"})

	handed := w.Inbox.Wait(Match{To: to})
	assert.Equal(t, "From the second automation", handed.Subject)
	assert.Contains(t, handed.HTML, "Handed over")
	assert.Equal(t, `"pro"`, w.ContactField(contact, "plan"), "the plan was set from the Event")
	notice := w.Inbox.Wait(Match{To: w.OwnerEmail, Subject: w.NoticeSubject(first)})
	assert.Contains(t, notice.Text, "Wants a demo on the pro plan")
	assert.Contains(t, notice.Text, w.ContactLink(contact), "the Notice links to the Contact")
}

func TestAutomationStepWrittenInTheEditorSendsItsBuiltBody(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	w.PublishAutomation(Automation{
		TriggerEvent: "e2e.authored",
		Subject:      "Written in the editor",
		PreviewText:  "A note for {{ email }}",
		Text:         "Built from a document for {{ email }}",
	})

	w.RecordEvent(to, "e2e.authored")

	msg := w.Inbox.Wait(Match{To: to})
	assert.Equal(t, "Written in the editor", msg.Subject)
	assert.Contains(t, msg.HTML, "Built from a document for "+to)
	assert.Contains(t, msg.HTML, "A note for "+to, "the preview text is the preheader")
	assert.NotContains(t, msg.Text, "A note for", "the text part leaves the preheader out")
}

func TestAutomationHTTPStepCallsTheHookThenContinues(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	hook := w.NewHook(true)
	w.PublishHTTPAutomation(HTTPAutomation{
		TriggerEvent: "e2e.hooked",
		Hook:         hook,
		Body:         `{"email": "{{ email }}"}`,
		Subject:      "After the hook",
		EmailText:    "The hook was called",
	})

	w.RecordEvent(to, "e2e.hooked")

	call := hook.Wait()
	assert.JSONEq(t, `{"email": "`+to+`"}`, call.Body)
	// The Enrollment moved past the HTTP step: its email step ran.
	assert.Equal(t, "After the hook", w.Inbox.Wait(Match{To: to}).Subject)
}

// An opened Automation email is an Event that can start another Automation (ADR 0053). The Event
// names the Automation whose email it came from, and that Automation never starts from it.
func TestOpenedAutomationEmailStartsAnotherAutomation(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	w.PublishAutomation(Automation{
		TriggerEvent: "e2e.welcomed",
		Subject:      "First email",
		Text:         "Welcome",
	})
	w.PublishAutomation(Automation{
		TriggerEvent: "email.opened",
		Subject:      "Second email",
		Text:         "Thanks for reading",
	})

	w.RecordEvent(to, "e2e.welcomed")
	w.OpenMail(w.Inbox.Wait(Match{To: to, Subject: "First email"}))

	second := w.Inbox.Wait(Match{To: to, Subject: "Second email"})

	// The second Automation's own email is opened: that Event starts a third Automation, not the
	// second again.
	w.PublishAutomation(Automation{
		TriggerEvent: "email.opened",
		Subject:      "Third email",
		Text:         "Still reading",
	})
	w.OpenMail(second)
	w.Inbox.Wait(Match{To: to, Subject: "Third email"})
}

// A series keyed by order_id runs once per order (ADR 0165): each order's Event enrolls its own
// Enrollment, which sends its own message, and a cancel of one order ends only its series.
func TestAKeyedSeriesSendsOneMessagePerOrderAndACancelEndsOnlyItsOwn(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	automationID := w.PublishKeyedAutomation(KeyedAutomation{
		TriggerEvent: "e2e.order_placed",
		Key:          "order_id",
		ExitEvent:    "e2e.order_cancelled",
		Subject:      "Order {{ event.properties.order_id }} confirmed",
	})

	w.RecordEventWith(to, "e2e.order_placed", map[string]string{"order_id": "A-1"})
	w.RecordEventWith(to, "e2e.order_placed", map[string]string{"order_id": "B-2"})

	assert.Equal(t, "Order A-1 confirmed", w.Inbox.Wait(Match{To: to, Subject: "Order A-1 confirmed"}).Subject)
	assert.Equal(t, "Order B-2 confirmed", w.Inbox.Wait(Match{To: to, Subject: "Order B-2 confirmed"}).Subject)

	w.RecordEventWith(to, "e2e.order_cancelled", map[string]string{"order_id": "A-1"})

	want := map[string]externalapi.EnrollmentProgressState{"A-1": externalapi.EnrollmentProgressStateExited, "B-2": externalapi.EnrollmentProgressStateActive}
	eventually(t, func() (bool, error) {
		got := w.EnrollmentsByKey(automationID)
		return got["A-1"] == want["A-1"] && got["B-2"] == want["B-2"], nil
	}, "the cancel of A-1 never ended its series alone")
	assert.Equal(t, want, w.EnrollmentsByKey(automationID))
}

// A Branch on a property of the Event that began the Enrollment (ADR 0124, ADR 0180) sends the
// matching path's message to the Contact whose Event matches, the otherwise path's to the other,
// and both paths rejoin: each Contact then receives the email after the Branch.
func TestABranchOnAnEventPropertySendsEachPathsMessageAndThenTheStepAfterIt(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	gold, silver := w.NewRecipient(), w.NewRecipient()
	w.ImportContacts(gold, silver)
	w.PublishBranchAutomation(BranchAutomation{
		TriggerEvent: "e2e.ordered", Key: "plan", Value: "gold",
		PathSubject: "Thanks for going gold", OtherwiseSubject: "Have you seen gold?", AfterSubject: "See you soon",
	})

	w.RecordEventWith(gold, "e2e.ordered", map[string]string{"plan": "gold"})
	w.RecordEventWith(silver, "e2e.ordered", map[string]string{"plan": "silver"})

	w.Inbox.Wait(Match{To: gold, Subject: "Thanks for going gold"})
	w.Inbox.Wait(Match{To: silver, Subject: "Have you seen gold?"})
	w.Inbox.Wait(Match{To: gold, Subject: "See you soon"})
	w.Inbox.Wait(Match{To: silver, Subject: "See you soon"})
	w.Inbox.RequireNone(Match{To: gold, Subject: "Have you seen gold?"}, Match{To: silver, Subject: "Thanks for going gold"})
}

// A Wait for event on an order (ADR 0124): the Contact who orders within the window gets the
// arrived path's thank-you, which prints the product of the order it arrived on (ADR 0136), the one
// who does not gets the reminder at the timeout, and both paths rejoin: each Contact then receives
// the email after the wait.
func TestAWaitForAnOrderThanksTheBuyerRemindsTheOtherAndBothGoOn(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	buyer, idle := w.NewRecipient(), w.NewRecipient()
	contactIDs := w.ImportContacts(buyer, idle)
	automationID := w.PublishWaitForEventAutomation(WaitForEventAutomation{
		TriggerEvent: "e2e.trial_started", Name: "order", Awaited: "e2e.order_created", Timeout: 10 * time.Second,
		ArrivedSubject: "Thanks for your order", ArrivedText: "Enjoy your {{ awaited.order.properties.product }}.",
		TimedOutSubject: "Still thinking it over?", AfterSubject: "How is it going?",
	})

	w.RecordEvent(buyer, "e2e.trial_started")
	w.RecordEvent(idle, "e2e.trial_started")
	// Only an order made once the Enrollment reached the wait counts: both stand on it first.
	eventually(t, func() (bool, error) {
		waiting := w.WaitingContacts(automationID)
		return lo.ElementsMatch(contactIDs, waiting), nil
	}, "both Contacts never reached the wait")
	w.RecordEventWith(buyer, "e2e.order_created", map[string]string{"product": "reading lamp"})

	thanks := w.Inbox.Wait(Match{To: buyer, Subject: "Thanks for your order"})
	assert.Contains(t, thanks.Text, "Enjoy your reading lamp.", "the thank-you prints the order's product")
	w.Inbox.Wait(Match{To: idle, Subject: "Still thinking it over?"})
	w.Inbox.Wait(Match{To: buyer, Subject: "How is it going?"})
	w.Inbox.Wait(Match{To: idle, Subject: "How is it going?"})
	w.Inbox.RequireNone(Match{To: buyer, Subject: "Still thinking it over?"}, Match{To: idle, Subject: "Thanks for your order"})
}
