package external_test

import (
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
	"github.com/getsphericon/sphericon/ent/tag"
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

// confirmationSources are the sources of the stored Confirmations of the address in Acme.
func confirmationSources(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	rows, err := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.AcmeID), confirmation.Destination(address)).Order(confirmation.ByID()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Confirmation, _ int) string { return lo.FromPtr(c.Source) })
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

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, result.Status)
	tags, err := env.Unscoped.Tag.Query().Where(tag.HasContactsWith(contact.ID(fixtures.ContactAliceID))).Select(tag.FieldName).Strings(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{fixtures.TagVipName, fixtures.TagNewsletterName, "migrated"}, tags)
	tagged := env.QueuedMatching(t, systemevent.ContactTagged, map[string]any{"contactId": fixtures.ContactAliceID})
	taggedNames := lo.Map(tagged, func(m testhelper.QueuedMessage, _ int) any { return m.Data["tag"] })
	assert.Equal(t, []any{"migrated"}, taggedNames, "only the new Tag is applied")
}

// An item's email consent records an imported email Confirmation with its evidence. It verifies no
// address (ADR 0428): the item's `emailVerified` does, and a Workspace that needs a Verified address
// mails the one it was sent for.
func TestABatchItemRecordsEmailConsentAsAnImportedConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeContactsWrite))

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("consented@example.com"), EmailConsent: emailConsentAt(time.Time{}), EmailVerified: externalapi.NewOptBool(true)},
		{Email: externalapi.NewOptNilEmailAddress("silent@example.com"), EmailConsent: emailConsentAt(time.Time{})},
		{SubjectID: externalapi.NewOptNilString("no-email"), EmailConsent: emailConsentAt(time.Time{})},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := contactStatuses(out)
	assert.Equal(t, []externalapi.ContactBatchStatus{
		externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusCreated,
		externalapi.ContactBatchStatusFailed, // consent for an address the contact lacks
	}, statuses)
	recorded, err := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.ConfirmingID), confirmation.Destination("consented@example.com")).All(t.Context())
	require.NoError(t, err)
	evidence := lo.Map(recorded, func(c *ent.Confirmation, _ int) []string {
		return []string{string(c.Channel), string(c.Provenance), lo.FromPtr(c.Source), lo.FromPtr(c.Wording), lo.FromPtr(c.Brand)}
	})
	assert.Equal(t, [][]string{{"email", "imported", "old platform", "Send me the newsletter", "Acme"}}, evidence)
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

	assert.Equal(t, externalapi.ContactBatchStatusCreated, result.Status)
	sources := confirmationSources(t, env, fixtures.UnsubscribeAcmeLeftEntirelyDestination)
	assert.Equal(t, []string{"old platform"}, sources)
	decision := emailDecision(t, env, fixtures.UnsubscribeAcmeLeftEntirelyDestination)
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
}

// Consent an item says was given before the address left changes nothing (ADR 0154): the row is
// written, no Confirmation is recorded, and the consent joins the history as superseded. Pat left
// every email on 2026-01-02.
func TestEmailConsentOlderThanTheOptOutChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite))
	const address = "pat@peopledesk.test"

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(address), EmailConsent: emailConsentAt(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	})

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, result.Status)
	confirmations := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(address)).IDsX(t.Context())
	assert.Empty(t, confirmations)
	env.QueuedOne(t, systemevent.ContactConsentSuperseded, map[string]any{
		"email": address, "channel": string(channels.Email), "observation": "start",
	})
}

// A consent time in the future is dropped and the consent recorded as given now, with a warning
// (ADR 0138): the stamp a later opt-out is compared with says now, not a day ahead.
func TestAConsentTimeInTheFutureIsStampedNowWithAWarning(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	result := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("early@example.com"), EmailConsent: emailConsentAt(clock.Now().Add(24 * time.Hour)),
	})

	assert.Equal(t, externalapi.ContactBatchStatusCreated, result.Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{
		externalapi.ContactBatchWarningEmailNotVerified, externalapi.ContactBatchWarningConsentTimeInFuture,
	}, result.Warnings)
	confirmed := confirmationSources(t, env, "early@example.com")
	assert.Equal(t, []string{"old platform"}, confirmed)
	stamp := env.Unscoped.ConsentStamp.Query().Where(consentstamp.WorkspaceID(fixtures.AcmeID), consentstamp.Destination("early@example.com")).OnlyX(t.Context())
	assert.Equal(t, clock.Now(), lo.FromPtr(stamp.ConfirmationOccurredAt).UTC())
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
