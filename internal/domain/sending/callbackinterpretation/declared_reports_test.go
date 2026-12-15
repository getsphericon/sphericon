package callbackinterpretation_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/testhelper"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// declare sets what the Integration's source says it sends, as a member does on the adapter form,
// and reads the Integration back as the Ingest hook would.
func (r *bounceRun) declare(t *testing.T, kinds ...siteapi.GenericReport) {
	t.Helper()
	// test writes: the declaration the source makes on the adapter form is the state notices are read against, and its change between two notices is what the Complaint rate's kept figure is checked against; as Acme's Owner makes it, since the fixture Workspace Declared has no Owner to
	_, err := r.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: siteapi.NewOptNilSiteInboundInput(siteapi.SiteInboundInput{OneOf: siteapi.NewSiteGenericInboundInputSiteInboundInputSum(siteapi.SiteGenericInboundInput{
			Adapter: siteapi.SiteGenericInboundInputAdapterGeneric, Secret: siteapi.KeptSecret(""), Reports: append([]siteapi.GenericReport{}, kinds...),
		})}),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](r.integration.ID)})
	require.NoError(t, err)
	row, err := r.scope.Integration().Get(t.Context(), r.integration.ID)
	require.NoError(t, err)
	r.integration = row
}

func newGenericRun(t *testing.T, address string) *bounceRun {
	t.Helper()
	r := newRateRun(t, address)
	r.source = inboundadapter.Generic
	row, err := r.scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeGenericAID)
	require.NoError(t, err)
	r.integration = row
	return r
}

func TestGenericCountsInTheComplaintRateOnlyWhatItsIntegrationDeclared(t *testing.T) {
	for name, tc := range map[string]struct {
		integration int64
		want        rateCounts
	}{
		"nothing declared":    {integration: fixtures.IntegrationDeclaredNoneID},
		"complaints only":     {integration: fixtures.IntegrationDeclaredComplaintsID},
		"deliveries only":     {integration: fixtures.IntegrationDeclaredDeliveriesID},
		"both, in any order":  {integration: fixtures.IntegrationDeclaredDeliveryThenComplaintID, want: rateCounts{Complaints: 1, Counted: 1}},
		"both, complaint 1st": {integration: fixtures.IntegrationDeclaredComplaintThenDeliveryID, want: rateCounts{Complaints: 1, Counted: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			r := newDeclaredRun(t, "someone@yahoo-hosted.test", tc.integration)
			r.reportMail(t, "declared")
			got := r.complaintRate(t)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestGenericCountsNothingBeforeItsIntegrationDeclaresAnything(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.reportMail(t, "undeclared")
	got := r.complaintRate(t)
	require.Zero(t, got, "neither is declared by default")
}

func TestGenericDeclaringDeliveriesLetsSoftBouncesFormARun(t *testing.T) {
	for name, tc := range map[string]struct {
		integration int64
		suppressed  bool
	}{
		"no deliveries declared": {fixtures.IntegrationDeclaredComplaintsID, false},
		"deliveries declared":    {fixtures.IntegrationDeclaredDeliveriesID, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := newDeclaredRun(t, "mailbox-run@example.com", tc.integration)
			start := r.clock.Now()
			for i := range 6 {
				r.clock.Set(start.Add(time.Duration(i) * 2 * day))
				bounced := r.report(t, strconv.Itoa(i), inbound.Bounce, "4.2.2", "")
				require.NoError(t, bounced)
			}
			got := r.suppressed(t)
			require.Equal(t, tc.suppressed, got)
		})
	}
}

func TestGenericStoresANoticeItsIntegrationDidNotDeclare(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.reportKinds(t, "stored", inbound.Complaint)
	// The Event is stored under the notice's id and the address it is about.
	stored, err := r.scope.Event().Query().Where(event.SourceIDHasSuffix(":storedcomplaint/" + r.address)).Only(t.Context())
	require.NoError(t, err)
	require.Equal(t, "email.complained", stored.Action)
	require.Equal(t, r.address, stored.Email.String())
	require.False(t, stored.EmailInComplaintRate)
}
