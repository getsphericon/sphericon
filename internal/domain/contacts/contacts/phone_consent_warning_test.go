package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

var smsEvidence = confirmations.Evidence{Wording: "I agree to texts", Source: "form", Brand: "Stark"}

// replacePhone is a vouched write that gives the Contact of the subject the phone number. vouch-1's
// phone has a Confirmation (ConfirmationVouched1Phone), vouch-2's has none.
func replacePhone(t *testing.T, m *contacts.Intake, s *scoped.Scoped, subject, number string, consent *confirmations.Evidence) []contacts.Warning {
	t.Helper()
	// test writes: the vouched write is the operation under test, and its warnings are what the tests read
	out, err := m.UpsertBatch(t.Context(), s, createdvia.API, []contacts.IntakeInput{{
		SubjectID: new(subject), Phone: new(number), VouchedKeys: true, SMSConsent: consent,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	return out.Items[0].Value.Warnings
}

// ADR 0274: consent to texts is for a number, so a replaced number that had a Confirmation and whose
// replacement has none says so. The item is still written and the old number keeps its Confirmation.
func TestReplacingAConfirmedPhoneWarnsThatItsConsentDidNotMove(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)

	warnings := replacePhone(t, testhelper.Module[*contacts.Intake](env), acme, "vouch-1", "+14155572901", nil)

	assert.Equal(t, []contacts.Warning{contacts.WarningPhoneConsentNotCarried}, warnings)
	got, err := m.Get(t.Context(), acme, fixtures.ContactVouched1ID)
	require.NoError(t, err)
	assert.Equal(t, "+14155572901", *got.Phone, "the item is written")
	sms := channelOf(t, env, acme, fixtures.ContactVouched1ID, channels.SMS)
	assert.Empty(t, sms.Confirmation, "the new number has no Confirmation")
	kept, err := acme.Confirmation().Query().Where(confirmation.DestinationEQ(fixtures.ConfirmationVouched1PhoneDestination)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept, "the old number keeps its Confirmation")
}

// A caller that sends smsConsent with the new number sees no warning.
func TestReplacingAConfirmedPhoneWithItsConsentDoesNotWarn(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	warnings := replacePhone(t, testhelper.Module[*contacts.Intake](env), acme, "vouch-1", "+14155572902", &smsEvidence)

	assert.Empty(t, warnings)
	sms := channelOf(t, env, acme, fixtures.ContactVouched1ID, channels.SMS)
	assert.NotEmpty(t, sms.Confirmation)
}

func TestReplacingAPhoneThatWasNotConfirmedDoesNotWarn(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	warnings := replacePhone(t, testhelper.Module[*contacts.Intake](env), acme, "vouch-2", "+14155572903", nil)
	assert.Empty(t, warnings)
}

func TestReplacingAConfirmedPhoneWithANumberThatHasItsOwnConfirmationDoesNotWarn(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	warnings := replacePhone(t, testhelper.Module[*contacts.Intake](env), acme, "vouch-1", fixtures.ConfirmationVouchedOwnNumberDestination, nil)
	assert.Empty(t, warnings)
}

func TestRepeatingAConfirmedPhoneDoesNotWarn(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	warnings := replacePhone(t, testhelper.Module[*contacts.Intake](env), acme, "vouch-1", fixtures.ConfirmationVouched1PhoneDestination, nil)
	assert.Empty(t, warnings)
}

func TestFillingAPhoneForTheFirstTimeDoesNotWarn(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, createdvia.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-5"), Phone: new("+14155572905"), VouchedKeys: true,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)

	assert.Empty(t, out.Items[0].Value.Warnings)
}

// A changed email raises no such warning, even where the old address had a Confirmation.
func TestReplacingAnEmailRaisesNoPhoneConsentWarning(t *testing.T) {
	env := testhelper.Setup(t)
	_, acme := vouched(env)

	out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, createdvia.API, []contacts.IntakeInput{{
		SubjectID: new("vouch-1"), Email: new("moved.vouch1@example.com"), VouchedKeys: true,
	}})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)

	assert.Equal(t, []contacts.Warning{contacts.WarningEmailNotVerified}, out.Items[0].Value.Warnings)
}

// UpsertIn, the door of an Identify, which carries no consent, warns the same.
func TestAnUpsertInThatReplacesAConfirmedPhoneWarns(t *testing.T) {
	env := testhelper.Setup(t)
	m, acme := vouched(env)

	res, err := m.Upsert(t.Context(), acme, createdvia.EventSource, contacts.UpsertInput{
		SubjectID: new("vouch-1"), Phone: new("+14155572906"), VouchedKeys: true,
	})
	require.NoError(t, err)

	assert.Equal(t, []contacts.Warning{contacts.WarningPhoneConsentNotCarried}, res.Warnings)
}
