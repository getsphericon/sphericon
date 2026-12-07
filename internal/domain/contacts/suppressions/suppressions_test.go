package suppressions_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAddNormalizesAndSuppressesInEligibility(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	got, err := registry.AddManual(ctx, s, channels.Email, "  Blocked@Example.COM ")
	require.NoError(t, err)
	assert.Equal(t, "blocked@example.com", got.Destination)
	assert.Equal(t, entsuppression.ReasonManual, got.Reason)

	verdict, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.Email, Destination: "BLOCKED@example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, verdict.Eligible)
	assert.Equal(t, skipreason.Suppressed, verdict.Reason)
}

func TestAddIsIdempotentAndKeepsTheFirstReason(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	got, err := registry.AddManual(ctx, s, channels.Email, fixtures.SuppressionGhostBounceDestination)
	require.NoError(t, err)
	assert.Equal(t, entsuppression.ReasonBounce, got.Reason)
	assert.Equal(t, int64(fixtures.SuppressionGhostBounceID), got.ID)
}

func TestAddRefusesABlankDestination(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	err := registry.Add(t.Context(), env.DB.Scoped(fixtures.AcmeID), suppressions.Entry{Destination: "   ", Reason: entsuppression.ReasonManual})
	assert.ErrorIs(t, err, suppressions.ErrDestinationEmpty)
}

// A destination longer than the contract's is refused on every path that suppresses, not only the
// one an Owner types into.
func TestAddRefusesADestinationLongerThanTheContract(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	long := strings.Repeat("a", 321)

	err := registry.Add(t.Context(), env.DB.Scoped(fixtures.AcmeID), suppressions.Entry{
		Channel: channels.Telegram, Destination: long, Reason: entsuppression.ReasonManual,
	})

	require.ErrorIs(t, err, validation.ErrTooLong)
}

func TestAddIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()

	got, err := registry.AddManual(ctx, env.DB.Scoped(fixtures.GlobexID), channels.Email, fixtures.ContactAliceEmail)
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.GlobexID), got.WorkspaceID)

	leaked, err := env.DB.Scoped(fixtures.AcmeID).Suppression().Query().
		Where(entsuppression.DestinationEQ(fixtures.ContactAliceEmail)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, leaked)
}

func TestListPagesNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	all, err := registry.List(ctx, s, pagination.Params{Page: 1, PageSize: 100}, suppressions.ListFilter{})
	require.NoError(t, err)
	first, err := registry.List(ctx, s, pagination.Params{Page: 1, PageSize: 2}, suppressions.ListFilter{})
	require.NoError(t, err)
	suppressionID := func(s *ent.Suppression, _ int) int64 { return s.ID }
	newestTwo := lo.Slice(lo.Map(all.Items, suppressionID), 0, 2)
	firstIDs := lo.Map(first.Items, suppressionID)
	assert.Equal(t, newestTwo, firstIDs, "the first page is the two newest")
	assert.Equal(t, all.TotalItems, first.TotalItems)
	assert.Greater(t, all.Items[0].ID, all.Items[1].ID)
}

func TestRemoveLiftsAndReportsAMissingOrLiftedRow(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	added, err := registry.AddManual(ctx, s, channels.Email, "gone@example.com")
	require.NoError(t, err)
	require.NoError(t, registry.Remove(ctx, s, added.ID))

	err = registry.Remove(ctx, s, added.ID)
	require.ErrorIs(t, err, suppressions.ErrNotFound, "a lifted row cannot be lifted again")
	require.ErrorIs(t, registry.Remove(ctx, s, 987654321), suppressions.ErrNotFound)

	kept, err := s.Suppression().Get(ctx, added.ID)
	require.NoError(t, err)
	assert.NotNil(t, kept.LiftedAt)
}

func TestNormalizeDestinationTrimsAndLowerCases(t *testing.T) {
	assert.Equal(t, "a@x.com", emailcase.Of(" A@X.com "))
}

func TestNormalizeDestinationProperties(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		raw := rapid.String().Draw(t, "raw")
		once := emailcase.Of(raw)
		assert.Equal(t, once, emailcase.Of(once), "idempotent")
		assert.Equal(t, strings.ToLower(once), once, "no lower-case form left")
		assert.Equal(t, strings.TrimSpace(once), once, "trimmed")
	})
}

func TestForEventSuppressesAComplaintAndAHardBounceOnly(t *testing.T) {
	complaint, ok := suppressions.ForEvent(systemevent.EmailComplained, "")
	assert.True(t, ok)
	assert.Equal(t, entsuppression.ReasonComplaint, complaint)

	hard, ok := suppressions.ForEvent(systemevent.EmailBounced, systemevent.BounceKindHard)
	assert.True(t, ok)
	assert.Equal(t, entsuppression.ReasonBounce, hard)

	_, soft := suppressions.ForEvent(systemevent.EmailBounced, systemevent.BounceKindSoft)
	assert.False(t, soft)
	_, other := suppressions.ForEvent(systemevent.EmailOpened, "")
	assert.False(t, other)
}

// A typed number is suppressed on sms in E.164, and SMS Send-eligibility refuses it; text that is
// no phone number with its country code is refused on the destination.
func TestAManualSMSSuppressionStoresTheNumberInE164(t *testing.T) {
	env := testhelper.Setup(t)
	registry := testhelper.Module[*suppressions.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	got, err := registry.AddManual(ctx, s, channels.SMS, " +1 (415) 555-0132 ")
	require.NoError(t, err)
	assert.Equal(t, "+14155550132", got.Destination)
	assert.Equal(t, channels.SMS, got.Channel)

	verdict, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.SMS, Destination: "+14155550132", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.Suppressed, verdict.Reason)

	for _, typed := range []string{"4155550132", "not a number", "+1"} {
		_, err := registry.AddManual(ctx, s, channels.SMS, typed)
		assert.ErrorIs(t, err, suppressions.ErrDestinationInvalid, typed)
	}
}
