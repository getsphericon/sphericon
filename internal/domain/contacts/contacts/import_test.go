package contacts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An import that only adds new Contacts creates the new ones and leaves a Contact the Workspace has
// as it is but for the refusals its row carries, which narrow and are always recorded (ADR 0138).
func TestAnImportThatOnlyAddsNewLeavesAKnownContactButForItsRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	intake := testhelper.Module[*contacts.Intake](env)
	refusal := &engagementtracking.Observation{State: engagementtracking.Denied}

	out, err := intake.Import(ctx, acme, contacts.ImportInput{
		Cause:      events.Import(42),
		OnlyAddNew: true,
		Rows: []contacts.IntakeInput{
			{
				Email:              new(fixtures.ContactAliceEmail),
				FirstName:          patch.Set("Overwritten"),
				Tags:               []string{"from-the-file"},
				EngagementTracking: engagementtracking.ContactObservations{Email: refusal},
			},
			{Email: new("only-new@example.com"), Tags: []string{"from-the-file"}},
			// A national number, read with the row's country, names the Texter.
			{Phone: new("(415) 555-0810"), Country: patch.Set("US"), FirstName: patch.Set("Overwritten")},
		},
	})
	require.NoError(t, err)
	alice, err := testhelper.Module[*contacts.Module](env).Get(ctx, acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	tracking, err := testhelper.Module[*engagementtracking.Module](env).Of(ctx, acme, channels.Email, fixtures.ContactAliceEmail)
	require.NoError(t, err)
	fresh, err := testhelper.Module[*contacts.Module](env).Get(ctx, acme, out.Items[1].Value.Contact.ID)
	require.NoError(t, err)
	texter, err := testhelper.Module[*contacts.Module](env).Get(ctx, acme, fixtures.ContactTexterID)
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.True(t, out.Items[0].Value.Kept)
	assert.False(t, out.Items[0].Value.Created)
	assert.NotEqual(t, "Overwritten", lo.FromPtr(alice.FirstName))
	assert.NotContains(t, tagNames(alice), "from-the-file")
	assert.Equal(t, engagementtracking.ReadingDenied, tracking.State, "the refusal is recorded")
	require.NoError(t, out.Items[1].Err)
	assert.True(t, out.Items[1].Value.Created)
	assert.False(t, out.Items[1].Value.Kept)
	assert.Contains(t, tagNames(fresh), "from-the-file")
	require.NoError(t, out.Items[2].Err)
	assert.True(t, out.Items[2].Value.Kept)
	assert.Equal(t, "Tess", lo.FromPtr(texter.FirstName))
}

// What an import's rows publish carries the job's cause, as history, a Contact it creates has the
// source `import`, and the rows record no Audit entry: the job records one for the whole import.
func TestAnImportMarksWhatItsRowsPublishAndAuditsNothingItself(t *testing.T) {
	env := testhelper.Setup(t)
	intake := testhelper.Module[*contacts.Intake](env)

	out, err := intake.Import(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contacts.ImportInput{
		Cause: events.Import(42),
		Rows:  []contacts.IntakeInput{{Email: new("caused@example.com")}},
	})
	require.NoError(t, err)
	live := env.QueuedEnvelopes(t, systemevent.ContactCreated)
	created := lo.Filter(env.StoredEvents(t, systemevent.ContactCreated), func(e *ent.Event, _ int) bool {
		return lo.FromPtr(e.ContactID) == out.Items[0].Value.Contact.ID
	})
	audited := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)

	require.NoError(t, out.Items[0].Err)
	createdFor := lo.Map(created, func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
	require.Equal(t, []int64{out.Items[0].Value.Contact.ID}, createdFor)
	assert.True(t, events.WasHistory(created[0]), "history")
	assert.Empty(t, live, "history is queued for no live consumer")
	assert.Equal(t, createdvia.Import, out.Items[0].Value.Contact.CreatedVia)
	assert.Empty(t, audited)
}

// A row whose keys name two Contacts is written to the one the keys' rank picks, without the keys
// of the other, and warned (ADR 0138): the email names Alice and the phone the Texter, so Alice is
// written and keeps no phone, and the Texter is left as it was.
func TestAnImportRowWhoseKeysNameTwoContactsIsWrittenByTheKeysRank(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	intake := testhelper.Module[*contacts.Intake](env)

	out, err := intake.Import(ctx, acme, contacts.ImportInput{
		Cause: events.Import(42),
		Rows: []contacts.IntakeInput{{
			Email: new(fixtures.ContactAliceEmail), Phone: new(fixtures.ContactTexterPhone), City: patch.Set("Lisbon"),
		}},
	})
	require.NoError(t, err)
	alice, err := testhelper.Module[*contacts.Module](env).Get(ctx, acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	texter, err := testhelper.Module[*contacts.Module](env).Get(ctx, acme, fixtures.ContactTexterID)
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.EqualValues(t, fixtures.ContactAliceID, out.Items[0].Value.Contact.ID)
	assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
	assert.Equal(t, "Lisbon", lo.FromPtr(alice.City))
	assert.Nil(t, alice.Phone)
	assert.Equal(t, fixtures.ContactTexterPhone, lo.FromPtr(texter.Phone))
	assert.Nil(t, texter.City)
}

func TestABatchUpsertFillsTheContactNamedByEmailWithoutAnotherContactsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	intake := testhelper.Module[*contacts.Intake](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	out, err := intake.UpsertBatch(t.Context(), acme, createdvia.API, []contacts.IntakeInput{{
		Email: new(fixtures.ContactAliceEmail), Phone: new(fixtures.ContactTexterPhone), VouchedKeys: true, City: patch.Set("Lisbon"),
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
	alice, err := testhelper.Module[*contacts.Module](env).Get(t.Context(), acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Nil(t, alice.Phone)
	assert.Equal(t, "Lisbon", lo.FromPtr(alice.City))
}

// The intake's verdicts on rows it is not given judge them as it would, writing nothing: a row
// without a key and an address that is none are refused, a role's address is warned.
func TestTheIntakeJudgesRowsWithoutWritingThem(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	intake := testhelper.Module[*contacts.Intake](env)

	verdicts, err := intake.Verdicts(t.Context(), acme, []contacts.IntakeInput{
		{FirstName: patch.Set("Nobody")},
		{Email: new("not an address")},
		{Email: new("info@example.com")},
	})
	require.NoError(t, err)
	unwritten, err := testhelper.Module[*contacts.Module](env).Resolve(t.Context(), acme, contacts.AliasKeys{Email: new("info@example.com")})
	require.NoError(t, err)

	refused := lo.Map(verdicts.Items, func(it batch.Item[contacts.AddressTraits], _ int) bool { return it.Err != nil })
	require.Equal(t, []bool{true, true, false}, refused, "one verdict per row, in order")
	require.ErrorIs(t, verdicts.Items[0].Err, contacts.ErrIdentityRequired)
	require.ErrorContains(t, verdicts.Items[1].Err, "invalid email")
	require.NoError(t, verdicts.Items[2].Err)
	assert.Equal(t, []contacts.Warning{contacts.WarningRoleEmail}, verdicts.Items[2].Value.Warnings)
	assert.Nil(t, unwritten)
}

// An imported row whose address looks like a typo of a big mailbox domain is written with the
// address as given and warned with the suggestion (ADR 0238), by the run and by the verdicts the
// preview reads.
func TestAnImportRowWithALikelyTypoIsWrittenAsGivenAndWarned(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	intake := testhelper.Module[*contacts.Intake](env)
	rows := []contacts.IntakeInput{{Email: new("ann@yaho.com")}, {Email: new("ben@gmail.com")}}

	verdicts, err := intake.Verdicts(t.Context(), acme, rows)
	require.NoError(t, err)
	out, err := intake.Import(t.Context(), acme, contacts.ImportInput{Cause: events.Import(42), Rows: rows})
	require.NoError(t, err)

	require.NoError(t, verdicts.Items[0].Err)
	require.NoError(t, verdicts.Items[1].Err)
	// yaho.com is on the disposable list as well: the typo warning stands beside that one.
	warned := []contacts.Warning{contacts.WarningDisposableEmail, contacts.WarningEmailTypo}
	assert.Equal(t, contacts.AddressTraits{Warnings: warned, SuggestedEmail: "ann@yahoo.com"}, verdicts.Items[0].Value)
	assert.Empty(t, verdicts.Items[1].Value.Warnings)
	assert.Empty(t, verdicts.Items[1].Value.SuggestedEmail)

	require.NoError(t, out.Items[0].Err)
	require.NoError(t, out.Items[1].Err)
	written := itemEmails(out)
	assert.Equal(t, []string{"ann@yaho.com", "ben@gmail.com"}, written)
	assert.Equal(t, []contacts.Warning{
		contacts.WarningDisposableEmail, contacts.WarningEmailTypo, contacts.WarningEmailNotVerified,
	}, out.Items[0].Value.Warnings)
	assert.Equal(t, "ann@yahoo.com", out.Items[0].Value.SuggestedEmail)
	assert.Equal(t, []contacts.Warning{contacts.WarningEmailNotVerified}, out.Items[1].Value.Warnings)
	assert.Empty(t, out.Items[1].Value.SuggestedEmail)
}

// The rows of a store's customer import name no country of their own (usecase/customerimport), so a
// number without its country code is read with the country of the Contact the row's email names.
func TestAnImportRowWithATakenPhoneEndsTheSameInEveryForm(t *testing.T) {
	for _, tc := range []struct{ name, phone string }{
		{"E.164", fixtures.ContactTexterPhone},
		{"local form", "(415) 555-0810"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			acme := scoped.New(env.DB, fixtures.AcmeID)
			intake := testhelper.Module[*contacts.Intake](env)
			made, err := intake.Import(ctx, acme, contacts.ImportInput{Cause: events.Backfill(), Rows: []contacts.IntakeInput{{
				Email: new(fixtures.ContactAliceEmail), Country: patch.Set("US"),
			}}})
			require.NoError(t, err)
			require.NoError(t, made.Items[0].Err)

			out, err := intake.Import(ctx, acme, contacts.ImportInput{Cause: events.Backfill(), Rows: []contacts.IntakeInput{{
				SubjectID: new("shopify:acme:42"), Email: new(fixtures.ContactAliceEmail), Phone: new(tc.phone), City: patch.Set("Lisbon"),
			}}})
			require.NoError(t, err)

			require.NoError(t, out.Items[0].Err)
			assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
			assert.EqualValues(t, fixtures.ContactAliceID, out.Items[0].Value.Contact.ID)
			assert.Nil(t, out.Items[0].Value.Contact.Phone)
		})
	}
}

// A number without a country code, where no country is known, is left out of a row that has another
// key; a row with no other key is refused.
func TestAnImportLeavesOutANumberOfNoKnownCountry(t *testing.T) {
	env := testhelper.Setup(t)
	const local = "(415) 555-0199"

	out, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contacts.ImportInput{
		Cause: events.Backfill(),
		Rows: []contacts.IntakeInput{
			{SubjectID: new("shopify:acme:43"), Email: new("new-customer@example.com"), Phone: new(local)},
			{Phone: new(local)},
		},
	})
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.True(t, out.Items[0].Value.Created)
	assert.Nil(t, out.Items[0].Value.Contact.Phone)
	require.ErrorIs(t, out.Items[1].Err, contacts.ErrPhoneCountryRequired)
}
