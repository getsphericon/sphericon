//go:build e2e

package e2e

import "testing"

// A new Workspace sends marketing email only to a Verified address (ADR 0428). A person the customer's
// server registers gets no Broadcast until the server says the address is verified; that starts the
// welcome Automation on email.verified, and the next Broadcast arrives.
func TestAPersonRegisteredThroughTheAPIIsMailedOnceTheServerVerifiesTheAddress(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	person, reader := w.NewRecipient(), w.NewRecipient()
	welcome, before, after := "Welcome "+uniq(), "Before "+uniq(), "After "+uniq()
	w.PublishAutomation(Automation{TriggerEvent: "email.verified", Subject: welcome, Text: "Glad to have you"})
	w.RegisterPerson(person, false)
	w.RegisterPerson(reader, true)

	sent := w.SendBroadcast(Broadcast{Subject: before, Doc: Paragraph("The first issue")})
	w.Inbox.Wait(Match{To: reader, Subject: before})
	w.RequireBroadcastSent(sent)
	w.Inbox.RequireNone(Match{To: person})

	w.RegisterPerson(person, true)
	w.Inbox.Wait(Match{To: person, Subject: welcome})
	w.SendBroadcast(Broadcast{Subject: after, Doc: Paragraph("The second issue")})
	w.Inbox.Wait(Match{To: person, Subject: after})
	w.Inbox.RequireNone(Match{To: person, Subject: before})
}

// A visitor who leaves an address in a form of a new Workspace gets the confirmation email, and the next
// Broadcast only after pressing Confirm (ADR 0428). It is not parallel: SubmitForm moves the
// application's clock.
func TestAPersonWhoFilledInAFormIsMailedOnceTheyConfirm(t *testing.T) {
	w := env.NewWorkspace(t).Ready()
	person, reader := w.NewRecipient(), w.NewRecipient()
	confirm, before, after := "Confirm "+uniq(), "Before "+uniq(), "After "+uniq()
	w.setConfirmationEmail(confirm)
	form := w.PublishSignupForm()
	w.RegisterPerson(reader, true)

	w.SubmitForm(form, person)
	mail := w.Inbox.Wait(Match{To: person, Subject: confirm})
	sent := w.SendBroadcast(Broadcast{Subject: before, Doc: Paragraph("The first issue")})
	w.Inbox.Wait(Match{To: reader, Subject: before})
	w.RequireBroadcastSent(sent)
	w.Inbox.RequireNone(Match{To: person, Subject: before})

	w.ConfirmFromEmail(mail)
	w.SendBroadcast(Broadcast{Subject: after, Doc: Paragraph("The second issue")})
	w.Inbox.Wait(Match{To: person, Subject: after})
}
