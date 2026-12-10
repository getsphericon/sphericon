package callbackinterpretation_test

import (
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
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(r.integration.ID)})
	require.NoError(t, err)
	row, err := r.scope.Integration().Get(t.Context(), r.integration.ID)
	require.NoError(t, err)
	r.integration = row
}

func newGenericRun(t *testing.T, address string) *bounceRun {
	t.Helper()
	r := newBounceRun(t, address)
	r.preset = "generic"
	row, err := r.scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeGenericAID)
	require.NoError(t, err)
	r.integration = row
	return r
}

func TestGenericCountsInTheComplaintRateOnlyWhatItsIntegrationDeclared(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")

	r.reportMail(t, "undeclared")
	complaints, counted := r.complaintRate(t)
	require.Zero(t, complaints, "neither is declared by default")
	require.Zero(t, counted)

	r.declare(t, `["complaint","delivery"]`)
	r.reportMail(t, "declared")
	complaints, counted = r.complaintRate(t)
	require.Equal(t, 1, complaints, "a notice that arrives after the declaration counts")
	require.Equal(t, 1, counted, "and the ones before it do not")

	r.declare(t, `[]`)
	r.reportMail(t, "withdrawn")
	complaints, counted = r.complaintRate(t)
	require.Equal(t, 1, complaints, "turning it off keeps the figure of what arrived while it was on")
	require.Equal(t, 1, counted)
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
			require.Equal(t, tc.suppressed, entry != nil)
		})
	}
}

func TestGenericStoresANoticeItsIntegrationDidNotDeclare(t *testing.T) {
	r := newGenericRun(t, "someone@yahoo-hosted.test")
	complained := func() int {
		n, err := r.scope.Event().Query().Where(event.Action("email.complained"), event.EmailEQ(r.address)).Count(t.Context())
		require.NoError(t, err)
		return n
	}
	before := complained()
	r.reportMail(t, "stored")
	require.Equal(t, before+1, complained())
}
