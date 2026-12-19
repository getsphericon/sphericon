package workspaceoversight_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// usageRow is what a Usage row holds: its id, Workspace, period, metric and figure.
type usageRow struct {
	id, workspaceID int64
	period          time.Time
	metric          string
	value           int64
	computedAt      time.Time
}

// usageRows reads every Usage row, in id order.
func usageRows(t *testing.T, h *harness) []usageRow {
	t.Helper()
	rows := h.env.Unscoped.Usage.Query().Order(usage.ByID()).AllX(t.Context())
	return lo.Map(rows, func(u *ent.Usage, _ int) usageRow {
		return usageRow{id: u.ID, workspaceID: u.WorkspaceID, period: u.PeriodStart.UTC(), metric: u.Metric, value: u.Value, computedAt: u.ComputedAt.UTC()}
	})
}

func TestWithoutALicenseSendingAndContactChangesWriteNoUsageRows(t *testing.T) {
	h := newHarness(t, testhelper.WithoutLicense())
	fixtureRows := usageRows(t, h)
	// test writes: the contacts-peak hook, unlicensed, writes no usage row on this Contact write
	require.NoError(t, h.env.DB.Scoped(fixtures.AcmeID).Contact().Create().SetSource(contactsource.Manual).SetEmail("new@example.com").Exec(t.Context()))
	h.sendOnAPI(t, "unlicensed@example.com")

	m := usages.New(h.env.DB, nil, time.Now)
	due, err := m.Due(t.Context())
	require.NoError(t, err)
	// test writes: the refresh is the operation under test: without a license it writes no usage row
	require.NoError(t, m.Refresh(t.Context(), fixtures.AcmeID))

	assert.Empty(t, due, "the job queues no refresh")
	rows := usageRows(t, h)
	assert.Equal(t, fixtureRows, rows, "no snapshot, counter or live row is written")
}

func TestWithoutALicenseTheServiceEndpointsAnswer404OnThePublicPort(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	for _, path := range []string{"/service/usage", "/service/workspaces/1/holds"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+primary)
		rec := env.Serve(req)
		assert.Equal(t, http.StatusNotFound, rec.Code, path)
	}
}

func TestSendOutcomesMatchWithAndWithoutALicenseUntilAHoldExists(t *testing.T) {
	// Each send completes setup on the same fixture Workspace. Let the first transaction
	// release its standing row before the second one tries to complete setup.
	for _, tc := range []struct {
		name string
		opts []testhelper.Option
	}{
		{name: "licensed"},
		{name: "unlicensed", opts: []testhelper.Option{testhelper.WithoutLicense()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.opts...)
			h.sendOnAPI(t, "a@example.com")
			mail := h.env.CustomerMail.Messages()
			to := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
			assert.Equal(t, []string{"a@example.com"}, to)
		})
	}
}
