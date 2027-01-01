package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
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

// timeColumn is a time column of the column of, written in RFC 3339.
func timeColumn(of int32) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportTimeColumnInputContactImportColumnInputSum(siteapi.ContactImportTimeColumnInput{
		Kind: siteapi.ContactImportTimeColumnInputKindTime, Of: siteapi.NewNilInt32(of), DateFormat: siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatRfc3339),
	})}
}

// emailStates are the email standings of Acme's Contacts of addresses, by address.
func emailStates(t *testing.T, env *testhelper.TestEnv, addresses ...string) map[string]eligibility.ChannelState {
	t.Helper()
	contacts := lo.Map(addresses, func(a string, _ int) *ent.Contact {
		c := contactByEmail(t, env, a)
		require.NotNil(t, c, a)
		return c
	})
	states, err := eligibility.New().ChannelStates(t.Context(), env.DB.Scoped(fixtures.AcmeID), contacts)
	require.NoError(t, err)
	return lo.SliceToMap(contacts, func(c *ent.Contact) (string, eligibility.ChannelState) {
		return lo.FromPtr(c.Email).String(), states[c.ID][channels.Email]
	})
}

// Only the values a refusal column lists record an opt-out, whatever their case and spaces, of the
// scope the mapping chooses and `via: imported`; any other value records nothing.
func TestAnImportedUnsubscribeOptsOutTheListedValuesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\nann.moved@example.com,unsubscribed\nbob.moved@example.com,subscribed\ncarl.moved@example.com, Unsubscribed \ndora.moved@example.com,\n")
	in := mappingInput(t, imp)
	in.EmailVerified = siteapi.NewNilBool(true)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed")

	done := runImport(t, env, owner, imp, in)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com", "carl.moved@example.com", "dora.moved@example.com")
	unsubscribed := env.Unscoped.Event.Query().Where(
		event.WorkspaceID(fixtures.AcmeID), event.Action(systemevent.EmailUnsubscribed), event.EmailHasSuffix(".moved@example.com"),
	).AllX(t.Context())

	assert.Equal(t, siteapi.ContactImportCounts{Processed: 4, Created: 4, OptedOut: 2}, done.Counts)
	assert.Equal(t, eligibility.StateOptedOut, states["ann.moved@example.com"].State)
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, lo.Map(states["ann.moved@example.com"].OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope }))
	assert.Equal(t, eligibility.StateOptedOut, states["carl.moved@example.com"].State)
	assert.Equal(t, eligibility.StateMayReceive, states["bob.moved@example.com"].State)
	assert.Equal(t, eligibility.StateMayReceive, states["dora.moved@example.com"].State)
	assert.ElementsMatch(t, []string{"ann.moved@example.com", "carl.moved@example.com"}, lo.Map(unsubscribed, func(e *ent.Event, _ int) string { return lo.FromPtr(e.Email).String() }))
	for _, e := range unsubscribed {
		assert.Equal(t, events.UnsubscribedByImported, e.Properties["via"])
		assert.True(t, events.WasHistory(e), "the import's history mark holds it back as a trigger")
	}
	for _, a := range []string{"ann.moved@example.com", "carl.moved@example.com"} {
		read := siteChannelOf(t, owner, siteapi.SiteContactConsentsGetParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](contactByEmail(t, env, a).ID),
		}, siteapi.ChannelStateChannelEmail)
		assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaImported)},
			lo.Map(read.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via }), "the consent read says it too, of %s", a)
	}
}

// An imported opt-out of everything withdraws the address's Confirmation, as any opt-out of
// everything does (ADR 0013).
func TestAnImportedOptOutOfEverythingWithdrawsTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\n"+fixtures.ConfirmationLiamDestination+",left\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "left")

	done := runImport(t, env, owner, imp, in)
	liam := emailStates(t, env, fixtures.ConfirmationLiamDestination)[fixtures.ConfirmationLiamDestination]

	assert.Equal(t, int32(1), done.Counts.OptedOut)
	assert.Nil(t, liam.Confirmation, "an opt-out of everything withdraws it")
}

// An imported opt-out of broadcasts leaves the address's Confirmation.
func TestAnImportedOptOutOfBroadcastsKeepsTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\n"+fixtures.ConfirmationLiamDestination+",newsletter\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeBroadcasts, "newsletter")

	done := runImport(t, env, owner, imp, in)
	liam := emailStates(t, env, fixtures.ConfirmationLiamDestination)[fixtures.ConfirmationLiamDestination]

	assert.Equal(t, int32(1), done.Counts.OptedOut)
	assert.NotNil(t, liam.Confirmation, "an opt-out of broadcasts leaves it")
}

// An SMS stop an import dates before the number's later return changes nothing (ADR 0154), and is
// not counted as an opt-out. The number's return a day ago is a fixture stamp of Acme.
func TestAnImportedSMSStopOlderThanTheNumbersReturnIsNotCounted(t *testing.T) {
	env := testhelper.Setup(t)
	const returned = "+14155550834"
	stopped := env.FixturesNow().UTC().Add(-72 * time.Hour).Truncate(time.Second)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "phone,sms status,stopped at\n"+returned+",STOPPED,"+stopped.Format(time.RFC3339)+"\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelSMS, siteapi.ContactImportRefusalUnsubscribeEverything, "STOPPED")
	in.Columns[2] = timeColumn(1)

	done := runImport(t, env, owner, imp, in)
	imported, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Phone(returned)).Only(t.Context())
	require.NoError(t, err)
	consent, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), imported.ID)
	require.NoError(t, err)

	assert.Zero(t, done.Counts.OptedOut, "the return came after")
	assert.Nil(t, consent.OptOut)
}

// A bounced value records a Suppression of the manual reason, counted apart from the opt-outs;
// an opt-out of broadcasts leaves the address reachable by its Automations.
func TestAnImportedBounceSuppressesAndABroadcastsOptOutIsNarrow(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,bounced,newsletter\nann.moved@example.com,yes,\nbob.moved@example.com,,unsubscribed\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalSuppression, "yes")
	in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeBroadcasts, "unsubscribed")

	done := runImport(t, env, owner, imp, in)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com")

	assert.Equal(t, siteapi.ContactImportCounts{Processed: 2, Created: 2, OptedOut: 1, Suppressed: 1}, done.Counts)
	assert.Equal(t, eligibility.StateSuppressed, states["ann.moved@example.com"].State)
	require.NotNil(t, states["ann.moved@example.com"].Suppression)
	assert.Equal(t, suppressionfact.Manual, states["ann.moved@example.com"].Suppression.Reason)
	row, err := env.DB.Scoped(fixtures.AcmeID).Suppression().Query().
		Where(entsuppression.DestinationEQ("ann.moved@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, suppressionfact.OriginImported, row.Origin)
	for _, envelope := range env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()) {
		assert.NotEqual(t, contactevents.NameSuppressionAdded, envelope.Name)
	}
	assert.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, lo.Map(states["bob.moved@example.com"].OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope }))
}

// A Telegram refusal is recorded at the Bindings of the Contact its row writes, and on Telegram
// alone: an opt-out of broadcasts stays one of broadcasts, as a Telegram link records it, and a
// Suppression is of the Telegram user, no other Channel's. A row
// whose Contact has no Binding records nothing and is reported; the preview, which looks up no
// Binding, counts it as one that may.
func TestAnImportedTelegramRefusalIsRecordedAtTheContactsBindings(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,telegram,blocked\n"+fixtures.ContactLiamEmail+",broadcasts,yes\nann.moved@example.com,broadcasts,\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelTelegram, siteapi.ContactImportRefusalUnsubscribeBroadcasts, "broadcasts")
	in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelTelegram, siteapi.ContactImportRefusalSuppression, "yes")
	_, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)
	preview, err := owner.SiteContactImportsPreview(ctx, siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)

	done := runImport(t, env, owner, imp, in)
	liam := contactByEmail(t, env, fixtures.ContactLiamEmail)
	require.NotNil(t, liam)
	states, err := eligibility.New().ChannelStates(ctx, env.DB.Scoped(fixtures.AcmeID), []*ent.Contact{liam})
	require.NoError(t, err)

	assert.Equal(t, int32(2), preview.OptOuts, "up to one a row")
	assert.Equal(t, int32(1), done.Counts.OptedOut)
	assert.Equal(t, int32(1), done.Counts.Suppressed)
	assert.Equal(t, int32(1), done.ReportRows, "the row whose Contact has no Binding")
	assert.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, lo.Map(states[liam.ID][channels.Telegram].OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope }))
	assert.NotNil(t, states[liam.ID][channels.Telegram].Suppression, "the Suppression is of the Telegram user")
	assert.Nil(t, states[liam.ID][channels.Email].Suppression, "no other Channel is suppressed")
	assert.Nil(t, states[liam.ID][channels.SMS].Suppression, "no other Channel is suppressed")
	assert.NotContains(t, lo.Map(states[liam.ID][channels.Email].OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope }), sendingsource.Broadcasts())
}

// A mapping that records a Suppression needs suppressions:manage, at saving and at the run; one
// that records only opt-outs does not. An opt-out of broadcasts on SMS is refused.
func TestARefusalColumnRecordingASuppressionNeedsSuppressionsManage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\nann.moved@example.com,bounced\n")
	imports := testhelper.Module[*contactimports.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	mapping := func(refusal csvimport.Refusal, channel channels.Channel) csvimport.Mapping {
		return csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{}, DecimalSeparator: csvimport.DecimalPoint, Columns: []csvimport.Column{
			{Kind: csvimport.KindKey, Key: "email"},
			{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: channel, Refusals: []csvimport.RefusalValue{{Value: "bounced", Refusal: refusal}}}},
		}}
	}

	// test writes: the saved mapping is the operation under test: it is refused or accepted by the role's permissions
	_, suppressing := imports.SaveMapping(ctx, acme, testhelper.Key(imp.ID), contactimports.MappingInput{Mapping: mapping(csvimport.RefusalSuppression, channels.Email), Role: memberrole.Member})
	// test writes: the saved mapping is the operation under test: it is refused or accepted by the role's permissions
	_, smsBroadcasts := imports.SaveMapping(ctx, acme, testhelper.Key(imp.ID), contactimports.MappingInput{Mapping: mapping(csvimport.RefusalBroadcasts, channels.SMS), Role: memberrole.Owner})
	// test writes: the saved mapping is the operation under test: it is refused or accepted by the role's permissions
	_, optingOut := imports.SaveMapping(ctx, acme, testhelper.Key(imp.ID), contactimports.MappingInput{Mapping: mapping(csvimport.RefusalEverything, channels.Email), Role: memberrole.Member})
	// test writes: the saved mapping is the operation under test: it is refused or accepted by the role's permissions
	_, err := imports.SaveMapping(ctx, acme, testhelper.Key(imp.ID), contactimports.MappingInput{Mapping: mapping(csvimport.RefusalSuppression, channels.Email), Role: memberrole.Owner})
	require.NoError(t, err)
	// test writes: the run is the operation under test: a Member's run of a mapping that records suppressions is refused
	_, runByMember := imports.Run(ctx, acme, testhelper.Key(imp.ID), &ent.Membership{ID: fixtures.AcmeMemberMembershipID, UserID: fixtures.MemberMaryID, Role: memberrole.Member})

	lacking := memberships.Require(memberrole.Member, memberships.PermSuppressionsManage)
	require.ErrorIs(t, suppressing, lacking)
	require.ErrorIs(t, smsBroadcasts, contactimports.ErrBroadcastsNotOnSMS)
	require.NoError(t, optingOut)
	require.ErrorIs(t, runByMember, lacking)
}

// A refusal is recorded on a Contact the Workspace has even when only new Contacts are added.
func TestAnImportedRefusalIsRecordedWhenOnlyNewContactsAreAdded(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,first_name,status\n"+fixtures.ContactAliceEmail+",Alicia,unsubscribed\n")
	in := mappingInput(t, imp)
	in.OnlyAddNew = true
	in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed")

	done := runImport(t, env, owner, imp, in)
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	states := emailStates(t, env, fixtures.ContactAliceEmail)

	assert.Equal(t, siteapi.ContactImportCounts{Processed: 1, Updated: 1, OptedOut: 1}, done.Counts)
	assert.Equal(t, "Alice", lo.FromPtr(alice.FirstName))
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactAliceEmail].State)
}

// An unsubscribe dated before the person's later return changes nothing (ADR 0154); one dated in
// the future is recorded as of now and reported, as is one with no time.
func TestAnImportedUnsubscribeIsOrderedByItsTime(t *testing.T) {
	env := testhelper.Setup(t)
	// returned.moved@example.com left two days ago and returned a day ago, which lifted its opt-out (fixtures).
	const returned = "returned.moved@example.com"
	left := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status,left at\n"+
		returned+",unsubscribed,"+left.Add(time.Hour).Format(time.RFC3339)+"\n"+
		"ann.moved@example.com,unsubscribed,2999-01-01T00:00:00Z\n"+
		"bob.moved@example.com,unsubscribed,\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed")
	in.Columns[2] = timeColumn(1)
	before := time.Now()

	done := runImport(t, env, owner, imp, in)
	states := emailStates(t, env, returned, "ann.moved@example.com", "bob.moved@example.com")

	assert.NotEqual(t, eligibility.StateOptedOut, states[returned].State, "the return came after")
	assert.Empty(t, states[returned].OptOuts)
	assert.Equal(t, int32(2), done.Counts.OptedOut, "the opt-out the return came after is not counted")
	annScopes := lo.Map(states["ann.moved@example.com"].OptOuts, func(o eligibility.OptOut, _ int) sendingsource.Source { return o.Scope })
	require.Equal(t, []sendingsource.Source{sendingsource.Everything()}, annScopes)
	assert.False(t, states["ann.moved@example.com"].OptOuts[0].At.Before(before.Add(-time.Second)), "stamped now")
	assert.Equal(t, eligibility.StateOptedOut, states["bob.moved@example.com"].State)
	assert.Equal(t, int32(2), done.Counts.Dropped)
	assert.Equal(t, int32(2), done.ReportRows, "the two rows whose time was dropped")
}

// A consent column records an imported email Confirmation with its evidence for a cell that is one
// of its values as a whole; over a standing opt-out it lifts nothing.
func TestAnImportedConsentIsAnImportedConfirmationThatLiftsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,opted in,form\nann.moved@example.com,Yes,signup page\n"+fixtures.ContactUnsubscribedEverythingEmail+",yes,signup page\nbob.moved@example.com,no,signup page\ndora.moved@example.com,\"yes, no\",signup page\n")
	in := mappingInput(t, imp)
	in.Columns[2] = skipImportColumn()
	in.Columns[1] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportConsentColumnInputContactImportColumnInputSum(siteapi.ContactImportConsentColumnInput{
		Kind: siteapi.ContactImportConsentColumnInputKindConsent, Channel: siteapi.ContactImportConsentChannelEmail, Values: []string{"yes"},
		Evidence: siteapi.ContactImportConsentEvidenceInput{
			Wording: "Send me the newsletter", WordingColumn: siteapi.NilInt32{Null: true},
			Source: "", SourceColumn: siteapi.NewNilInt32(2),
			Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
		},
	})}

	runImport(t, env, owner, imp, in)
	states := emailStates(t, env, "ann.moved@example.com", fixtures.ContactUnsubscribedEverythingEmail, "bob.moved@example.com", "dora.moved@example.com")

	require.NotNil(t, states["ann.moved@example.com"].Confirmation)
	assert.Equal(t, provenance.ImportedConfirmation, states["ann.moved@example.com"].Confirmation.Provenance)
	assert.Nil(t, states["bob.moved@example.com"].Confirmation)
	assert.Nil(t, states["dora.moved@example.com"].Confirmation, "a consent value matches the whole cell, not an item of a list")
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactUnsubscribedEverythingEmail].State)
}

// An Engagement tracking column records a grant or a refusal by the values it lists.
func TestAnImportedTrackingColumnRecordsGrantsAndRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,tracking\nann.moved@example.com,no\nbob.moved@example.com,yes\ncarl.moved@example.com,maybe\n")
	in := mappingInput(t, imp)
	in.Columns[1] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportEngagementTrackingColumnInputContactImportColumnInputSum(siteapi.ContactImportEngagementTrackingColumnInput{
		Kind: siteapi.ContactImportEngagementTrackingColumnInputKindEngagementTracking, Channel: siteapi.ContactImportConsentChannelEmail,
		Granted: []string{"yes"}, Denied: []string{"no"},
	})}

	runImport(t, env, owner, imp, in)
	tracking := testhelper.Module[*engagementtracking.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	read := func(address string) engagementtracking.Reading {
		c, err := tracking.Of(t.Context(), acme, channels.Email, address)
		require.NoError(t, err)
		return c.State
	}

	assert.Equal(t, engagementtracking.ReadingDenied, read("ann.moved@example.com"))
	assert.Equal(t, engagementtracking.ReadingGranted, read("bob.moved@example.com"))
	assert.NotEqual(t, engagementtracking.ReadingGranted, read("carl.moved@example.com"))
	assert.NotEqual(t, engagementtracking.ReadingDenied, read("carl.moved@example.com"))
}

// The preview counts the opt-outs and Suppressions the whole file would record, at Destinations
// whose value matches, writing none of them.
func TestAContactImportPreviewCountsTheRefusalsOfTheWholeFile(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\nann.moved@example.com,unsubscribed\nbob.moved@example.com,bounced\n,unsubscribed\ncarl.moved@example.com,active\n")
	in := mappingInput(t, imp)
	in.Columns[1] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportRefusalColumnInputContactImportColumnInputSum(siteapi.ContactImportRefusalColumnInput{
		Kind: siteapi.ContactImportRefusalColumnInputKindRefusal, Channel: siteapi.ContactImportRefusalChannelEmail,
		Values: []siteapi.ContactImportRefusalValueInput{
			{Value: "unsubscribed", Refusal: siteapi.ContactImportRefusalUnsubscribeEverything, TopicID: siteapi.NilEntityID{Null: true}},
			{Value: "bounced", Refusal: siteapi.ContactImportRefusalSuppression, TopicID: siteapi.NilEntityID{Null: true}},
		},
	})}
	_, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)

	preview, err := owner.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)

	assert.Equal(t, int32(1), preview.OptOuts)
	assert.Equal(t, int32(1), preview.Suppressions)
	ann := contactByEmail(t, env, "ann.moved@example.com")
	assert.Nil(t, ann)
}

// An SMS refusal stops the row's number under the import's history mark as any STOP does.
func TestAnImportedSMSRefusalStopsTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "phone,sms status\n"+fixtures.ContactTexterPhone+",STOPPED\n")
	in := mappingInput(t, imp)
	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelSMS, siteapi.ContactImportRefusalUnsubscribeEverything, "stopped")

	done := runImport(t, env, owner, imp, in)
	texter, err := env.DB.Scoped(fixtures.AcmeID).Contact().Get(t.Context(), fixtures.ContactTexterID)
	require.NoError(t, err)
	states, err := eligibility.New().ChannelStates(t.Context(), env.DB.Scoped(fixtures.AcmeID), []*ent.Contact{texter})
	require.NoError(t, err)

	assert.Equal(t, int32(1), done.Counts.OptedOut)
	assert.Equal(t, eligibility.StateOptedOut, states[fixtures.ContactTexterID][channels.SMS].State)
}

// topicRefusalColumn is a refusal column of channel whose values each leave the Topic.
func topicRefusalColumn(channel siteapi.ContactImportRefusalChannel, topicID int64, values ...string) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportRefusalColumnInputContactImportColumnInputSum(siteapi.ContactImportRefusalColumnInput{
		Kind: siteapi.ContactImportRefusalColumnInputKindRefusal, Channel: channel,
		Values: lo.Map(values, func(v string, _ int) siteapi.ContactImportRefusalValueInput {
			return siteapi.ContactImportRefusalValueInput{
				Value: v, Refusal: siteapi.ContactImportRefusalUnsubscribeTopic, TopicID: siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](topicID)),
			}
		}),
	})}
}

// A refusal column may name a Topic (ADR 0276): the values it lists record an opt-out of exactly
// that Topic, `via: imported`, the preview counts what the run records, and a value it does not
// list records nothing. An import lifts no opt-out: the address that had left the Topic stays out.
func TestAnImportedRefusalOfATopicOptsOutOfTheTopicOnly(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\nann.moved@example.com,promo\nbob.moved@example.com,keep\ncarl.moved@example.com, Promo \ndora.moved@example.com,\n")
	in := mappingInput(t, imp)
	in.Columns[1] = topicRefusalColumn(siteapi.ContactImportRefusalChannelEmail, fixtures.TopicPromotionsID, "promo")
	_, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)

	preview, err := owner.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	done := runImport(t, env, owner, imp, in)
	states := emailStates(t, env, "ann.moved@example.com", "bob.moved@example.com", "carl.moved@example.com", "dora.moved@example.com")

	assert.Equal(t, int32(2), preview.OptOuts)
	assert.Equal(t, siteapi.ContactImportCounts{Processed: 4, Created: 4, OptedOut: 2}, done.Counts, "the preview's count is the number recorded")
	topic := []sendingsource.Source{sendingsource.Topic(fixtures.TopicPromotionsID)}
	assert.Equal(t, topic, scopes(states["ann.moved@example.com"]))
	assert.Equal(t, topic, scopes(states["carl.moved@example.com"]))
	assert.Empty(t, scopes(states["bob.moved@example.com"]))
	assert.Empty(t, scopes(states["dora.moved@example.com"]))
	for _, a := range []string{"ann.moved@example.com", "carl.moved@example.com"} {
		read := siteChannelOf(t, owner, siteapi.SiteContactConsentsGetParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](contactByEmail(t, env, a).ID),
		}, siteapi.ChannelStateChannelEmail)
		assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaImported)},
			lo.Map(read.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via }), "the Contact's page says it is imported, of %s", a)
	}
}

// A mapping offers the Topics of the Workspace that are not archived, on email: another Workspace's
// Topic, an archived one, none named and a Topic on SMS are refused at saving, each at its field.
func TestAMappingRefusesATopicItDoesNotOffer(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,status\nann.moved@example.com,promo\n")
	refusedAt := func(column siteapi.ContactImportColumnInput, field string, msgAndArgs ...any) {
		in := mappingInput(t, imp)
		in.Columns[1] = column
		_, err := saveMapping(t, owner, imp, in)
		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest, msgAndArgs...)
		assert.Contains(t, map[string]string(refused.Fields), field, msgAndArgs...)
	}
	email := siteapi.ContactImportRefusalChannelEmail

	refusedAt(topicRefusalColumn(email, fixtures.TopicGlobexID, "promo"), "columns[1].values[0].topicId", "a Topic of another Workspace")
	refusedAt(topicRefusalColumn(email, fixtures.TopicArchivedID, "promo"), "columns[1].values[0].topicId", "an archived Topic")
	refusedAt(refusalColumn(email, siteapi.ContactImportRefusalUnsubscribeTopic, "promo"), "columns[1].values[0].topicId", "no Topic")
	refusedAt(topicRefusalColumn(siteapi.ContactImportRefusalChannelSMS, fixtures.TopicPromotionsID, "promo"), "columns[1].values[0].refusal", "SMS opt-outs are Channel-wide")
}

// An imported Topic refusal also leaves the Enrollment active by default.
func TestAnImportedRefusalOfATopicKeepsTheEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	s := env.DB.Scoped(fixtures.AcmeID)
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	// test writes: the Update under test: it gives the Automation the Topic the import then leaves
	_, err := testhelper.Module[*automations.Module](env).Update(ctx, s, fixtures.AutomationTagOnEngagementID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationTagOnEngagementID)), Topic: patch.Set[int64](fixtures.TopicPromotionsID),
	})
	require.NoError(t, err)
	before := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunTagOnEngagementAliceID).ProgressState
	require.Equal(t, runstate.ProgressStateActive, before, "Alice is enrolled")

	imp := uploaded(t, owner, "email,status\n"+alice.Email.String()+",promo\n")
	in := mappingInput(t, imp)
	in.Columns[1] = topicRefusalColumn(siteapi.ContactImportRefusalChannelEmail, fixtures.TopicPromotionsID, "promo")
	_, err = saveMapping(t, owner, imp, in)
	require.NoError(t, err)
	runImport(t, env, owner, imp, in)

	after := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunTagOnEngagementAliceID).ProgressState
	assert.Equal(t, runstate.ProgressStateActive, after, "the Enrollment stays active")
}
