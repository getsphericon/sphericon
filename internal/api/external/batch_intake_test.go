package external_test

import (
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// emailDecision is Send-eligibility of an address on email for a Broadcast in Acme.
func emailDecision(t *testing.T, env *testhelper.TestEnv, address string) eligibility.Decision {
	t.Helper()
	return emailDecisionIn(t, env, fixtures.AcmeID, address)
}

// emailDecisionIn is emailDecision in the Workspace.
func emailDecisionIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(workspaceID), eligibility.CheckInput{
		Channel: channels.Email, Destination: address, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	return d
}

// emailConsentAt is the evidence of email consent an upsert item carries, given at the time
// passed (none when it is zero).
func emailConsentAt(at time.Time) externalapi.OptImportedConsentEvidence {
	ev := externalapi.ImportedConsentEvidence{Wording: "Send me the newsletter", Source: "old platform", Brand: "Acme"}
	if !at.IsZero() {
		ev.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	}
	return externalapi.NewOptImportedConsentEvidence(ev)
}

// upsertOne upserts the one item through c and returns its result.
func upsertOne(t *testing.T, c *externalapi.Client, item *externalapi.UpsertContactInput) externalapi.ContactBatchItemResult {
	t.Helper()
	// test writes: the batch upsert of one item is the operation under test: every caller asserts its status, warnings, tags or the consent it records
	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{*item}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)
	return out.Results[0]
}

// optOutOfEverything records through c that address left the Workspace's email entirely.
func optOutOfEverything(t *testing.T, c *externalapi.Client, address string) {
	t.Helper()
	// test writes: the Unsubscribe through /api is the operation under test of both callers: they assert that consent dated before it changes nothing and that the opt-out an hour after a consent withdraws that consent
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: address, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
}

// exportOf is the data export of the Contact of address.
func exportOf(t *testing.T, env *testhelper.TestEnv, address string) externalapi.ContactExportDocument {
	t.Helper()
	return exportWith(t, env.ExternalScoped(t, apitokens.ScopeContactsExport), address)
}

// exportWith is the data export of the Contact of address, read through c.
func exportWith(t *testing.T, c *externalapi.Client, address string) externalapi.ContactExportDocument {
	t.Helper()
	// test writes: the Contact export through /api is the operation under test: its callers assert the Confirmations or the refusal it answers
	res, err := c.PrivacyDataExportsCreate(t.Context(), &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(address)})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)
	return doc
}

// exportedConfirmations are the Confirmations the data export of the Contact of address holds.
func exportedConfirmations(t *testing.T, env *testhelper.TestEnv, address string) []externalapi.ContactExportConfirmation {
	t.Helper()
	return exportOf(t, env, address).Confirmations
}

// An item's Tags are added to its Contact (ADR 0138): a Tag named for the first time is created and
// recorded as contact.tagged, one the Contact has (in any case) stays as it is, and none is removed.
func TestABatchItemAddsItsTagsCreatingTheNewOnes(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		Tags:  []string{"VIP", "migrated"},
	})
	alice := exportOf(t, env, fixtures.ContactAliceEmail)
	tags := lo.Map(alice.Tags, func(tg externalapi.ContactExportTag, _ int) string { return tg.Name })

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, result.Status)
	assert.ElementsMatch(t, []string{fixtures.TagVipName, fixtures.TagNewsletterName, "migrated"}, tags)
	tagged := env.QueuedMatching(t, systemevent.ContactTagged, map[string]any{"contactId": fixtures.ContactAliceID})
	taggedNames := lo.Map(tagged, func(m testhelper.QueuedMessage, _ int) any { return m.Data["tag"] })
	assert.Equal(t, []any{"migrated"}, taggedNames, "only the new Tag is applied")
}

// An item's email consent records an imported email Confirmation with its evidence, which the
// Contact's data export reads back (ADR 0013, ADR 0138). It verifies no address (ADR 0428): the item's
// `emailVerified` does, and a Workspace that needs a Verified address mails the one it was sent for.
func TestABatchItemRecordsEmailConsentAsAnImportedConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeContactsWrite))
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeContactsExport))

	confirmed := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("consented@example.com"), EmailConsent: emailConsentAt(time.Time{}),
		EmailVerified: externalapi.NewOptBool(true),
	})
	unverified := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("silent@example.com"), EmailConsent: emailConsentAt(time.Time{}),
	})
	noEmail := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("no-email"), EmailConsent: emailConsentAt(time.Time{}),
	})
	exported := exportWith(t, reader, "consented@example.com").Confirmations

	assert.Equal(t, externalapi.ContactBatchStatusCreated, confirmed.Status)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, unverified.Status)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, noEmail.Status, "consent for an address the contact lacks")
	exportedChannels := lo.Map(exported, func(c externalapi.ContactExportConfirmation, _ int) string { return c.Channel })
	require.Equal(t, []string{string(channels.Email)}, exportedChannels)
	assert.Equal(t, "imported", exported[0].Provenance)
	assert.Equal(t, "old platform", exported[0].Source.Value)
	consented := emailDecisionIn(t, env, fixtures.ConfirmingID, "consented@example.com")
	assert.True(t, consented.Eligible)
	silent := emailDecisionIn(t, env, fixtures.ConfirmingID, "silent@example.com")
	assert.Equal(t, skipreason.AddressNotVerified, silent.Reason, "a consent verifies no address")
	env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{
		"email": "consented@example.com", "provenance": "imported", "wording": "Send me the newsletter", "brand": "Acme",
	})
}

// Recording consent lifts no refusal (ADR 0121): an item's email consent given after the address
// left entirely records its Confirmation, and the opt-out of everything stands.
func TestEmailConsentOverAnOptOutOfEverythingLiftsNothing(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	clock.Advance(time.Hour)

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.UnsubscribeAcmeLeftEntirelyDestination), EmailConsent: emailConsentAt(time.Time{}),
	})
	exported := exportedConfirmations(t, env, fixtures.UnsubscribeAcmeLeftEntirelyDestination)
	decision := emailDecision(t, env, fixtures.UnsubscribeAcmeLeftEntirelyDestination)

	assert.Equal(t, externalapi.ContactBatchStatusCreated, result.Status)
	exportedSources := lo.Map(exported, func(c externalapi.ContactExportConfirmation, _ int) string { return c.Source.Value })
	assert.Equal(t, []string{"old platform"}, exportedSources)
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
}

// Consent an item says was given before the address left changes nothing (ADR 0154): the row is
// written, no Confirmation is recorded, and the consent joins the history as superseded.
func TestEmailConsentOlderThanTheOptOutChangesNothing(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("left@example.com")})
	optOutOfEverything(t, c, "left@example.com")
	clock.Advance(time.Hour)

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("left@example.com"), EmailConsent: emailConsentAt(clock.Now().Add(-24 * time.Hour)),
	})
	exported := exportedConfirmations(t, env, "left@example.com")

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, result.Status)
	assert.Empty(t, exported)
	env.QueuedOne(t, systemevent.ContactConsentSuperseded, map[string]any{
		"email": "left@example.com", "channel": string(channels.Email), "observation": "start",
	})
}

// A consent time in the future is dropped and the consent recorded as given now, with a warning
// (ADR 0138): an opt-out an hour later still applies, which a consent dated a day ahead would have
// superseded.
func TestAConsentTimeInTheFutureIsStampedNowWithAWarning(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("early@example.com"), EmailConsent: emailConsentAt(clock.Now().Add(24 * time.Hour)),
	})
	confirmed := exportedConfirmations(t, env, "early@example.com")
	clock.Advance(time.Hour)
	optOutOfEverything(t, c, "early@example.com")
	withdrawn := exportedConfirmations(t, env, "early@example.com")

	assert.Equal(t, externalapi.ContactBatchStatusCreated, result.Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{
		externalapi.ContactBatchWarningEmailNotVerified, externalapi.ContactBatchWarningConsentTimeInFuture,
	}, result.Warnings)
	confirmedSources := lo.Map(confirmed, func(c externalapi.ContactExportConfirmation, _ int) string { return c.Source.Value })
	assert.Equal(t, []string{"old platform"}, confirmedSources)
	assert.Empty(t, withdrawn, "the opt-out an hour later withdrew it")
}

// A Custom field value its field's type does not read refuses the item, naming the field (ADR
// 0125, ADR 0138); the other items are written, and a key seen for the first time declares its
// field by use.
func TestABatchItemWithAWronglyTypedCustomFieldFailsNamingTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	fields := func(key, raw string) externalapi.OptNilJSONObject {
		return externalapi.NewOptNilJSONObject(externalapi.JSONObject{key: jx.Raw(raw)})
	}

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("typed-text@example.com"), CustomFields: fields("courses_completed", `"42"`)},
		{Email: externalapi.NewOptNilEmailAddress("typed-number@example.com"), CustomFields: fields("courses_completed", `42`)},
		{Email: externalapi.NewOptNilEmailAddress("typed-new@example.com"), CustomFields: fields("first_seen_key", `"anything"`)},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	statuses := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })

	assert.Equal(t, []externalapi.ContactBatchStatus{
		externalapi.ContactBatchStatusFailed, externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusCreated,
	}, statuses)
	assert.Contains(t, out.Results[0].Error.Value.Detail.Or(""), "courses_completed")
}
