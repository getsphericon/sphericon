package callbackinterpretation_test

import (
	"github.com/getsphericon/sphericon/internal/testhelper"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// declare sets what the Integration's source says it sends, as a member does on the Preset form,
// and reads the Integration back as the Ingest hook would.
func (r *bounceRun) declare(t *testing.T, kinds string) {
	t.Helper()
	_, err := r.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Params: siteapi.NewOptJsonObject(siteapi.JsonObject{"reports": jx.Raw(kinds)}),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](r.integration.ID)})
	require.NoError(t, err)
	row, err := r.scope.Integration().Get(t.Context(), r.integration.ID)
	require.NoError(t, err)
	r.integration = row
}

func newGenericRun(t *testing.T, address string) *bounceRun {
	t.Helper()
	r := newRateRun(t, address)
	r.preset = "generic"
	row, err := r.scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeGenericAID)
	require.NoError(t, err)
	r.integration = row
	return r
}

func TestGenericCountsInTheComplaintRateOnlyWhatItsIntegrationDeclared(t *testing.T) {
	for name, tc := range map[string]struct {
		declared   string
		complaints int
		counted    int
	}{
		"nothing declared":    {declared: `[]`},
		"complaints only":     {declared: `["complaint"]`},
		"deliveries only":     {declared: `["delivery"]`},
		"both, in any order":  {declared: `["delivery","complaint"]`, complaints: 1, counted: 1},
		"both, complaint 1st": {declared: `["complaint","delivery"]`, complaints: 1, counted: 1},
	} {
		t.Run(name, func(t *testing.T) {
			r := newGenericRun(t, "someone@yahoo-hosted.test")
			r.declare(t, tc.declared)
			r.reportMail(t, "declared")
			complaints, counted := r.complaintRate(t)
			require.Equal(t, tc.complaints, complaints)
			require.Equal(t, tc.counted, counted)
		})
	}
}

func TestGenericCountsNothingBeforeItsIntegrationDeclaresAnything(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.reportMail(t, "undeclared")
	complaints, counted := r.complaintRate(t)
	require.Zero(t, complaints, "neither is declared by default")
	require.Zero(t, counted)
}

func TestGenericDeclaringDeliveriesLetsSoftBouncesFormARun(t *testing.T) {
	for name, tc := range map[string]struct {
		declared   string
		suppressed bool
	}{
		"no deliveries declared": {`["complaint"]`, false},
		"deliveries declared":    {`["delivery"]`, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := newGenericRun(t, "mailbox-run@example.com")
			r.declare(t, tc.declared)
			start := r.clock.Now()
			for i := range 6 {
				r.clock.Set(start.Add(time.Duration(i) * 2 * day))
				bounced := r.report(t, strconv.Itoa(i), preset.Bounce, "4.2.2", "")
				require.NoError(t, bounced)
			}
			entry := r.entry(t)
			got := entry != nil
			require.Equal(t, tc.suppressed, got)
		})
	}
}

func TestGenericStoresANoticeItsIntegrationDidNotDeclare(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	r.reportKinds(t, "stored", preset.Complaint)
	// The Event is stored under the notice's id and the address it is about.
	stored, err := r.scope.Event().Query().Where(event.SourceIDHasSuffix(":storedcomplaint/" + r.address)).Only(t.Context())
	require.NoError(t, err)
	require.Equal(t, "email.complained", stored.Action)
	require.Equal(t, &r.address, stored.Email)
	require.False(t, stored.EmailInComplaintRate)
}
