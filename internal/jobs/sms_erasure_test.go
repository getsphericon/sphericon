package jobs_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// Erasing a Contact leaves nothing of its SMS life but its phone's hash (ADR 0021, #1032): the
// opt-out and the Suppression of the number stay, keyed by that hash, and keep refusing the number.

// textIn posts the text Twilio relays when number writes body to the account's number.
func textIn(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount, sid, number, body string) {
	t.Helper()
	res := env.PostTwilioCallback(t, account.Integration.HookUrl, account.Account.AuthToken, url.Values{
		"MessageSid": {sid}, "AccountSid": {account.Account.SID}, "From": {number},
		"To": {testhelper.TwilioNumber}, "Body": {body}, "NumMedia": {"0"}, "SmsStatus": {"received"},
	})
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
}

// assertNothingNames checks that no Event, Outbound message, Confirmation, opt-out, Suppression or
// queued event job holds the number.
func assertNothingNames(t *testing.T, env *testhelper.TestEnv, number string) {
	t.Helper()
	ctx := t.Context()
	digits := strings.TrimPrefix(number, "+")
	evs := env.Unscoped.Event.Query().Where(event.Phone(number)).IDsX(ctx)
	assert.Empty(t, evs, "no Event holds the number")
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Or(
		outboundmessage.Destination(number), outboundmessage.FailureContains(digits))).IDsX(ctx)
	assert.Empty(t, msgs, "no Outbound message holds it")
	consents := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(number)).IDsX(ctx)
	assert.Empty(t, consents, "no Confirmation")
	stops := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.Destination(number)).IDsX(ctx)
	assert.Empty(t, stops, "no opt-out by the number")
	numberSuppressions := env.Unscoped.Suppression.Query().Where(entsuppression.Destination(number)).IDsX(ctx)
	assert.Empty(t, numberSuppressions, "no Suppression by the number")
	stamps := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(number)).IDsX(ctx)
	assert.Empty(t, stamps, "no consent stamp by the number")
	envelopes := env.QueuedEnvelopes(t)
	naming := lo.FilterMap(envelopes, func(e events.Envelope, _ int) (string, bool) {
		return e.Name, strings.Contains(string(e.Data)+e.DedupKey, digits)
	})
	assert.Empty(t, naming, "no queued event names the number")
}

// erasedEvent is what an Event that outlives the Erasure keeps of the person: nothing.
type erasedEvent struct {
	Action     string
	ContactID  *int64
	Phone      *string
	NamesSID   bool
	Properties int
}

// erasedMessage is what an Outbound message keeps of the person after the Erasure: nothing.
type erasedMessage struct {
	ContactID         *int64
	Destination       string
	ProviderMessageID *string
}

func TestErasingAContactWhoTextedLeavesOnlyItsPhoneHash(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.JcSmsID)
	account := env.JcSmsTwilio(t)
	number := fixtures.ContactJcSmsTessPhone
	automationID := int64(fixtures.AutomationJbSmsHelloSeeID)
	env.Twilio.RefuseNextSend(twiliotest.Refusal{Status: http.StatusBadRequest, Code: 21211,
		Message: "The 'To' number " + number + " is not a valid phone number."})
	standingOn(t, env, automationID, fixtures.ContactJcSmsTessID)
	runSteps(t, env)
	paths := smsShortPaths(t, env)
	tracked := trackedLinksOf(t, env, outboundmessage.AutomationID(automationID))
	trackedPaths := shortPathsOf(tracked)
	require.Equal(t, trackedPaths, paths)
	trackedURLs := destinationsOf(tracked)
	require.Equal(t, []string{smsOffer}, trackedURLs)
	sent := textOf(t, env, number)
	reportStatus(t, env, account, sent, "delivered", "")
	clicked := follow(t, env, paths[0], browserUA)
	require.Equal(t, http.StatusFound, clicked.Code)
	textIn(t, env, account, "SM0301", number, "Thanks, my card is 4111")
	textIn(t, env, account, "SM0302", number, "STOP")
	// test writes: the manual Suppression of the number is the state the Erasure must keep by the hash, and the person's texts, clicks
	// and STOP above are played through the production paths first: a Suppression standing before them would refuse every send of
	// the story, so no fixture can hold it beside the history the Erasure erases.
	err := s.Suppression().Create().SetChannel(channels.SMS).SetDestination(number).SetReason(entsuppression.ReasonManual).Exec(ctx)
	require.NoError(t, err)
	kinds := []string{systemevent.SmsClicked, systemevent.SmsDelivered, systemevent.SmsSent, systemevent.SmsUnsubscribed}
	keptEvents := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactJcSmsTessID), event.ActionIn(kinds...)).Order(event.ByAction()).AllX(ctx)
	keptActions := lo.Map(keptEvents, func(e *ent.Event, _ int) string { return e.Action })
	require.Equal(t, kinds, keptActions)
	kept := lo.Map(keptEvents, func(e *ent.Event, _ int) int64 { return e.ID })
	goneEvents := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactJcSmsTessID),
		event.ActionIn(systemevent.SmsReceived, systemevent.SmsConfirmed)).Order(event.ByAction()).AllX(ctx)
	goneActions := lo.Map(goneEvents, func(e *ent.Event, _ int) string { return e.Action })
	require.Equal(t, []string{systemevent.SmsConfirmed, systemevent.SmsReceived}, goneActions)
	gone := lo.Map(goneEvents, func(e *ent.Event, _ int) int64 { return e.ID })

	eraseContactIn(t, env, fixtures.JcSmsID, fixtures.ContactJcSmsTessID)

	assertNothingNames(t, env, number)
	stillThere := env.Unscoped.Event.Query().Where(event.IDIn(gone...)).ExistX(ctx)
	assert.False(t, stillThere, "the person's words and consent proof are gone")
	outlived := env.Unscoped.Event.Query().Where(event.IDIn(kept...)).Order(event.ByAction()).AllX(ctx)
	keeps := lo.Map(outlived, func(e *ent.Event, _ int) erasedEvent {
		return erasedEvent{Action: e.Action, ContactID: e.ContactID, Phone: e.Phone,
			NamesSID: strings.Contains(lo.FromPtr(e.SourceID), sent.SID), Properties: len(e.Properties)}
	})
	assert.Equal(t, []erasedEvent{
		{Action: systemevent.SmsClicked}, {Action: systemevent.SmsDelivered}, {Action: systemevent.SmsSent},
		{Action: systemevent.SmsUnsubscribed},
	}, keeps, "the facts keep no Contact, phone, provider reference, Destination or url")
	texts := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationID(automationID)).AllX(ctx)
	anonymous := lo.Map(texts, func(m *ent.OutboundMessage, _ int) erasedMessage {
		return erasedMessage{ContactID: m.ContactID, Destination: m.Destination, ProviderMessageID: m.ProviderMessageID}
	})
	assert.Equal(t, []erasedMessage{{}, {}}, anonymous, "the texts keep no Contact, number or Twilio SID")
	followed := follow(t, env, paths[0], browserUA)
	leadsNowhere(t, followed, "the short link leads nowhere")
	erased := testhelper.Queued[*events.ContactErased](t, env, systemevent.ContactErased)
	erasedContacts := lo.Map(erased, func(e *events.ContactErased, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactJcSmsTessID}, erasedContacts)
	hash := erased[0].PhoneHash
	sum := sha256.Sum256([]byte(number))
	assert.Equal(t, hex.EncodeToString(sum[:]), hash, "the Erasure record holds the phone's hash, its lowercase hex SHA-256 (ADR 0045)")
	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.SMS), unsubscribe.Destination(hash)).OnlyX(ctx)
	assert.Nil(t, optOut.ContactID, "the opt-out stays, by the hash, detached")
	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(hash)).OnlyX(ctx)
	assert.Nil(t, suppressed.ContactID, "the Suppression stays, by the hash, detached")
	// The Suppression is lifted, to see the opt-out refuse on its own.
	// test writes: lifting the Suppression is the transition under test: the opt-out the hash keeps must refuse on its own afterwards
	require.NoError(t, testhelper.Module[*suppressions.Module](env).Remove(ctx, s, suppressed.ID))

	// The person is imported again with the same phone and a fresh Confirmation: no text goes.
	// test writes: the person imported again with the same phone is the step after the Erasure the test asserts: the number is still refused though a Contact has it again
	again, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JcSmsID, apitokens.ScopeContactsWrite)).ContactsCreate(ctx, &externalapi.CreateContactInput{
		Phone: externalapi.NewOptNilString(number),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	// test writes: the fresh Confirmation of the number the person is imported with again is the change under test: with it the
	// number is eligible but for the opt-out the hash keeps.
	confirmSMSIn(t, env, fixtures.JcSmsID, number)
	dec, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	reached := s.Contact().Query().Where(contact.ID(testhelper.Key(again.Response.ID)),
		eligibility.Audience(eligibility.PhoneDestination(), eligibility.Marketing(sendingsource.Broadcasts()))).ExistX(ctx)
	assert.False(t, reached, "a Broadcast skips it")
	trigger := triggerOf(t, env, automationID)
	// test writes: the entry of the re-imported Contact is the operation under test: its Enrollment is made only now, after the
	// Erasure, so it texts a number whose opt-out the hash keeps.
	err = testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, s, automations.OnEventInput{
		ContactID: testhelper.Key(again.Response.ID), Event: automations.Event{Action: trigger, OccurredAt: time.Now()},
	})
	require.NoError(t, err)
	runSteps(t, env)
	inbox := textRecipients(env)
	assert.Equal(t, []string{number}, inbox, "the number is still opted out")

	// Its START lifts the opt-out the hash keeps.
	textIn(t, env, account, "SM0303", number, "START")
	dec, err = eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.True(t, dec.Eligible, dec.Reason)
}

// The time an erased person stopped is kept by the number's hash, as their opt-out is (ADR 0154):
// a START that occurred before that stop, delivered after the Erasure, lifts nothing.
func TestAStartOlderThanAnErasedPersonsStopLiftsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	number := fixtures.ContactTexterPhone
	stopped := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, env.Bus.Publish(ctx, &events.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: number, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: stopped,
	}))

	eraseContact(t, env, fixtures.ContactTexterID)

	assertNothingNames(t, env, number)
	require.NoError(t, env.Bus.Publish(ctx, &events.SmsStartObserved{
		WorkspaceID: fixtures.AcmeID, Phone: number, DedupID: "start", ObservedAt: stopped.Add(-time.Minute),
	}))
	dec, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	stamps := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(number)).IDsX(ctx)
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	assert.Empty(t, stamps, "the START is compared with the stamp kept by the hash, and writes no number")
}

// The stamp of a number the Contact stopped and no longer has, and the Event of a START that came
// late on it, are erased with the Contact like its opt-out: by the number's hash, or not at all.
func TestErasingAContactHashesTheStampOfANumberItHadBefore(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const former = "+14155559151" // the number of UnsubscribeJbMovedFormerNumber, which the Contact no longer has
	stopped := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	eraseContactIn(t, env, fixtures.JcSmsID, fixtures.ContactJbMovedTexterID)

	plain := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(former)).IDsX(ctx)
	kept := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(phone.Hash(former))).OnlyX(ctx)
	naming := env.Unscoped.Event.Query().Where(event.Phone(former)).IDsX(ctx)
	assert.Empty(t, plain, "no consent stamp by the number")
	require.NotNil(t, kept.OptOutOccurredAt, "the time of the stop stays, by the hash")
	assert.True(t, stopped.Equal(*kept.OptOutOccurredAt), "the time of the stop stays, by the hash")
	assert.Empty(t, naming, "no Event, the superseded START's included, names the number")
}

// A Confirmation recorded for a number before any Contact had it names no Contact; erasing the
// Contact that later took the number removes it and its sms.confirmed proof too. Fixtures:
// ConfirmationJcSmsContactless and its proof EventJcSmsContactlessConfirmed hold the number, no Contact does.
func TestErasingAContactRemovesTheConsentItsNumberGaveBeforeItWasAContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.JcSmsTwilio(t)
	const number = "+14155550177"
	textIn(t, env, account, "SM0401", number, "START")
	// test writes: the Contact taking the number after its consent was recorded contactless is the step the Erasure test needs: erasing it must remove that consent and its proof too
	created, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JcSmsID, apitokens.ScopeContactsWrite)).ContactsCreate(ctx, &externalapi.CreateContactInput{
		Phone: externalapi.NewOptNilString(number),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	consent := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(number)).OnlyX(ctx)
	require.Nil(t, consent.ContactID, "recorded before the Contact")
	contactless := env.Unscoped.Event.Query().Where(event.Phone(number), event.ContactIDIsNil()).
		Order(event.ByAction()).Select(event.FieldAction).StringsX(ctx)
	// The START records the number's consent again (channelstop's StartSMSIn), as the Confirmation did.
	require.Equal(t, []string{systemevent.SmsConfirmed, systemevent.SmsConfirmed}, contactless)

	eraseContactIn(t, env, fixtures.JcSmsID, testhelper.Key(created.Response.ID))

	assertNothingNames(t, env, number)
}

// reimport creates a Contact with number again in the Workspace ws, as an import after an Erasure
// does, with a fresh SMS Confirmation, and returns its id.
func reimport(t *testing.T, env *testhelper.TestEnv, ws int64, number string) int64 {
	t.Helper()
	// test writes: the person coming back with the number the Erasure just freed is what the callers assert: the hash's refusals must apply to the new Contact
	created, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, ws, apitokens.ScopeContactsWrite)).ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Phone: externalapi.NewOptNilString(number),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	// test writes: the person coming back with the number the Erasure just freed is the operation under test, and a Contact cannot hold the
	// number in a fixture beside the Contact the Erasure erases; the fresh SMS Confirmation is what the import brings.
	confirmSMSIn(t, env, ws, number)
	return testhelper.Key(created.Response.ID)
}

// eraseContactIn is eraseContact for a Contact of the Workspace ws.
func eraseContactIn(t *testing.T, env *testhelper.TestEnv, ws, contactID int64) {
	t.Helper()
	// test writes: the Erasure of the Contact is the operation under test: the callers assert what it removes and what it keeps by the hash
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), env.DB.Scoped(ws),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contacterasure.RequesterAPIToken}))
}

// A number suppressed again after its Contact's Erasure has two Suppressions: the one by its hash
// the Erasure left and the new one. Lifting the new one lifts the hashed one too, so the number
// can be texted again.
func TestLiftingTheSuppressionOfANumberThatCameBackLiftsItsErasedTwin(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.ErasedID)
	number := fixtures.ContactErasedTexterPhone
	eraseContactIn(t, env, fixtures.ErasedID, fixtures.ContactErasedTexterID)
	reimport(t, env, fixtures.ErasedID, number)
	// test writes: suppressing the number again after the Erasure is the step under test: a second Suppression stands beside the hashed one the Erasure left
	again, err := testhelper.Module[*suppressions.Module](env).AddManual(ctx, s, channels.SMS, number)
	require.NoError(t, err)
	before, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)

	// test writes: lifting the new Suppression is the operation under test: it must lift the hashed twin too so the number can be texted again
	require.NoError(t, testhelper.Module[*suppressions.Module](env).Remove(ctx, s, again.ID))

	after, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.Suppressed, before.Reason)
	assert.True(t, after.Eligible, after.Reason)
	standing := s.Suppression().Query().Where(entsuppression.ChannelEQ(channels.SMS),
		entsuppression.DestinationIn(number, phone.Hash(number)), entsuppression.LiftedAtIsNil()).IDsX(ctx)
	assert.Empty(t, standing, "neither the number's nor its hash's Suppression stands")
}

// The export of a Contact that took back an erased person's number lists the refusals the hash
// keeps, since they refuse its texts too.
func TestTheExportOfAContactWithAnErasedNumberListsTheRefusalsItsHashKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	number := fixtures.ContactErasedExporterPhone
	eraseContactIn(t, env, fixtures.ErasedID, fixtures.ContactErasedExporterID)
	id := reimport(t, env, fixtures.ErasedID, number)

	// test writes: the export of the reimported Contact is the operation under test: it must list the refusals its number's hash keeps
	res, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ErasedID, apitokens.ScopeContactsExport)).ContactExportsCreate(ctx, &externalapi.ContactExportInput{ID: externalapi.NewOptEntityId(testhelper.EID[externalapi.EntityId](id))}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)

	exported, ok := res.(*externalapi.ContactExportsCreateOKApplicationOctetStreamHeaders)
	require.Truef(t, ok, "got %T", res)
	raw, err := io.ReadAll(exported.Response)
	require.NoError(t, err)
	var doc externalapi.ContactExportDocument
	require.NoError(t, doc.Decode(jx.DecodeBytes(raw)), string(raw))
	stops := lo.Map(doc.Unsubscribes, func(u externalapi.ContactExportUnsubscribe, _ int) string { return u.Channel + ":" + u.Destination })
	exportedSuppressions := lo.Map(doc.Suppressions, func(u externalapi.ContactExportSuppression, _ int) string { return u.Channel + ":" + u.Destination })
	assert.Equal(t, []string{"sms:" + phone.Hash(number)}, stops)
	assert.Equal(t, []string{"sms:" + phone.Hash(number)}, exportedSuppressions)
}
