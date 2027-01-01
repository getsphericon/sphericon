package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// refusalColumn is a refusal column of channel whose values each record refusal.
func refusalColumn(channel siteapi.ContactImportRefusalChannel, refusal siteapi.ContactImportRefusal, values ...string) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportRefusalColumnInputContactImportColumnInputSum(siteapi.ContactImportRefusalColumnInput{
		Kind: siteapi.ContactImportRefusalColumnInputKindRefusal, Channel: channel,
		Values: lo.Map(values, func(v string, _ int) siteapi.ContactImportRefusalValueInput {
			return siteapi.ContactImportRefusalValueInput{Value: v, Refusal: refusal, TopicID: siteapi.NilEntityID{Null: true}}
		}),
	})}
}

// topicRefusalColumn is a refusal column of channel whose values each leave the Topic.
func topicRefusalColumn(channel siteapi.ContactImportRefusalChannel, topicID int64, values ...string) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportRefusalColumnInputContactImportColumnInputSum(siteapi.ContactImportRefusalColumnInput{
		Kind: siteapi.ContactImportRefusalColumnInputKindRefusal, Channel: channel,
		Values: lo.Map(values, func(v string, _ int) siteapi.ContactImportRefusalValueInput {
			return siteapi.ContactImportRefusalValueInput{
				Value: v, Refusal: siteapi.ContactImportRefusalUnsubscribeTopic, TopicID: siteapi.NewNilEntityID(eid(topicID)),
			}
		}),
	})}
}

// timeColumn is a time column of the column of, written in RFC 3339.
func timeColumn(of int32) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportTimeColumnInputContactImportColumnInputSum(siteapi.ContactImportTimeColumnInput{
		Kind: siteapi.ContactImportTimeColumnInputKindTime, Of: siteapi.NewNilInt32(of), DateFormat: siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatRfc3339),
	})}
}

// The columns of the mappings these tests prepare, as an import keeps them.
var (
	savedEmail = csvimport.Column{Kind: csvimport.KindKey, Key: fieldname.Email}
	savedPhone = csvimport.Column{Kind: csvimport.KindKey, Key: fieldname.Phone}
)

// savedRefusal is a refusal column of channel whose value records refusal.
func savedRefusal(channel channels.Channel, refusal csvimport.Refusal, value string) csvimport.Column {
	return csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{
		Channel: channel, Refusals: []csvimport.RefusalValue{{Value: value, Refusal: refusal}},
	}}
}

// savedTopicRefusal is a refusal column on email whose value leaves the Topic.
func savedTopicRefusal(value string, topicID int64) csvimport.Column {
	return csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{
		Channel: channels.Email, Refusals: []csvimport.RefusalValue{{Value: value, Refusal: csvimport.RefusalTopic, TopicID: &topicID}},
	}}
}

// savedTime is a time column of the column of, written in RFC 3339.
func savedTime(of int) csvimport.Column {
	return csvimport.Column{Kind: csvimport.KindTime, DateFormat: csvimport.DateTimeRFC3339, Fact: &csvimport.Fact{Of: &of}}
}

// scopes are the scopes a Channel state is opted out of.
func scopes(st eligibility.ChannelState) []sendingsource.Source {
	return lo.Map(st.OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope })
}

// emailStates are the email standings of Acme's Contacts of addresses, by address.
func emailStates(t *testing.T, env *testhelper.TestEnv, addresses ...string) map[string]eligibility.ChannelState {
	t.Helper()
	contacts := lo.Map(addresses, func(a string, _ int) *ent.Contact {
		c := contactByEmail(t, env, a)
		require.NotNil(t, c, a)
		return c
	})
	states, err := eligibility.New().ChannelStates(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contacts)
	require.NoError(t, err)
	return lo.SliceToMap(contacts, func(c *ent.Contact) (string, eligibility.ChannelState) {
		return lo.FromPtr(c.Email).String(), states[c.ID][channels.Email]
	})
}

// importedUnsubscribes are the `via` and the history mark of the email.unsubscribed Events of the
// addresses the tests' files bring, by address.
func importedUnsubscribes(t *testing.T, env *testhelper.TestEnv) map[string][]any {
	t.Helper()
	unsubscribed := env.Unscoped.Event.Query().Where(
		event.WorkspaceID(fixtures.AcmeID), event.Action(systemevent.EmailUnsubscribed), event.EmailHasSuffix(".moved@example.com"),
	).AllX(t.Context())
	return lo.SliceToMap(unsubscribed, func(e *ent.Event) (string, []any) {
		return lo.FromPtr(e.Email).String(), []any{e.Properties["via"], events.WasHistory(e)}
	})
}

// Only the values a refusal column lists record an opt-out, whatever their case and spaces, of the
// scope the mapping chooses and `via: imported`; any other value records nothing. The import's history
// mark holds the Event back as a trigger.
func TestSiteContactImportsRunOptsOutTheListedValuesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,status\nann.moved@example.com,unsubscribed\nbob.moved@example.com,subscribed\ncarl.moved@example.com, Unsubscribed \ndora.moved@example.com,\n",
		answered(true), mappedColumns(savedEmail, savedRefusal(channels.Email, csvimport.RefusalEverything, "unsubscribed")))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 4, done.Import.Created)
	assert.Equal(t, 2, done.Import.OptedOut)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com", "carl.moved@example.com", "dora.moved@example.com")
	assert.Equal(t, eligibility.StateOptedOut, states["ann.moved@example.com"].State)
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, scopes(states["ann.moved@example.com"]))
	assert.Equal(t, eligibility.StateOptedOut, states["carl.moved@example.com"].State)
	assert.Equal(t, eligibility.StateMayReceive, states["bob.moved@example.com"].State)
	assert.Equal(t, eligibility.StateMayReceive, states["dora.moved@example.com"].State)
	recorded := importedUnsubscribes(t, env)
	assert.Equal(t, map[string][]any{
		"ann.moved@example.com":  {events.UnsubscribedByImported, true},
		"carl.moved@example.com": {events.UnsubscribedByImported, true},
	}, recorded)
}

// The Contact's page says an opt-out was imported, one of everything as one of a Topic.
func TestSiteContactConsentsGetSaysAnOptOutWasImported(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.ContactRecordsID), ContactID: eid(fixtures.ContactRecordsAnnID)}

	consent, err := rhea.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	email := channelConsent(consent, siteapi.ChannelStateChannelEmail)
	optOuts := lo.Map(email.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.StandingOptOut {
		return siteapi.StandingOptOut{SendingSource: o.SendingSource, Via: o.Via}
	})
	imported := siteapi.NewNilOptOutVia(siteapi.OptOutViaImported)
	assert.ElementsMatch(t, []siteapi.StandingOptOut{
		{SendingSource: siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything}, Via: imported},
		{SendingSource: siteapi.SendingSource{Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(eid(fixtures.TopicContactRecordsID))}, Via: imported},
	}, optOuts)
}

// An imported opt-out of everything withdraws the address's Confirmation, as any opt-out of
// everything does (ADR 0013); one of broadcasts leaves it.
func TestSiteContactImportsRunOptOutOfEverythingAloneWithdrawsTheConfirmation(t *testing.T) {
	for name, tc := range map[string]struct {
		refusal   csvimport.Refusal
		confirmed bool
	}{
		"of everything": {refusal: csvimport.RefusalEverything, confirmed: false},
		"of broadcasts": {refusal: csvimport.RefusalBroadcasts, confirmed: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,status\n"+fixtures.ConfirmationLiamDestination+",left\n",
				mappedColumns(savedEmail, savedRefusal(channels.Email, tc.refusal, "left")))
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			_, err := john.SiteContactImportsRun(t.Context(), params)

			require.NoError(t, err)
			done := endedImport(t, env, imp)
			assert.Equal(t, 1, done.Import.OptedOut)
			liam := emailStates(t, env, fixtures.ConfirmationLiamDestination)[fixtures.ConfirmationLiamDestination]
			assert.Equal(t, tc.confirmed, liam.Confirmation != nil)
		})
	}
}

// An SMS stop an import dates before the number's later return changes nothing (ADR 0154), and is
// not counted as an opt-out. The number's return a day ago is a fixture stamp of Acme.
func TestSiteContactImportsRunDoesNotCountAnSMSStopOlderThanTheNumbersReturn(t *testing.T) {
	const returned = "+14155550834"
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	stopped := env.FixturesNow().UTC().Add(-72 * time.Hour).Truncate(time.Second)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "phone,sms status,stopped at\n"+returned+",STOPPED,"+stopped.Format(time.RFC3339)+"\n",
		mappedColumns(savedPhone, savedRefusal(channels.SMS, csvimport.RefusalEverything, "STOPPED"), savedTime(1)))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 0, done.Import.OptedOut, "the return came after")
	imported := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Phone(returned)).OnlyX(t.Context())
	consent, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), scoped.New(env.DB, fixtures.AcmeID), imported.ID)
	require.NoError(t, err)
	assert.Nil(t, consent.OptOut)
}

// A bounced value records a Suppression of the manual reason, counted apart from the opt-outs and told
// to no webhook; an opt-out of broadcasts leaves the address reachable by its Automations.
func TestSiteContactImportsRunSuppressesABouncedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,bounced,newsletter\nann.moved@example.com,yes,\nbob.moved@example.com,,unsubscribed\n",
		mappedColumns(savedEmail, savedRefusal(channels.Email, csvimport.RefusalSuppression, "yes"), savedRefusal(channels.Email, csvimport.RefusalBroadcasts, "unsubscribed")))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.OptedOut)
	assert.Equal(t, 1, done.Import.Suppressed)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com")
	assert.Equal(t, eligibility.StateSuppressed, states["ann.moved@example.com"].State)
	assert.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, scopes(states["bob.moved@example.com"]))
	row := scoped.New(env.DB, fixtures.AcmeID).Suppression().Query().Where(entsuppression.DestinationEQ("ann.moved@example.com")).OnlyX(t.Context())
	assert.Equal(t, suppressionfact.Manual, row.Reason)
	assert.Equal(t, suppressionfact.OriginImported, row.Origin)
	told := lo.Map(env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()), func(e events.Envelope, _ int) string { return e.Name })
	assert.NotContains(t, told, contactevents.NameSuppressionAdded)
}

// telegramRefusalsFile is a file of a Contact with a Telegram Binding and a new one that has none, with
// the mapping of its two refusal columns.
const telegramRefusalsFile = "email,telegram,blocked\n" + fixtures.ContactLiamEmail + ",broadcasts,yes\nann.moved@example.com,broadcasts,\n"

var telegramRefusals = mappedColumns(savedEmail,
	savedRefusal(channels.Telegram, csvimport.RefusalBroadcasts, "broadcasts"), savedRefusal(channels.Telegram, csvimport.RefusalSuppression, "yes"))

// A Telegram refusal is recorded at the Bindings of the Contact its row writes, and on Telegram
// alone: an opt-out of broadcasts stays one of broadcasts, as a Telegram link records it, and a
// Suppression is of the Telegram user, no other Channel's. A row
// whose Contact has no Binding records nothing and is reported.
func TestSiteContactImportsRunRecordsATelegramRefusalAtTheContactsBindings(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, telegramRefusalsFile, telegramRefusals)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.OptedOut)
	assert.Equal(t, 1, done.Import.Suppressed)
	assert.Equal(t, 1, done.ReportRows, "the row whose Contact has no Binding")
	liam := contactByEmail(t, env, fixtures.ContactLiamEmail)
	states, err := eligibility.New().ChannelStates(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []*ent.Contact{liam})
	require.NoError(t, err)
	assert.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, scopes(states[liam.ID][channels.Telegram]))
	assert.NotNil(t, states[liam.ID][channels.Telegram].Suppression, "the Suppression is of the Telegram user")
	assert.Nil(t, states[liam.ID][channels.Email].Suppression, "no other Channel is suppressed")
	assert.Nil(t, states[liam.ID][channels.SMS].Suppression, "no other Channel is suppressed")
	email := scopes(states[liam.ID][channels.Email])
	assert.NotContains(t, email, sendingsource.Broadcasts())
}

// A mapping that records a Suppression needs suppressions:manage, at saving and at the run; one
// that records only opt-outs does not. A member's role is refused contacts:import before it reaches
// these rules (TestSiteContactImportsAreRefusedToAMemberWithoutContactsImport), so the module is asked.
func TestARefusalColumnRecordingASuppressionNeedsSuppressionsManage(t *testing.T) {
	const file = "email,status\nann.moved@example.com,bounced\n"
	lacking := memberships.Require(memberrole.Member, memberships.PermSuppressionsManage)

	t.Run("saving a Suppression", func(t *testing.T) {
		env := testhelper.Setup(t)
		imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, file)
		in := contactimports.MappingInput{Role: memberrole.Member, Mapping: imp.Mapping}
		in.Mapping.EmailVerified = &csvimport.VerifiedAnswer{}
		in.Mapping.Columns = []csvimport.Column{savedEmail, savedRefusal(channels.Email, csvimport.RefusalSuppression, "bounced")}

		// test writes: the saved mapping is the operation under test: it is refused by the role's permissions
		_, err := testhelper.Module[*contactimports.Module](env).SaveMapping(t.Context(), scoped.New(env.DB, fixtures.AcmeID), imp.Import.ID, in)

		require.ErrorIs(t, err, lacking)
	})

	t.Run("saving an opt-out", func(t *testing.T) {
		env := testhelper.Setup(t)
		imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, file)
		in := contactimports.MappingInput{Role: memberrole.Member, Mapping: imp.Mapping}
		in.Mapping.EmailVerified = &csvimport.VerifiedAnswer{}
		in.Mapping.Columns = []csvimport.Column{savedEmail, savedRefusal(channels.Email, csvimport.RefusalEverything, "bounced")}

		// test writes: the saved mapping is the operation under test: it is accepted by the role's permissions
		_, err := testhelper.Module[*contactimports.Module](env).SaveMapping(t.Context(), scoped.New(env.DB, fixtures.AcmeID), imp.Import.ID, in)

		require.NoError(t, err)
	})

	t.Run("running a Suppression", func(t *testing.T) {
		env := testhelper.Setup(t)
		imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, file,
			mappedColumns(savedEmail, savedRefusal(channels.Email, csvimport.RefusalSuppression, "bounced")))
		mary := importMember(t, env, fixtures.AcmeMemberMembershipID)

		// test writes: the run is the operation under test: a Member's run of a mapping that records suppressions is refused
		_, err := testhelper.Module[*contactimports.Module](env).Run(t.Context(), scoped.New(env.DB, fixtures.AcmeID), imp.Import.ID, mary)

		require.ErrorIs(t, err, lacking)
	})
}

// A refusal is recorded on a Contact the Workspace has even when only new Contacts are added.
func TestSiteContactImportsRunRecordsARefusalWhenOnlyNewContactsAreAdded(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,first_name,status\n"+fixtures.ContactAliceEmail+",Alicia,unsubscribed\n",
		func(in *contactimports.MappingInput) {
			in.OnlyAddNew = true
			in.Mapping.Columns[2] = savedRefusal(channels.Email, csvimport.RefusalEverything, "unsubscribed")
		})
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.Updated)
	assert.Equal(t, 1, done.Import.OptedOut)
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	assert.Equal(t, new("Alice"), alice.FirstName)
	states := emailStates(t, env, fixtures.ContactAliceEmail)
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactAliceEmail].State)
}

// An unsubscribe dated before the person's later return changes nothing (ADR 0154); one dated in
// the future is recorded as of now and reported, as is one with no time.
func TestSiteContactImportsRunOrdersAnUnsubscribeByItsTime(t *testing.T) {
	// returned.moved@example.com left two days ago and returned a day ago, which lifted its opt-out (fixtures).
	const returned = "returned.moved@example.com"
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	left := time.Now().UTC().Add(-47 * time.Hour).Truncate(time.Second)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,status,left at\n"+
		returned+",unsubscribed,"+left.Format(time.RFC3339)+"\n"+
		"ann.moved@example.com,unsubscribed,2999-01-01T00:00:00Z\n"+
		"bob.moved@example.com,unsubscribed,\n",
		mappedColumns(savedEmail, savedRefusal(channels.Email, csvimport.RefusalEverything, "unsubscribed"), savedTime(1)))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 2, done.Import.OptedOut, "the opt-out the return came after is not counted")
	assert.Equal(t, 2, done.Import.Dropped)
	assert.Equal(t, 2, done.ReportRows, "the two rows whose time was dropped")
	states := emailStates(t, env, returned, "ann.moved@example.com", "bob.moved@example.com")
	assert.Empty(t, states[returned].OptOuts, "the return came after")
	require.Equal(t, []sendingsource.Source{sendingsource.Everything()}, scopes(states["ann.moved@example.com"]))
	assert.WithinDuration(t, time.Now(), states["ann.moved@example.com"].OptOuts[0].At, time.Minute, "stamped now")
	assert.Equal(t, eligibility.StateOptedOut, states["bob.moved@example.com"].State)
}

// A consent column records an imported email Confirmation with its evidence for a cell that is one
// of its values as a whole; over a standing opt-out it lifts nothing.
func TestSiteContactImportsRunRecordsAConsentThatLiftsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	source := 2
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,opted in,form\nann.moved@example.com,Yes,signup page\n"+
		fixtures.ContactUnsubscribedEverythingEmail+",yes,signup page\nbob.moved@example.com,no,signup page\ndora.moved@example.com,\"yes, no\",signup page\n",
		mappedColumns(savedEmail, csvimport.Column{Kind: csvimport.KindConsent, Fact: &csvimport.Fact{
			Channel: channels.Email, Values: []string{"yes"}, Evidence: &csvimport.Evidence{
				Wording: csvimport.EvidencePart{Text: "Send me the newsletter"}, Source: csvimport.EvidencePart{Column: &source}, Brand: csvimport.EvidencePart{Text: "Acme"},
			},
		}}, csvimport.Column{Kind: csvimport.KindIgnore}))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	states := emailStates(t, env, "ann.moved@example.com", fixtures.ContactUnsubscribedEverythingEmail, "bob.moved@example.com", "dora.moved@example.com")
	require.NotNil(t, states["ann.moved@example.com"].Confirmation)
	assert.Equal(t, provenance.ImportedConfirmation, states["ann.moved@example.com"].Confirmation.Provenance)
	assert.Nil(t, states["bob.moved@example.com"].Confirmation)
	assert.Nil(t, states["dora.moved@example.com"].Confirmation, "a consent value matches the whole cell, not an item of a list")
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactUnsubscribedEverythingEmail].State)
}

// An Engagement tracking column records a grant or a refusal by the values it lists, and nothing for
// any other value.
func TestSiteContactImportsRunRecordsTrackingGrantsAndRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,tracking\nann.moved@example.com,no\nbob.moved@example.com,yes\ncarl.moved@example.com,maybe\n",
		mappedColumns(savedEmail, csvimport.Column{Kind: csvimport.KindEngagementTracking, Fact: &csvimport.Fact{
			Channel: channels.Email, Values: []string{"yes"}, Denied: []string{"no"},
		}}))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	ann := trackingOf(t, env, "ann.moved@example.com")
	bob := trackingOf(t, env, "bob.moved@example.com")
	carl := trackingOf(t, env, "carl.moved@example.com")
	assert.Equal(t, engagementtracking.ReadingDenied, ann)
	assert.Equal(t, engagementtracking.ReadingGranted, bob)
	assert.NotContains(t, []engagementtracking.Reading{engagementtracking.ReadingGranted, engagementtracking.ReadingDenied}, carl)
}

// trackingOf is what the address of Acme said of Engagement tracking.
func trackingOf(t *testing.T, env *testhelper.TestEnv, address string) engagementtracking.Reading {
	t.Helper()
	consent, err := testhelper.Module[*engagementtracking.Module](env).Of(t.Context(), scoped.New(env.DB, fixtures.AcmeID), channels.Email, address)
	require.NoError(t, err)
	return consent.State
}

// The preview counts the opt-outs and Suppressions the whole file would record, at Destinations
// whose value matches, writing none of them. It looks up no Binding, so it counts a Telegram refusal
// of a row whose Contact has none as one that may be recorded.
func TestSiteContactImportsPreviewCountsTheRefusalsOfTheWholeFile(t *testing.T) {
	for name, tc := range map[string]struct {
		file                  string
		mapping               func(in *contactimports.MappingInput)
		optOuts, suppressions int32
	}{
		"on email": {
			file: "email,status\nann.moved@example.com,unsubscribed\nbob.moved@example.com,bounced\n,unsubscribed\ncarl.moved@example.com,active\n",
			mapping: mappedColumns(savedEmail, csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: channels.Email, Refusals: []csvimport.RefusalValue{
				{Value: "unsubscribed", Refusal: csvimport.RefusalEverything}, {Value: "bounced", Refusal: csvimport.RefusalSuppression},
			}}}),
			optOuts: 1, suppressions: 1,
		},
		"of a Topic": {
			file:    "email,status\nann.moved@example.com,promo\nbob.moved@example.com,keep\ncarl.moved@example.com, Promo \ndora.moved@example.com,\n",
			mapping: mappedColumns(savedEmail, savedTopicRefusal("promo", fixtures.TopicPromotionsID)),
			optOuts: 2, suppressions: 0,
		},
		"on Telegram, up to one a row": {file: telegramRefusalsFile, mapping: telegramRefusals, optOuts: 2, suppressions: 1},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, tc.file, tc.mapping)
			params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			preview, err := john.SiteContactImportsPreview(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.optOuts, preview.OptOuts)
			assert.Equal(t, tc.suppressions, preview.Suppressions)
			unwritten := contactByEmail(t, env, "ann.moved@example.com")
			assert.Nil(t, unwritten)
		})
	}
}

// An SMS refusal stops the row's number under the import's history mark as any STOP does.
func TestSiteContactImportsRunStopsTheNumberOfAnSMSRefusal(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "phone,sms status\n"+fixtures.ContactTexterPhone+",STOPPED\n",
		mappedColumns(savedPhone, savedRefusal(channels.SMS, csvimport.RefusalEverything, "stopped")))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.OptedOut)
	texter := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactTexterID)
	states, err := eligibility.New().ChannelStates(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []*ent.Contact{texter})
	require.NoError(t, err)
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactTexterID][channels.SMS].State)
}

// A refusal column may name a Topic (ADR 0276): the values it lists record an opt-out of exactly
// that Topic, `via: imported`, and a value it does not list records nothing.
func TestSiteContactImportsRunOptsOutOfTheTopicOnly(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,status\nann.moved@example.com,promo\nbob.moved@example.com,keep\ncarl.moved@example.com, Promo \ndora.moved@example.com,\n",
		mappedColumns(savedEmail, savedTopicRefusal("promo", fixtures.TopicPromotionsID)))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 4, done.Import.Created)
	assert.Equal(t, 2, done.Import.OptedOut)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com", "carl.moved@example.com", "dora.moved@example.com")
	topic := []sendingsource.Source{sendingsource.Topic(fixtures.TopicPromotionsID)}
	assert.Equal(t, topic, scopes(states["ann.moved@example.com"]))
	assert.Equal(t, topic, scopes(states["carl.moved@example.com"]))
	assert.Empty(t, scopes(states["bob.moved@example.com"]))
	assert.Empty(t, scopes(states["dora.moved@example.com"]))
}

// A mapping offers a Topic of the Workspace that is not archived, on email (its refusals are in
// TestSiteContactImportsSaveMappingRefusalNamesTheField).
func TestSiteContactImportsSaveMappingOffersATopicOnEmail(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,status\nann.moved@example.com,promo\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn(), topicRefusalColumn(siteapi.ContactImportRefusalChannelEmail, fixtures.TopicPromotionsID, "promo"))

	saved, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.TopicPromotionsID)), saved.Mapping.Columns[1].OneOf.ContactImportRefusalColumn.Values[0].TopicID)
}

// An imported Topic refusal also leaves the Enrollment active by default.
func TestSiteContactImportsRunOfATopicRefusalKeepsTheEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	imp := readyImport(t, env, fixtures.BcTopicOwnerMembershipID, "email,status\n"+fixtures.ContactBcTopicLiamEmail+",promo\n",
		mappedColumns(savedEmail, savedTopicRefusal("promo", fixtures.TopicBcTopicPromotionsID)))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.BcTopicID), ImportID: eid(imp.Import.ID)}

	_, err := owner.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.OptedOut)
	enrollment := env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunBcTopicLiamID)
	assert.Equal(t, runstate.ProgressStateActive, enrollment.ProgressState)
}
