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
	// test writes: declaring the report kinds is what each case varies: the complaint rate and the soft-bounce run count only the notices of the kinds the Integration declared, and one caller changes the declaration between two notices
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
		declared string
		want     rateCounts
	}{
		"nothing declared":    {declared: `[]`},
		"complaints only":     {declared: `["complaint"]`},
		"deliveries only":     {declared: `["delivery"]`},
		"both, in any order":  {declared: `["delivery","complaint"]`, want: rateCounts{Complaints: 1, Counted: 1}},
		"both, complaint 1st": {declared: `["complaint","delivery"]`, want: rateCounts{Complaints: 1, Counted: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			r := newGenericRun(t, "someone@yahoo-hosted.test")
			r.declare(t, tc.declared)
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
	require.Equal(t, r.address, stored.Email.String())
	require.False(t, stored.EmailInComplaintRate)
}
