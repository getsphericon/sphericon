package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
)

// softRunReasons are the reasons Relayworks holds address suppressed for.
func softRunReasons(t *testing.T, env *testhelper.TestEnv, address string) []suppressionfact.Reason {
	t.Helper()
	rows, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.RelayworksID), suppression.Destination(address), suppression.LiftedAtIsNil()).
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Suppression, _ int) suppressionfact.Reason { return row.Reason })
}

// Relayworks' mailbox has bounced four times in the four days from the hooks' clock
// (fixtures/events.yml): the fifth bounce makes a Soft bounce run once the run spans seven days.
func TestPostmarkMailboxBouncesSuppressAfterSevenDays(t *testing.T) {
	for _, tc := range []struct {
		name string
		at   time.Time
		want []suppressionfact.Reason
	}{
		{"seven days after the first", hookClock.Add(7 * 24 * time.Hour), []suppressionfact.Reason{suppressionfact.SoftBounceRun}},
		{"a second short of seven days", hookClock.Add(7*24*time.Hour - time.Second), []suppressionfact.Reason{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return tc.at }))
			// The provider has no classification for this bounce. Its SMTP diagnostic names the mailbox.
			body := `{"RecordType":"Bounce","ID":5,"Type":"Unknown","Email":"mailbox-full@example.com","Details":"452 4.2.2 mailbox full"}`

			rec := postmarkPost(t, env, fixtures.IntegrationRelayworksPostmarkIngestKey, postmarkUser, postmarkToken, body)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			reasons := softRunReasons(t, env, "mailbox-full@example.com")
			assert.Equal(t, tc.want, reasons)
		})
	}
}

// Each of the five signed samples records the status code of its diagnostic or subtype for its
// recipients, and counts into a Soft bounce run only the notices whose origin is certain: none of
// those for preview@, which Acme asked a Test send to, with an absent or rewritten message id.
func TestSESBounceSamplesRecordTheCodesTheRunCounts(t *testing.T) {
	for _, tc := range []struct {
		sample            string
		preview, fallback string
	}{
		{"run-1", "4.2.2", "4.2.2"},
		{"run-2", "4.1.1", ""},
		{"run-3", "4.2.2", "4.3.4"},
		{"run-4", "4.2.2", "4.6.0"},
		{"run-5", "4.2.2", "4.6.0"},
	} {
		t.Run(tc.sample, func(t *testing.T) {
			env, _ := setupPreviewHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, snsNotification(t, tc.sample))

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			preview := failuresFor(t, env, "preview@example.com")
			subtype := failuresFor(t, env, "subtype@example.com")
			previewCodes := lo.Map(preview, func(fact sendingevents.MessageDelivery, _ int) string { return fact.StatusCode })
			subtypeCodes := lo.Map(subtype, func(fact sendingevents.MessageDelivery, _ int) string { return fact.StatusCode })
			counted := lo.Map(preview, func(fact sendingevents.MessageDelivery, _ int) bool { return !fact.EmailRunAt.IsZero() })
			surfaces := lo.Map(preview, func(fact sendingevents.MessageDelivery, _ int) string { return string(fact.Surface) })
			run := failuresFor(t, env, "run@example.com")
			// run@ was never Test-sent to, so its bounce counts whatever message id the notice names.
			runCounted := lo.Map(run, func(fact sendingevents.MessageDelivery, _ int) bool { return !fact.EmailRunAt.IsZero() })
			assert.Equal(t, []string{tc.preview}, previewCodes)
			assert.Equal(t, []string{tc.fallback}, subtypeCodes)
			assert.Equal(t, []bool{false}, counted)
			assert.Equal(t, []bool{true}, runCounted)
			assert.Equal(t, []string{""}, surfaces)
		})
	}
}

// Relayworks holds four bounces over the last eight days of each of run@, policy@ and subtype@, and
// three of preview@ (fixtures/events.yml): the next signed sample is their fifth and preview@'s
// fourth. Only run@'s status is one that counts.
func TestSESOnlySuppressesTheRecipientWithFiveQualifyingBounces(t *testing.T) {
	env, _ := setupPreviewHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationRelayworksSnsIngestKey, snsNotification(t, "run-5"))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	run := softRunReasons(t, env, "run@example.com")
	four := softRunReasons(t, env, "preview@example.com")
	policy := softRunReasons(t, env, "policy@example.com")
	subtype := softRunReasons(t, env, "subtype@example.com")
	assert.Equal(t, []suppressionfact.Reason{suppressionfact.SoftBounceRun}, run)
	assert.Empty(t, four, "a fourth bounce is no run")
	assert.Empty(t, policy)
	assert.Empty(t, subtype)
}
