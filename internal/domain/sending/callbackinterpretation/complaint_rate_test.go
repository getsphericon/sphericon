package callbackinterpretation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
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
	r.reportKinds(t, id, inbound.Delivery, inbound.Complaint)
}

// reportKinds reports one notice of each kind, from news.acme.com.
func (r *bounceRun) reportKinds(t *testing.T, id string, kinds ...inbound.Kind) {
	t.Helper()
	for _, kind := range kinds {
		notice := inbound.DeliveryNotice{ID: id + string(kind), Channel: "email", Destination: r.address, Kind: kind, SendingDomain: r.domain}
		// test writes: the test checks which accepted notices count toward the complaint rate.
		err := r.module.Interpret(t.Context(), r.scope, callbackinterpretation.InterpretInput{Integration: r.integration, Adapter: r.source, Result: inbound.Result{Notices: []inbound.DeliveryNotice{notice}}})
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
	rates, err := testhelper.Module[*reputation.Module](r.env).Rates(t.Context(), r.scope, reputation.Window{Since: at.Add(-time.Hour), Until: at.Add(time.Hour)})
	require.NoError(t, err)
	for _, d := range rates {
		if d.Domain.Domain == r.domain {
			return rateCounts{Complaints: d.Complaint.Numerator, Counted: d.Complaint.Denominator}
		}
	}
	require.FailNow(t, r.domain+" is not listed")
	return rateCounts{}
}

func TestComplaintRateCountsNoticesOfASourceThatReportedBothSidesWhenTheyArrived(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")

	r.reportMail(t, "ses") // the ses adapter reports complaints and deliveries
	got := r.complaintRate(t)
	require.Equal(t, rateCounts{Complaints: 1, Counted: 1}, got)
}

func TestComplaintRateKeepsTheFigureOfANoticeWhenItsSourceStopsReporting(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.declare(t, siteapi.GenericReportComplaint, siteapi.GenericReportDelivery)
	arrived := r.clock.Now()
	r.reportMail(t, "before")

	// The same Integration's source now declares nothing: notices arriving afterwards are left
	// out, and the window of the notice that arrived before keeps its figure.
	r.declare(t)
	later := arrived.Add(3 * day)
	r.clock.Set(later)
	r.reportMail(t, "after")

	atArrival := r.complaintRateAt(t, arrived)
	afterwards := r.complaintRateAt(t, later)
	require.Equal(t, rateCounts{Complaints: 1, Counted: 1}, atArrival)
	require.Zero(t, afterwards)
}

func TestComplaintRateLeavesOutMailOfAnIntegrationWithNoInboundAdapter(t *testing.T) {
	r := newRateRun(t, "someone@yahoo-hosted.test")
	r.source = ""
	r.reportMail(t, "none")
	got := r.complaintRate(t)
	require.Zero(t, got)
}
