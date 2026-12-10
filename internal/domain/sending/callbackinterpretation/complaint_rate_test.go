package callbackinterpretation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// newRateRun is a run whose Complaint rate is defined from its first delivery.
func newRateRun(t *testing.T, address string) *bounceRun {
	t.Helper()
	return newBounceRun(t, address, testhelper.WithComplaintRateFloor(1))
}

// reportMail reports a delivery and a complaint of one message to a recipient the Complaint rate
// counts, through the Preset named, from the Sending domain news.acme.com (no other traffic).
func (r *bounceRun) reportMail(t *testing.T, id string) {
	t.Helper()
	r.reportKinds(t, id, preset.Delivery, preset.Complaint)
}

// reportKinds reports one notice of each kind, from news.acme.com.
func (r *bounceRun) reportKinds(t *testing.T, id string, kinds ...preset.Kind) {
	t.Helper()
	for _, kind := range kinds {
		notice := preset.DeliveryNotice{ID: id + string(kind), Channel: "email", Destination: r.address, Kind: kind, SendingDomain: "news.acme.com"}
		err := r.module.Interpret(t.Context(), r.scope, callbackinterpretation.InterpretInput{Integration: r.integration, Preset: r.preset, Result: preset.Result{Notices: []preset.DeliveryNotice{notice}}})
		require.NoError(t, err)
	}
}

// complaintRate is the Complaint rate's counts of news.acme.com around now.
func (r *bounceRun) complaintRate(t *testing.T) (complaints, counted int) {
	t.Helper()
	return r.complaintRateAt(t, r.clock.Now())
}

// complaintRateAt is the Complaint rate's counts of news.acme.com in the hour around at.
func (r *bounceRun) complaintRateAt(t *testing.T, at time.Time) (complaints, counted int) {
	t.Helper()
	rates, err := testhelper.Module[*reputation.Module](r.env).Rates(t.Context(), r.scope, reputation.Window{Since: at.Add(-time.Hour), Until: at.Add(time.Hour)})
	require.NoError(t, err)
	for _, d := range rates {
		if d.Domain.Domain == "news.acme.com" {
			return d.Complaint.Numerator, d.Complaint.Denominator
		}
	}
	require.FailNow(t, "news.acme.com is not listed")
	return 0, 0
}

func TestComplaintRateCountsNoticesOfASourceThatReportedBothSidesWhenTheyArrived(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")

	r.reportMail(t, "ses") // preset ses reports complaints and deliveries
	complaints, counted := r.complaintRate(t)
	require.Equal(t, 1, complaints)
	require.Equal(t, 1, counted)
}

func TestComplaintRateKeepsTheFigureOfANoticeWhenItsSourceStopsReporting(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.declare(t, `["complaint","delivery"]`)
	arrived := r.clock.Now()
	r.reportMail(t, "before")

	// The same Integration's source now declares nothing: notices arriving afterwards are left
	// out, and the window of the notice that arrived before keeps its figure.
	r.declare(t, `[]`)
	later := arrived.Add(3 * day)
	r.clock.Set(later)
	r.reportMail(t, "after")

	complaints, counted := r.complaintRateAt(t, arrived)
	require.Equal(t, 1, complaints)
	require.Equal(t, 1, counted)
	complaints, counted = r.complaintRateAt(t, later)
	require.Zero(t, complaints)
	require.Zero(t, counted)
}

func TestComplaintRateLeavesOutMailOfAnIntegrationWithNoPreset(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")
	r.preset = ""
	r.reportMail(t, "none")
	complaints, counted := r.complaintRate(t)
	require.Zero(t, complaints)
	require.Zero(t, counted)
}
