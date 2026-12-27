package eligibility_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The scenarios live in two fixture Workspaces: Tyrell keeps the default policy (confirmed
// opt-in off), Lumon requires it (ADR 0013). Both hold the same matrix of Contacts, one per
// opt-out state (fixtures/contacts.yml, "Eligibility matrix").

// inAudience reports whether the batch predicate keeps the Contact.
func inAudience(t *testing.T, env *testhelper.TestEnv, ws, contactID int64, mode eligibility.Mode) bool {
	t.Helper()
	ok, err := env.DB.Scoped(ws).Contact().Query().
		Where(contact.ID(contactID), eligibility.Audience(eligibility.EmailDestination(), mode)).
		Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// decide runs the point check for a destination in a Workspace.
func decide(t *testing.T, env *testhelper.TestEnv, ws int64, destination string, mode eligibility.Mode) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(ws), eligibility.CheckInput{Channel: channels.Email, Destination: destination, Mode: mode})
	require.NoError(t, err)
	return d
}

func TestCheckEligibleByDefault(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.AcmeID, "fresh@example.com", eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, d.Eligible)
	assert.Empty(t, d.Reason)
}

func TestCheckSuppressed(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.SuppressionTyrellSuppressedDestination, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, d.Eligible)
	assert.Equal(t, skipreason.Suppressed, d.Reason)
}

// A lifted Suppression no longer blocks, in a single check or in the contact predicate.
func TestLiftedSuppressionDoesNotBlock(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.AcmeID, fixtures.ContactLiftedEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, d.Eligible, "the fixture's lifted destination is mailable")
	kept := inAudience(t, env, fixtures.AcmeID, fixtures.ContactLiftedID, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, kept, "an audience keeps the contact of a lifted destination")
}

// Transactional sends (source "") skip the unsubscribe and confirmation layers.
func TestCheckTransactionalSkipsUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.TyrellMatrixUnsubEverythingEmail, eligibility.Transactional())
	assert.True(t, d.Eligible, "transactional skips unsubscribe layers")
}

// A suppressed destination is never sent to, transactional or not, even when it also opted out.
func TestCheckTransactionalRespectsSuppression(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.SuppressionTyrellTransactionalDestination, eligibility.Transactional())
	assert.False(t, d.Eligible)
	assert.Equal(t, skipreason.Suppressed, d.Reason)
}

func TestCheckUnsubscribedEverything(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.TyrellMatrixUnsubEverythingEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.UnsubscribedEverything, d.Reason)
}

func TestCheckUnsubscribedFromOneSourceOnly(t *testing.T) {
	env := testhelper.Setup(t)
	src := sendingsource.Automation(fixtures.AutomationTyrellMatrixID)

	fromSource := decide(t, env, fixtures.TyrellID, fixtures.TyrellMatrixUnsubAutomationEmail, eligibility.Marketing(src))
	assert.Equal(t, skipreason.UnsubscribedSource, fromSource.Reason)
	fromBroadcasts := decide(t, env, fixtures.TyrellID, fixtures.TyrellMatrixUnsubAutomationEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, fromBroadcasts.Eligible, "eligible for a different source")
}

func TestFreshPreferenceLinksRespectTheTelegramChannelOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.VantageID)
	chat := s.Binding().Query().
		Where(binding.ContactID(fixtures.VantageOptedOutEverythingID), binding.IntegrationID(fixtures.IntegrationVantageTelegramID)).
		OnlyX(t.Context())

	for _, tc := range []struct {
		channel     channels.Channel
		destination string
		want        eligibility.Decision
	}{
		{channels.Email, fixtures.VantageOptedOutEverythingEmail, eligibility.Decision{Eligible: true}},
		{channels.SMS, fixtures.VantageOptedOutEverythingPhone, eligibility.Decision{Eligible: true}},
		{channels.Telegram, chat.Destination, eligibility.Decision{Reason: skipreason.UnsubscribedEverything}},
	} {
		t.Run(string(tc.channel), func(t *testing.T) {
			got, err := eligibility.New().Check(t.Context(), s, eligibility.CheckInput{
				Channel: tc.channel, Destination: tc.destination, Mode: eligibility.Preference(),
			})
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// The confirmation gate (ADR 0013) is a no-op when the workspace does not require it: an
// address with no Confirmation is still eligible, and the batch predicate still
// matches it. This is the "confirmed-opt-in off ⇒ behavior unchanged" invariant.
func TestConfirmationGateNoopWhenOff(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.TyrellMatrixCleanEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, d.Eligible, "no confirmation required when the gate is off")
	kept := inAudience(t, env, fixtures.TyrellID, fixtures.TyrellMatrixCleanID, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, kept, "unconfirmed contact still in the audience when the gate is off")
}

// When the workspace requires confirmed opt-in, an unconfirmed address is blocked, via both
// the point Check and the batch Predicate.
func TestConfirmationGateBlocksUnconfirmed(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.LumonID, fixtures.LumonMatrixCleanEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, d.Eligible)
	assert.Equal(t, skipreason.NoConfirmation, d.Reason)
	kept := inAudience(t, env, fixtures.LumonID, fixtures.LumonMatrixCleanID, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, kept, "unconfirmed contact excluded from the audience")
}

// A confirmed address is mailable under the gate, via both the point Check and the Predicate.
func TestConfirmationGateAdmitsConfirmed(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.LumonID, fixtures.LumonMatrixConfirmedEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, d.Eligible)
	kept := inAudience(t, env, fixtures.LumonID, fixtures.LumonMatrixConfirmedID, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, kept, "confirmed contact included in the audience")
}

// Confirmation is the lowest-priority layer: a negative always dominates. A
// confirmed-but-suppressed address is still ineligible (and reports the negative).
func TestConfirmationDoesNotOverrideNegatives(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.LumonID, fixtures.LumonMatrixConfirmedSuppressedEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, d.Eligible)
	assert.Equal(t, skipreason.Suppressed, d.Reason, "negatives dominate the confirmation")
}

// Stored destinations are lower-cased; an address typed in another case and padded still matches.
func TestCheckFoldsCase(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, "  "+strings.ToUpper(fixtures.TyrellMatrixSuppressedEmail)+"  ", eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, d.Eligible, "input is normalized before lookup")
}

// A destination may have no Contact at all; Suppression still binds.
func TestCheckWorksWithoutAContact(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.TyrellID, fixtures.SuppressionTyrellNoContactDestination, eligibility.Transactional())
	assert.Equal(t, skipreason.Suppressed, d.Reason)
}

// matrixEligibility returns the emails of a Workspace's matrix Contacts that the point Check
// admits and that the batch Predicate keeps, for one source.
func matrixEligibility(t *testing.T, env *testhelper.TestEnv, ws int64, mode eligibility.Mode) (byCheck, byPredicate []string) {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(ws)
	contacts, err := s.Contact().Query().All(ctx)
	require.NoError(t, err)
	for _, c := range contacts {
		d, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.Email, Destination: c.Email.String(), Mode: mode})
		require.NoError(t, err)
		if d.Eligible {
			byCheck = append(byCheck, c.Email.String())
		}
	}
	kept, err := s.Contact().Query().Where(eligibility.Audience(eligibility.EmailDestination(), mode)).All(ctx)
	require.NoError(t, err)
	for _, c := range kept {
		byPredicate = append(byPredicate, c.Email.String())
	}
	return byCheck, byPredicate
}

// The batch Predicate and the point Check are two shapes of one rule. For every opt-out state
// and source they must agree, under both policies: this is the parity guarantee that replaced
// two hand-written copies of the layers. The expected audiences are stated, so a rule that
// drifts in both shapes at once fails too.
func TestPredicateAndCheckAgree(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		ws   int64
		mode eligibility.Mode
		want []string
	}{
		"gate off, transactional": {fixtures.TyrellID, eligibility.Transactional(), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubEverythingEmail, fixtures.TyrellMatrixUnsubBroadcastsEmail,
			fixtures.TyrellMatrixUnsubAutomationEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"gate off, broadcasts": {fixtures.TyrellID, eligibility.Marketing(sendingsource.Broadcasts()), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubAutomationEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"gate off, automation": {fixtures.TyrellID, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationTyrellMatrixID)), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubBroadcastsEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"gate on, transactional": {fixtures.LumonID, eligibility.Transactional(), []string{
			fixtures.LumonMatrixCleanEmail, fixtures.LumonMatrixUnsubEverythingEmail, fixtures.LumonMatrixUnsubBroadcastsEmail,
			fixtures.LumonMatrixUnsubAutomationEmail, fixtures.LumonMatrixConfirmedEmail,
		}},
		"gate on, broadcasts": {fixtures.LumonID, eligibility.Marketing(sendingsource.Broadcasts()), []string{fixtures.LumonMatrixConfirmedEmail}},
		"gate on, automation": {fixtures.LumonID, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationLumonMatrixID)), []string{fixtures.LumonMatrixConfirmedEmail}},
	} {
		byCheck, byPredicate := matrixEligibility(t, env, tc.ws, tc.mode)
		assert.ElementsMatch(t, tc.want, byCheck, "%s: point Check", name)
		assert.ElementsMatch(t, tc.want, byPredicate, "%s: batch Predicate", name)
	}
}

// A Binding is the opt-in of a Telegram Destination: a Workspace that requires confirmed opt-in asks
// no Confirmation of it, as it does of an email address (ADR 0077).
func TestCheckOnTelegramAsksNoConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	d, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.LumonID), eligibility.CheckInput{Channel: channels.Telegram, Destination: "70001", Mode: eligibility.Marketing(sendingsource.Broadcasts())})

	require.NoError(t, err)
	assert.True(t, d.Eligible)
	email := decide(t, env, fixtures.LumonID, "nobody@example.com", eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, email.Eligible, "email there does ask for one")
}

// smsMatrix returns the matrix phones of a Workspace that the point Check on sms admits and the
// phones of the Contacts the batch Predicate keeps, for one source.
func smsMatrix(t *testing.T, env *testhelper.TestEnv, ws int64, phones []string, source sendingsource.Source) (byCheck, byPredicate []string) {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(ws)
	for _, p := range phones {
		d, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: p, Mode: eligibility.Marketing(source)})
		require.NoError(t, err)
		if d.Eligible {
			byCheck = append(byCheck, p)
		}
	}
	kept, err := s.Contact().Query().Where(eligibility.Audience(eligibility.PhoneDestination(), eligibility.Marketing(source))).All(ctx)
	require.NoError(t, err)
	for _, c := range kept {
		byPredicate = append(byPredicate, *c.Phone)
	}
	return byCheck, byPredicate
}

// On sms a Confirmation is always required (ADR 0077): a number without one is not eligible whether
// the Workspace's confirmed-opt-in setting is on (Lumon) or off (Tyrell), one with a Confirmation is,
// and an opt-out of everything on sms blocks it. The point Check and the audience agree.
func TestSMSRequiresAConfirmationWhateverTheEmailSetting(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		ws     int64
		phones []string
		want   []string
	}{
		"gate off": {fixtures.TyrellID, []string{fixtures.TyrellMatrixCleanPhone, fixtures.TyrellMatrixUnsubEverythingPhone, fixtures.TyrellMatrixConfirmedPhone},
			[]string{fixtures.TyrellMatrixConfirmedPhone}},
		"gate on": {fixtures.LumonID, []string{fixtures.LumonMatrixCleanPhone, fixtures.LumonMatrixUnsubEverythingPhone, fixtures.LumonMatrixConfirmedPhone},
			[]string{fixtures.LumonMatrixConfirmedPhone}},
	} {
		byCheck, byPredicate := smsMatrix(t, env, tc.ws, tc.phones, sendingsource.Broadcasts())
		assert.ElementsMatch(t, tc.want, byCheck, "%s: point Check", name)
		assert.ElementsMatch(t, tc.want, byPredicate, "%s: batch Predicate", name)
	}
}

// The reasons a number is not eligible on sms: no Confirmation, or an opt-out of everything.
func TestSMSReasons(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.TyrellID)

	unconfirmed, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: fixtures.TyrellMatrixCleanPhone, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	optedOut, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: fixtures.TyrellMatrixUnsubEverythingPhone, Mode: eligibility.Marketing(sendingsource.Automation(7))})
	require.NoError(t, err)

	assert.Equal(t, skipreason.NoConfirmation, unconfirmed.Reason)
	assert.Equal(t, skipreason.UnsubscribedEverything, optedOut.Reason)
}

// bindingAudience returns the Contacts of Lacuna that the batch Predicate keeps on a Channel of
// Bindings, reached through the Integration's Bindings, for one source.
func bindingAudience(t *testing.T, env *testhelper.TestEnv, integrationID int64, mode eligibility.Mode) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(fixtures.LacunaID).Contact().Query().
		Where(eligibility.Audience(eligibility.BindingDestination(channels.Telegram, integrationID), mode)).
		IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// On a Channel of Bindings a Contact is reached at each of its own Bindings on the Integration, each
// one checked on its own (ADR 0075): Lacuna's bot reaches Tia (two chats), Ben, Fay and Eve, not
// Sid, whose one chat stopped Broadcasts, nor Cal, who is on the other bot only, nor the texters, who have no Binding at all. A transactional send ignores
// Sid's opt-out, and an Integration of 0 reaches nobody.
func TestBindingAudienceReachesTheContactsBoundOnTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		integration int64
		mode        eligibility.Mode
		want        []int64
	}{
		"broadcasts on the bot": {fixtures.IntegrationLacunaTelegramID, eligibility.Marketing(sendingsource.Broadcasts()), []int64{
			fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaFayID, fixtures.ContactLacunaEveID,
		}},
		"transactional on the bot": {fixtures.IntegrationLacunaTelegramID, eligibility.Transactional(), []int64{
			fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaFayID, fixtures.ContactLacunaEveID,
			fixtures.ContactLacunaStoppedID,
		}},
		"broadcasts on the other bot": {fixtures.IntegrationLacunaOtherTelegramID, eligibility.Marketing(sendingsource.Broadcasts()), []int64{fixtures.ContactLacunaOtherBotID}},
		"no Integration":              {0, eligibility.Marketing(sendingsource.Broadcasts()), nil},
	} {
		got := bindingAudience(t, env, tc.integration, tc.mode)

		assert.ElementsMatch(t, tc.want, got, name)
	}
}

// An erased Contact's opt-out on sms is kept under the hash of the number (ADR 0021), so it still
// refuses the number when it comes back, in the point Check and in the audience alike.
func TestSMSOptOutKeptUnderTheNumbersHashStillBlocks(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.DomHashedID)

	d, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: fixtures.HashedOptedOutPhone, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	byCheck, byPredicate := smsMatrix(t, env, fixtures.DomHashedID,
		[]string{fixtures.HashedOptedOutPhone, fixtures.HashedConfirmedPhone}, sendingsource.Broadcasts())

	assert.Equal(t, skipreason.UnsubscribedEverything, d.Reason)
	assert.Equal(t, []string{fixtures.HashedConfirmedPhone}, byCheck)
	assert.Equal(t, []string{fixtures.HashedConfirmedPhone}, byPredicate)
}

// A confirmation email is checked in the mode of who asked for it (ADR 0013): asked by the Workspace
// it respects Suppression and an opt-out of everything, asked by the person only Suppression. Neither
// asks for a Confirmation, which it is sent to obtain, nor reads a per-source opt-out. The point check
// and the audience agree, in a Workspace that requires confirmed opt-in.
func TestConfirmationModes(t *testing.T) {
	env := testhelper.Setup(t)

	cases := map[string]struct {
		mode eligibility.Mode
		want map[string]skipreason.Reason
	}{
		"asked by the Workspace": {eligibility.ConfirmationByWorkspace(), map[string]skipreason.Reason{
			fixtures.LumonMatrixCleanEmail:           "",
			fixtures.LumonMatrixUnsubBroadcastsEmail: "",
			fixtures.LumonMatrixUnsubEverythingEmail: skipreason.UnsubscribedEverything,
			fixtures.LumonMatrixSuppressedEmail:      skipreason.Suppressed,
		}},
		"asked by the person": {eligibility.ConfirmationByPerson(), map[string]skipreason.Reason{
			fixtures.LumonMatrixCleanEmail:           "",
			fixtures.LumonMatrixUnsubBroadcastsEmail: "",
			fixtures.LumonMatrixUnsubEverythingEmail: "",
			fixtures.LumonMatrixSuppressedEmail:      skipreason.Suppressed,
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for address, reason := range tc.want {
				wantEligible := reason == ""
				d := decide(t, env, fixtures.LumonID, address, tc.mode)
				kept, err := env.DB.Scoped(fixtures.LumonID).Contact().Query().
					Where(contact.Email(emailaddress.Address(address)), eligibility.Audience(eligibility.EmailDestination(), tc.mode)).
					Exist(t.Context())
				require.NoError(t, err)
				assert.Equal(t, reason, d.Reason, address)
				assert.Equal(t, wantEligible, d.Eligible, address)
				assert.Equal(t, wantEligible, kept, "the audience agrees for %s", address)
			}
		})
	}
}

// A Mode no constructor made names no rule: the check refuses it and the audience keeps nobody.
func TestZeroModeFailsClosed(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.TyrellID),
		eligibility.CheckInput{Channel: channels.Email, Destination: fixtures.TyrellMatrixCleanEmail})
	require.ErrorContains(t, err, "no mode of send-eligibility given")
	kept, err := env.DB.Scoped(fixtures.TyrellID).Contact().Query().
		Where(eligibility.Audience(eligibility.EmailDestination(), eligibility.Mode{})).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

// broadcastReach is the Contacts of a Workspace the Broadcast audience of a Channel keeps, in order.
func broadcastReach(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, integrationID int64) []int64 {
	t.Helper()
	reached, err := eligibility.BroadcastAudience(ch, integrationID, 0, false)
	require.NoError(t, err)
	ids, err := env.DB.Scoped(ws).Contact().Query().Where(reached).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// A Broadcast reaches, on each Channel, the Contacts with an eligible Destination there from the
// "broadcasts" source: Tyrell's addresses and its confirmed number, Lacuna's chats of the bot named.
func TestTheBroadcastAudienceOfEachChannelReachesItsEligibleContacts(t *testing.T) {
	env := testhelper.Setup(t)

	email := broadcastReach(t, env, fixtures.TyrellID, channels.Email, 0)
	sms := broadcastReach(t, env, fixtures.TyrellID, channels.SMS, 0)
	telegram := broadcastReach(t, env, fixtures.LacunaID, channels.Telegram, fixtures.IntegrationLacunaTelegramID)
	otherBot := broadcastReach(t, env, fixtures.LacunaID, channels.Telegram, fixtures.IntegrationLacunaOtherTelegramID)

	assert.ElementsMatch(t, []int64{fixtures.TyrellMatrixCleanID, fixtures.TyrellMatrixUnsubAutomationID, fixtures.TyrellMatrixConfirmedID}, email)
	assert.Equal(t, []int64{fixtures.TyrellMatrixConfirmedID}, sms)
	assert.ElementsMatch(t, []int64{
		fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaFayID, fixtures.ContactLacunaEveID,
	}, telegram)
	assert.Equal(t, []int64{fixtures.ContactLacunaOtherBotID}, otherBot)
}

// A Channel with no Destination of its own has no Broadcast audience.
func TestTheBroadcastAudienceOfAChannelWithoutADestinationIsRefused(t *testing.T) {
	audience, err := eligibility.BroadcastAudience(channels.Channel("fax"), 0, 0, false)

	require.ErrorContains(t, err, `channel "fax" has no destination`)
	assert.Nil(t, audience)
}

// The audience over several Integrations of a Channel keeps a Contact bound on any of them once, the
// Contacts bound on none of them not at all.
func TestAnyBindingDestinationReachesTheContactsBoundOnAnyOfTheIntegrations(t *testing.T) {
	env := testhelper.Setup(t)
	mode := eligibility.Marketing(sendingsource.Broadcasts())
	reach := func(ids ...int64) []int64 {
		got, err := env.DB.Scoped(fixtures.LacunaID).Contact().Query().
			Where(eligibility.Audience(eligibility.AnyBindingDestination(channels.Telegram, ids), mode)).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
		require.NoError(t, err)
		return got
	}

	both := reach(fixtures.IntegrationLacunaTelegramID, fixtures.IntegrationLacunaOtherTelegramID)
	none := reach()

	assert.ElementsMatch(t, []int64{
		fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaFayID, fixtures.ContactLacunaEveID,
		fixtures.ContactLacunaOtherBotID,
	}, both)
	assert.Empty(t, none)
}

// A Channel no rule names asks for a Confirmation, and a number's or address's own on another Channel
// does not give it: the check is closed until the rule is written.
func TestACheckOnAChannelNoRuleNamesAsksForAConfirmation(t *testing.T) {
	env := testhelper.Setup(t)

	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.TyrellID), eligibility.CheckInput{
		Channel: channels.Channel("fax"), Destination: fixtures.TyrellMatrixConfirmedEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})

	require.NoError(t, err)
	assert.False(t, d.Eligible)
	assert.Equal(t, skipreason.NoConfirmation, d.Reason)
}

// unconfirmedMailable is the Contacts of a Workspace UnconfirmedMailable keeps.
func unconfirmedMailable(t *testing.T, env *testhelper.TestEnv, ws int64) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(ws).Contact().Query().Where(eligibility.UnconfirmedMailable()).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// Turning confirmed opt-in on grandfathers the addresses that are mailable and hold no Confirmation:
// not the confirmed ones, nor the suppressed ones, nor those that opted out of everything, but those
// that opted out of one source only. It reads the stores, never the Workspace's policy, so it holds
// whether the Workspace requires confirmed opt-in already (Lumon) or not (Tyrell).
func TestUnconfirmedMailableIsTheMailableAddressesWithoutAConfirmation(t *testing.T) {
	env := testhelper.Setup(t)

	tyrell := unconfirmedMailable(t, env, fixtures.TyrellID)
	lumon := unconfirmedMailable(t, env, fixtures.LumonID)

	assert.ElementsMatch(t, []int64{fixtures.TyrellMatrixCleanID, fixtures.TyrellMatrixUnsubAutomationID, fixtures.TyrellMatrixUnsubBroadcastsID}, tyrell)
	assert.ElementsMatch(t, []int64{fixtures.LumonMatrixCleanID, fixtures.LumonMatrixUnsubAutomationID, fixtures.LumonMatrixUnsubBroadcastsID}, lumon)
}

// A Contact in the Control group is as mailable as one outside it: the group is about marketing
// messages, not about the address.
func TestUnconfirmedMailableKeepsTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)

	mailable := unconfirmedMailable(t, env, fixtures.ControlledID)

	assert.Equal(t, []int64{fixtures.ContactControlledMemberID, fixtures.ContactControlledOutsiderID}, mailable)
}

// The module is built.
func TestNewBuildsTheModule(t *testing.T) {
	assert.NotNil(t, eligibility.New())
}

// A marketing message may be covered by several Sending sources (ADR 0276): an opt-out of any of
// them blocks it and an opt-out of another does not, and the point Check and the batch audience
// agree on every row, with one source and with two.
func TestAnOptOutOfAnySourceCoveringTheMessageBlocks(t *testing.T) {
	env := testhelper.Setup(t)
	matrix := sendingsource.Automation(fixtures.AutomationTyrellMatrixID)
	third := sendingsource.Automation(fixtures.AutomationTyrellMatrixID + 1)

	for name, tc := range map[string]struct {
		mode eligibility.Mode
		want []string
	}{
		"broadcasts alone": {eligibility.Marketing(sendingsource.Broadcasts()), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubAutomationEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"the automation alone": {eligibility.Marketing(matrix), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubBroadcastsEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"broadcasts and the automation": {eligibility.Marketing(sendingsource.Broadcasts(), matrix), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"the automation and broadcasts": {eligibility.Marketing(matrix, sendingsource.Broadcasts()), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
		"broadcasts and a third source": {eligibility.Marketing(sendingsource.Broadcasts(), third), []string{
			fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixUnsubAutomationEmail, fixtures.TyrellMatrixConfirmedEmail,
		}},
	} {
		byCheck, byPredicate := matrixEligibility(t, env, fixtures.TyrellID, tc.mode)
		assert.ElementsMatch(t, tc.want, byCheck, "%s: point Check", name)
		assert.ElementsMatch(t, tc.want, byPredicate, "%s: batch Predicate", name)
	}
}

// The first source scopes the unsubscribe link, and every source can block the email.
func TestAutomationMarketingUsesTheTopicForLinksAndHonorsBothSources(t *testing.T) {
	topic := sendingsource.Topic(fixtures.TopicScopedEmailExitID)
	covered := sendingsource.Automation(fixtures.AutomationScopedExitCoveredID)
	own := sendingsource.Automation(fixtures.AutomationScopedExitNoTopicID)

	withTopic := eligibility.AutomationMarketing(fixtures.AutomationScopedExitCoveredID, fixtures.TopicScopedEmailExitID)
	assert.Equal(t, topic, withTopic.Source())
	assert.Equal(t, []sendingsource.Source{topic, covered}, withTopic.Covering())

	withoutTopic := eligibility.AutomationMarketing(fixtures.AutomationScopedExitNoTopicID, 0)
	assert.Equal(t, own, withoutTopic.Source())
	assert.Equal(t, []sendingsource.Source{own}, withoutTopic.Covering())
}

// A marketing check needs a source: none, or a zero one among those given, is an error.
func TestAMarketingCheckWithNoSourceIsAnError(t *testing.T) {
	env := testhelper.Setup(t)

	for name, mode := range map[string]eligibility.Mode{
		"none":                   eligibility.Marketing(sendingsource.Source{}),
		"a zero one beside real": eligibility.Marketing(sendingsource.Broadcasts(), sendingsource.Source{}),
	} {
		_, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.TyrellID),
			eligibility.CheckInput{Channel: channels.Email, Destination: fixtures.TyrellMatrixCleanEmail, Mode: mode})
		require.ErrorContains(t, err, "no mode of send-eligibility given", name)
	}
}
