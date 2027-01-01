package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

// The user ids of Chatline's fixture keys, and ids no row holds.
const (
	whatsAppUserID      = "US.48410000000000000001" // Tess's
	waitingUserID       = "US.48410000000000000002" // a STOP waits under it, no number known
	movedUserID         = "US.48410000000000000003" // Frank's, on a number that is not his phone
	waitingOfContact    = "US.48410000000000000004" // a Contact's, its number unknown, a STOP waiting
	silentUserID        = "US.48410000000000000005" // a Contact's, its number unknown, nothing waiting
	erasedUserID        = "US.48410000000000000006" // an erased number's, opted out
	stoppedUserID       = "US.48410000000000000008"
	buttonStoppedUserID = "US.48410000000000000007"
	returnedUserID      = "US.48410000000000000010" // an erased number's, its opt-out lifted
	movedStoppedUserID  = "US.48410000000000000011" // opted out on the number the Contact moved to
	unknownUserID       = "US.13491208655302741918"
	whatsAppNewUserID   = "US.10230984751029384756"
	whatsAppNewNumber   = "+12195555358"
)

// deliveredToUser is the delivered status of Chatline's message to Dana, which names the person's
// user id.
func deliveredToUser(userID string) string {
	return statusWebhook("wamid.chat-2", "delivered", map[string]any{"recipient_user_id": userID})
}

// textByUserID is a message that comes without the sender's number (ADR 0155).
func textByUserID(id, userID, text, at string) string {
	return messageFrom(map[string]any{
		"from_user_id": userID, "id": id, "timestamp": at, "type": "text", "text": map[string]any{"body": text},
	})
}

// textWithBoth is a message that carries the sender's number and user id.
func textWithBoth(id, number, userID, text, at string) string {
	return messageFrom(map[string]any{
		"from": number[1:], "from_user_id": userID, "id": id, "timestamp": at, "type": "text", "text": map[string]any{"body": text},
	})
}

func preferenceByUserID(userID, choice, at string) string {
	return userPreferences(firstWhatsAppNumber, map[string]any{"user_id": userID}, choice, at)
}

func numberChangedWebhook(id string) string {
	return messageFrom(map[string]any{
		"from": whatsAppRecipient[1:], "id": id, "timestamp": inMinutes(1), "type": "system", "system": map[string]any{
			"type": "user_changed_number", "wa_id": whatsAppNewNumber[1:], "user_id": whatsAppNewUserID, "previous_user_id": whatsAppUserID,
		},
	})
}

func userIDChangedWebhook(id string) string {
	return messageFrom(map[string]any{
		"id": id, "timestamp": inMinutes(1), "type": "system", "system": map[string]any{
			"type": "user_changed_user_id", "user_id": whatsAppNewUserID, "previous_user_id": whatsAppUserID,
		},
	})
}

// optedOutOf says whether an opt-out on WhatsApp stands for the Destination in the Workspace.
func (e whatsAppEnv) optedOutOf(t *testing.T, destination string) bool {
	t.Helper()
	found, err := e.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(e.workspace), unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.Destination(destination)).Exist(t.Context())
	require.NoError(t, err)
	return found
}

// erase erases the Chatline Contact.
func (e whatsAppEnv) erase(t *testing.T, contactID int64) {
	t.Helper()
	// test writes: the Erasure is the operation under test.
	err := e.c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(contactID)})
	require.NoError(t, err)
}

// keysOf are the Destinations userID is keyed to, one row or none: "" for an id with no number.
func (e whatsAppEnv) keysOf(t *testing.T, userID string) []string {
	t.Helper()
	rows, err := e.Unscoped.WhatsAppUserKey.Query().
		Where(whatsappuserkey.WorkspaceID(e.workspace), whatsappuserkey.WhatsappUserID(userID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(k *ent.WhatsAppUserKey, _ int) string { return lo.FromPtr(k.Destination) })
}

// waitingUnder are the kinds of what waits under the id for its number.
func (e whatsAppEnv) waitingUnder(t *testing.T, userID string) []string {
	t.Helper()
	rows, err := e.Unscoped.WhatsAppUserKey.Query().
		Where(whatsappuserkey.WorkspaceID(e.workspace), whatsappuserkey.WhatsappUserID(userID)).All(t.Context())
	require.NoError(t, err)
	return lo.FlatMap(rows, func(k *ent.WhatsAppUserKey, _ int) []string {
		return lo.Map(k.Waiting, func(w whatsappobservation.Waiting, _ int) string { return string(w.Kind) })
	})
}

func (e whatsAppEnv) phonesOf(t *testing.T, contactID int64) []string {
	t.Helper()
	rows, err := e.Unscoped.Contact.Query().Where(contact.ID(contactID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.Phone) })
}

func TestExternalWhatsAppAStopByUserIDAloneOptsOutTheKeyedNumber(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.stop", whatsAppUserID, "STOP", inMinutes(2)))

	optedOut := env.optedOutOf(t, fixtures.ContactChatlineTessPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.True(t, optedOut)
}

func TestExternalWhatsAppAStopWaitsUnderAnUnknownUserID(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.stop", unknownUserID, "STOP", inMinutes(1)))

	waiting, keyed := env.waitingUnder(t, unknownUserID), env.keysOf(t, unknownUserID)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{"stop"}, waiting)
	assert.Equal(t, []string{""}, keyed)
}

// What waits applies once the id is keyed, to Dana's number here, unless a later START stands over
// it (ADR 0154).
func TestExternalWhatsAppAWaitingStopAppliesWhenTheIDIsKeyed(t *testing.T) {
	for name, tc := range map[string]struct {
		body     string
		optedOut bool
	}{
		"by a delivered status": {deliveredToUser(waitingUserID), true},
		"by a text":             {textWithBoth("wamid.next", fixtures.ContactChatlineDanaPhone, waitingUserID, "Thanks", inMinutes(2)), true},
		"under a later START":   {textWithBoth("wamid.next", fixtures.ContactChatlineDanaPhone, waitingUserID, "START", inMinutes(2)), false},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, tc.body)

			keyed, optedOut := env.keysOf(t, waitingUserID), env.optedOutOf(t, fixtures.ContactChatlineDanaPhone)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, []string{fixtures.ContactChatlineDanaPhone}, keyed)
			assert.Equal(t, tc.optedOut, optedOut)
		})
	}
}

// A preference by a user id alone changes the consent of the keyed number, and a resume is no
// consent: nothing confirms the number anew.
func TestExternalWhatsAppPreferencesByUserIDAloneChangeTheConsent(t *testing.T) {
	for name, tc := range map[string]struct {
		userID, choice, number string
		optedOut               bool
	}{
		"stop":   {whatsAppUserID, "stop", fixtures.ContactChatlineTessPhone, true},
		"resume": {buttonStoppedUserID, "resume", fixtures.ContactChatlineButtonStoppedPhone, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.postToApp(t, preferenceByUserID(tc.userID, tc.choice, inMinutes(2)))

			optedOut, confirmed := env.optedOutOf(t, tc.number), env.StoredEvents(t, systemevent.WhatsappConfirmed)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, tc.optedOut, optedOut)
			assert.Empty(t, confirmed)
		})
	}
}

func TestExternalWhatsAppAMessageOfAnUnknownUserIDBindsToNobody(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.hello", unknownUserID, "Hello", inMinutes(1)))

	received := env.StoredEvents(t, systemevent.WhatsappReceived)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, received)
}

// changedNumberEvents are the number change announced: the Contact and the two numbers.
func changedNumberEvents(t *testing.T, env whatsAppEnv) []string {
	t.Helper()
	return lo.Map(env.StoredEvents(t, systemevent.WhatsappNumberChanged), func(e *ent.Event, _ int) string {
		return fmt.Sprintf("%d %v %v", lo.FromPtr(e.ContactID), e.Properties["oldPhone"], e.Properties["newPhone"])
	})
}

// A changed number moves the key and announces the change; the Contact's phone stays, and the new
// number gets neither a Confirmation nor an opt-out.
func TestExternalWhatsAppAChangedNumberMovesTheKeyAndKeepsConsent(t *testing.T) {
	env := chatline(t)

	code := env.post(t, numberChangedWebhook("wamid.changed"))

	previous, keyed := env.keysOf(t, whatsAppUserID), env.keysOf(t, whatsAppNewUserID)
	changed, phones := changedNumberEvents(t, env), env.phonesOf(t, fixtures.ContactChatlineTessID)
	confirmed, err := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(whatsAppNewNumber)).Exist(t.Context())
	require.NoError(t, err)
	optedOut := env.optedOutOf(t, fixtures.ContactChatlineTessPhone)
	announced := queuedOf(t, env, map[string]any{"newPhone": whatsAppNewNumber}, systemevent.WhatsappNumberChanged)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, previous)
	assert.Equal(t, []string{whatsAppNewNumber}, keyed)
	assert.Equal(t, []string{fmt.Sprintf("%d %s %s", fixtures.ContactChatlineTessID, fixtures.ContactChatlineTessPhone, whatsAppNewNumber)}, changed)
	assert.Equal(t, []string{fixtures.ContactChatlineTessPhone}, phones)
	assert.False(t, confirmed)
	assert.False(t, optedOut)
	assert.Equal(t, []string{systemevent.WhatsappNumberChanged}, announced)
	newOptedOut := env.optedOutOf(t, whatsAppNewNumber)
	assert.False(t, newOptedOut)
}

// A STOP under the id of a number the Contact moved to is that number's, not the Contact's phone's.
func TestExternalWhatsAppAStopUnderAMovedIDIsTheNewNumbers(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.stop", movedUserID, "STOP", inMinutes(2)))

	moved, own := env.optedOutOf(t, fixtures.WhatsAppUserKeyChatlineFrankMovedDestination), env.optedOutOf(t, fixtures.ContactChatlineFrankPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.True(t, moved)
	assert.False(t, own)
}

func TestExternalWhatsAppAChangedUserIDAloneEndsTheKey(t *testing.T) {
	env := chatline(t)

	code := env.post(t, userIDChangedWebhook("wamid.changed"))

	previous, keyed := env.keysOf(t, whatsAppUserID), env.keysOf(t, whatsAppNewUserID)
	changed, phones := changedNumberEvents(t, env), env.phonesOf(t, fixtures.ContactChatlineTessID)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, previous)
	assert.Equal(t, []string{""}, keyed)
	assert.Equal(t, []string{fmt.Sprintf("%d %s <nil>", fixtures.ContactChatlineTessID, fixtures.ContactChatlineTessPhone)}, changed)
	assert.Equal(t, []string{fixtures.ContactChatlineTessPhone}, phones)
}

func TestExternalWhatsAppAStopUnderAnIDWithNoNumberWaits(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.stop", silentUserID, "STOP", inMinutes(2)))

	waiting, optedOut := env.waitingUnder(t, silentUserID), env.optedOutOf(t, fixtures.ContactChatlineSilentPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{"stop"}, waiting)
	assert.False(t, optedOut)
}

// A message with both a number and an id teaches the number, and what waited is that number's.
func TestExternalWhatsAppAMessageWithBothTeachesAChangedIDItsNumber(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textWithBoth("wamid.both", whatsAppNewNumber, waitingOfContact, "Hello", inMinutes(3)))

	keyed := env.keysOf(t, waitingOfContact)
	moved, own := env.optedOutOf(t, whatsAppNewNumber), env.optedOutOf(t, fixtures.ContactChatlineWaitingPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{whatsAppNewNumber}, keyed)
	assert.True(t, moved)
	assert.False(t, own)
}

// An Erasure deletes the key without recording an opt-out, keeps it by the number's hash for an
// opt-out that stands, and keeps one with no number only for the opt-out that waits under it.
func TestExternalWhatsAppErasureOfAKey(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID int64
		userID    string
		kept      []string
		number    string
		optedOut  bool
	}{
		"no opt-out": {
			contactID: fixtures.ContactChatlineTessID, userID: whatsAppUserID, kept: []string{},
			number: fixtures.ContactChatlineTessPhone,
		},
		"an opt-out": {
			contactID: fixtures.ContactChatlineStoppedID, userID: stoppedUserID, kept: []string{phone.Hash(fixtures.ContactChatlineStoppedPhone)},
			number: phone.Hash(fixtures.ContactChatlineStoppedPhone), optedOut: true,
		},
		"the number the Contact moved to": {
			contactID: fixtures.ContactChatlineFrankID, userID: movedUserID, kept: []string{},
			number: fixtures.WhatsAppUserKeyChatlineFrankMovedDestination,
		},
		"an opt-out of the number the Contact moved to": {
			contactID: fixtures.ContactChatlineMovedID, userID: movedStoppedUserID,
			kept:   []string{phone.Hash(fixtures.WhatsAppUserKeyChatlineMovedStoppedDestination)},
			number: phone.Hash(fixtures.WhatsAppUserKeyChatlineMovedStoppedDestination), optedOut: true,
		},
		"an opt-out that waits": {
			contactID: fixtures.ContactChatlineWaitingID, userID: waitingOfContact, kept: []string{""},
			number: fixtures.ContactChatlineWaitingPhone,
		},
		"nothing waits": {
			contactID: fixtures.ContactChatlineSilentID, userID: silentUserID, kept: []string{},
			number: fixtures.ContactChatlineSilentPhone,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			env.erase(t, tc.contactID)

			kept, optedOut := env.keysOf(t, tc.userID), env.optedOutOf(t, tc.number)
			assert.ElementsMatch(t, tc.kept, kept)
			assert.Equal(t, tc.optedOut, optedOut)
		})
	}
}

// The id of an erased number still names it: a START and a STOP under it change what the hash keeps.
func TestExternalWhatsAppTheIDOfAnErasedNumberStillNamesIt(t *testing.T) {
	for name, tc := range map[string]struct {
		userID, text, hashed string
		optedOut             bool
	}{
		"START": {erasedUserID, "START", phone.Hash("+14155554899"), false},
		"STOP":  {returnedUserID, "STOP", phone.Hash("+14155554898"), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, textByUserID("wamid.text", tc.userID, tc.text, inMinutes(3)))

			optedOut := env.optedOutOf(t, tc.hashed)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, tc.optedOut, optedOut)
		})
	}
}

func TestExternalWhatsAppAMessageWithoutANumberIsRecorded(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textByUserID("wamid.reply", whatsAppUserID, "Yes please", inMinutes(2)))

	numberless, err := env.Unscoped.IntegrationProviderState.Query().
		Where(integrationproviderstate.IntegrationID(fixtures.IntegrationChatlineFirstSenderID), integrationproviderstate.NumberlessMessageAtNotNil()).
		Exist(t.Context())
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, code)
	assert.True(t, numberless)
}

func TestExternalWhatsAppMessagesWithoutANumberNeedAttention(t *testing.T) {
	env := chatline(t)

	report, err := env.c.AttentionGet(t.Context())

	require.NoError(t, err)
	about := lo.FilterMap(report.Items, func(i externalapi.AttentionItem, _ int) (externalapi.AttentionKind, bool) {
		return i.Kind, i.Kind == externalapi.AttentionKindIntegrationNumberlessMessages
	})
	assert.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindIntegrationNumberlessMessages}, about)
}

func TestExternalWhatsAppContactExportHoldsTheUserID(t *testing.T) {
	env := chatline(t)

	res, err := env.c.ContactDataExportsCreate(t.Context(),
		externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactChatlineTessID)})

	require.NoError(t, err)
	doc, _, _ := readExport(t, res)
	ids := lo.Map(doc.WhatsappUserIds, func(k externalapi.ContactExportWhatsappUserID, _ int) string { return k.WhatsappUserID })
	assert.Equal(t, []string{whatsAppUserID}, ids)
}

// The lookup of a Contact's phone counts the key of the number the Contact moved to.
func TestExternalWhatsAppPrivacyLookupCountsTheContactsUserIDs(t *testing.T) {
	env := chatline(t)

	// test writes: the lookup is the operation under test; it stores nothing.
	held, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SitePrivacyLookupsCreate(t.Context(),
		&siteapi.SitePrivacyLookupInput{Address: fixtures.ContactChatlineMovedPhone},
		siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID)})

	require.NoError(t, err)
	assert.Equal(t, int32(1), held.WhatsappUserIds)
}
