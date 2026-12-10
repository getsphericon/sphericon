package callbackinterpretation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// reportMail reports a delivery and a complaint of one message to a recipient the Complaint rate
// counts, through the Preset named, from the Sending domain news.acme.com (no other traffic).
func (r *bounceRun) reportMail(t *testing.T, id string) {
	t.Helper()
	for _, kind := range []preset.Kind{preset.Delivery, preset.Complaint} {
		notice := preset.DeliveryNotice{ID: id + string(kind), Channel: "email", Destination: r.address, Kind: kind, SendingDomain: "news.acme.com"}
		err := r.module.Interpret(t.Context(), r.scope, callbackinterpretation.InterpretInput{Integration: r.integration, Preset: r.preset, Result: preset.Result{Notices: []preset.DeliveryNotice{notice}}})
		require.NoError(t, err)
	}
}

// complaintRate is the Complaint rate's counts of news.acme.com around now.
func (r *bounceRun) complaintRate(t *testing.T) (complaints, counted int) {
	t.Helper()
	now := r.clock.Now()
	rates, err := reputation.New(1).Rates(t.Context(), r.scope, reputation.Window{Since: now.Add(-time.Hour), Until: now.Add(time.Hour)})
	require.NoError(t, err)
	for _, d := range rates {
		if d.Domain.Domain == "news.acme.com" {
			return d.Complaint.Numerator, d.Complaint.Denominator
		}
	}
	require.FailNow(t, "news.acme.com is not listed")
	return 0, 0
}

func TestComplaintRateCountsNoticesOfASourceThatReportedComplaintsWhenTheyArrived(t *testing.T) {
	r := newBounceRun(t, "someone@yahoo-hosted.test")

	r.reportMail(t, "ses") // preset ses reports complaints
	complaints, counted := r.complaintRate(t)
	require.Equal(t, 1, complaints)
	require.Equal(t, 1, counted)

	// The Integration's source now reports no complaints; notices arriving afterwards are left out
	// and the notice that arrived before keeps its figure.
	r.preset = "generic"
	row, err := r.scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeGenericAID)
	require.NoError(t, err)
	r.integration = row
	r.reportMail(t, "generic")
	complaints, counted = r.complaintRate(t)
	require.Equal(t, 1, complaints, "the generic notices do not join the rate")
	require.Equal(t, 1, counted)
}

func TestComplaintRateLeavesOutMailOfAnIntegrationWithNoPreset(t *testing.T) {
	r := newBounceRun(t, "someone@yahoo-hosted.test")
	r.preset = ""
	r.reportMail(t, "none")
	complaints, counted := r.complaintRate(t)
	require.Zero(t, complaints)
	require.Zero(t, counted)
}
