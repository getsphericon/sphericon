package contacts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// vouched is the module and the scope of Stark, whose Contacts hold a subjectId, an email and a phone.
func vouched(env *testhelper.TestEnv) (*contacts.Module, *ent.Scoped) {
	return testhelper.Module[*contacts.Module](env), env.DB.Scoped(fixtures.StarkID)
}

// ADR 0265: a write the customer's server vouches for replaces the email and the phone of a Contact
// it finds by its subjectId; a phone without a country code is read with the Contact's country.
func TestAVouchedWriteReplacesTheEmailAndPhoneOfAContactFoundBySubjectID(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)
	id := int64(fixtures.ContactVouched1ID)

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-1"), Email: new("New.Vouch1@example.com"), Phone: new("(415) 557-2802"), VouchedKeys: true,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	got, err := m.Get(t.Context(), acme, id)
	require.NoError(t, err)

	assert.Equal(t, "new.vouch1@example.com", got.Email.String())
	assert.Equal(t, "+14155572802", lo.FromPtr(got.Phone))
	assert.Equal(t, "vouch-1", lo.FromPtr(got.SubjectID), "the subjectId stays")
	assert.Equal(t, id, out.Items[0].Value.Contact.ID)
}

// A vouched write without a subjectId, or whose subjectId finds no Contact, or that finds the
// Contact by another key, fills only.
func TestAVouchedWriteThatDoesNotFindTheContactBySubjectIDOnlyFills(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)
	id := int64(fixtures.ContactVouched2ID)

	_, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{
		{Email: new("keep.vouch2@example.com"), Phone: new("+14155572812"), VouchedKeys: true},
		{SubjectID: new("vouch-2-other"), Email: new("keep.vouch2@example.com"), Phone: new("+14155572813"), VouchedKeys: true},
	})
	require.NoError(t, err)
	got, err := m.Get(t.Context(), acme, id)
	require.NoError(t, err)

	assert.Equal(t, "+14155572811", lo.FromPtr(got.Phone))
	assert.Equal(t, "keep.vouch2@example.com", got.Email.String())
}

// A write that is not vouched for (a CSV import row, a form) only fills, whatever its subjectId.
func TestAnImportRowWithASubjectIDOnlyFills(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)
	id := int64(fixtures.ContactVouched3ID)

	out, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), acme, contacts.ImportInput{Cause: events.Import(1), Rows: []contacts.IntakeInput{{
		SubjectID: new("vouch-3"), Email: new("other.vouch3@example.com"),
	}}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	got, err := m.Get(t.Context(), acme, id)
	require.NoError(t, err)

	assert.Equal(t, "keep.vouch3@example.com", got.Email.String())
}

// A new address another Contact holds is left out with the two-Contacts warning, the rest of the
// item is written, and both Contacts keep their addresses.
func TestAVouchedWriteLeavesOutATakenAddressAndWarns(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)
	id := int64(fixtures.ContactVouched4ID)

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-4"), Email: new(fixtures.ContactAddress2OtherEmail), FirstName: patch.Set("Written"), VouchedKeys: true,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	got, err := m.Get(t.Context(), acme, id)
	require.NoError(t, err)
	taken, err := m.Get(t.Context(), acme, fixtures.ContactAddress2OtherID)
	require.NoError(t, err)

	assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
	assert.Equal(t, "mine.vouch4@example.com", got.Email.String())
	assert.Equal(t, "Written", lo.FromPtr(got.FirstName))
	assert.Equal(t, fixtures.ContactAddress2OtherEmail, taken.Email.String())
}

// A vouched write that fills a key another Contact holds still fails, as it does today.
func TestAVouchedWriteThatFillsATakenAddressStillFails(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-5"), Email: new(fixtures.ContactAddress2OtherEmail), VouchedKeys: true,
	}})
	require.NoError(t, err)

	require.ErrorIs(t, out.Items[0].Err, contacts.ErrEmailTaken)
}

// A vouched write that repeats the Contact's keys and attributes keeps its revision.
func TestAVouchedWriteThatChangesNothingKeepsTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)
	c, err := m.Get(t.Context(), acme, fixtures.ContactVouched6ID)
	require.NoError(t, err)

	_, err = testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-6"), Email: new("Same.Vouch6@example.com"), Phone: new("+14155572841"), VouchedKeys: true,
	}})
	require.NoError(t, err)
	got, err := m.Get(t.Context(), acme, c.ID)
	require.NoError(t, err)

	assert.Equal(t, c.Revision, got.Revision)
	assert.True(t, c.UpdatedAt.Equal(got.UpdatedAt))
}

// The Unsubscribes of the old address follow a replacement a vouched write makes, as they do an edit's.
func TestAVouchedReplacementCarriesTheUnsubscribesOfTheOldAddress(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)
	id := int64(fixtures.ContactVouched7ID)

	_, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-7"), Email: new("new.vouch7@example.com"), VouchedKeys: true,
	}})
	require.NoError(t, err)

	email := channelOf(t, env, acme, id, channels.Email)
	assert.Equal(t, "new.vouch7@example.com", *email.Destination)
	assert.Equal(t, eligibility.StateOptedOut, email.State)
	assert.Equal(t, map[sendingsource.Source]unsubscribevia.Via{sendingsource.Everything(): unsubscribevia.Link}, viasBySource(email))
}

// Consent an item carries for an email left out as another Contact's is recorded for no address:
// not for the Contact, which does not hold it, and not for the Contact that does.
func TestConsentForAnEmailLeftOutAsTakenIsRecordedForNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)
	evidence := &confirmations.Evidence{Wording: "I agree", Source: "form", Brand: "Stark"}

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-8"), Email: new(fixtures.ContactAddress2OtherEmail), VouchedKeys: true,
		EmailConsent: evidence,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)

	assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
	own := channelOf(t, env, acme, fixtures.ContactVouched8ID, channels.Email)
	holder := channelOf(t, env, acme, fixtures.ContactAddress2OtherID, channels.Email)
	assert.Empty(t, own.Confirmation, "the Contact keeps its address, which gave none")
	assert.Empty(t, holder.Confirmation, "the address's holder gave none")
}
