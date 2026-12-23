package callbackinterpretation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// newRateRun is a run whose Complaint rate is defined from its first delivery.
func newRateRun(t *testing.T, address string) *bounceRun {
	t.Helper()
	return newBounceRun(t, address, testhelper.WithComplaintRateFloor(1))
}

// reportMail reports a delivery and a complaint of one message to a recipient the Complaint rate
// counts, through the adapter named, from the Sending domain news.acme.com (no other traffic).
func (r *bounceRun) reportMail(t *testing.T, id string) {
	t.Helper()
	r.reportKinds(t, id, inboundfacts.Delivery, inboundfacts.Complaint)
}

// reportKinds reports one notice of each kind, from news.acme.com.
func (r *bounceRun) reportKinds(t *testing.T, id string, kinds ...inboundfacts.Kind) {
	t.Helper()
	for _, kind := range kinds {
		notice := inboundfacts.DeliveryNotice{ID: id + string(kind), Channel: "email", Destination: r.address, Kind: kind, SendingDomain: r.domain}
		// test writes: the test checks which accepted notices count toward the complaint rate.
		err := r.module.Interpret(t.Context(), r.scope, callbackinterpretation.InterpretInput{Integration: r.integration, Adapter: r.source, Result: inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{notice}}})
		require.NoError(t, err)
	}
}

// rateCounts are the Complaint rate's counts: the complaints and the mail they are counted against.
type rateCounts struct{ Complaints, Counted int }

// complaintRate is the Complaint rate's counts of news.acme.com around now.
func (r *bounceRun) complaintRate(t *testing.T) rateCounts {
	t.Helper()
	return r.complaintRateAt(t, r.clock.Now())
}

// complaintRateAt is the Complaint rate's counts of news.acme.com in the hour around at.
func (r *bounceRun) complaintRateAt(t *testing.T, at time.Time) rateCounts {
	t.Helper()
	figure := r.complaintFigureAt(t, at)
	return rateCounts{Complaints: figure.Numerator, Counted: figure.Denominator}
}

func (r *bounceRun) complaintFigureAt(t *testing.T, at time.Time) ratio.Rate {
	t.Helper()
	rates, err := testhelper.Module[*reputation.Module](r.env).Rates(t.Context(), r.scope, reputation.Window{Since: at.Add(-time.Hour), Until: at.Add(time.Hour)})
	require.NoError(t, err)
	for _, d := range rates {
		if d.Domain.Domain == r.domain {
			return d.Complaint
		}
	}
	require.FailNow(t, r.domain+" is not listed")
	return ratio.Rate{}
}

func TestComplaintRateCountsNoticesOfASourceThatReportedBothSidesWhenTheyArrived(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")

	r.reportMail(t, "ses") // the ses adapter reports complaints and deliveries
	got := r.complaintRate(t)
	require.Equal(t, rateCounts{Complaints: 1, Counted: 1}, got)
}

func TestComplaintRateDistinguishesNoReportingFromZeroComplaints(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")
	reported := r.clock.Now()
	r.reportKinds(t, "ses", inboundfacts.Delivery)

	zero := r.complaintFigureAt(t, reported)
	require.Equal(t, 1, zero.Denominator)
	require.NotNil(t, zero.Rate)
	require.Zero(t, *zero.Rate)

	unreported := reported.Add(2 * time.Hour)
	r.clock.Set(unreported)
	r.source = ""
	r.reportMail(t, "none")
	missing := r.complaintFigureAt(t, unreported)
	require.Zero(t, missing.Denominator)
	require.Nil(t, missing.Rate)
}
