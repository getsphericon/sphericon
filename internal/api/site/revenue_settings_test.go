package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func revenueSettings(t *testing.T, c *siteapi.Client) *siteapi.SiteRevenueSettingsResource {
	t.Helper()
	got, err := c.SiteWorkspacesGetRevenueSettings(t.Context(),
		siteapi.SiteWorkspacesGetRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	return got
}

func updateRevenueSettings(t *testing.T, c *siteapi.Client, in siteapi.SiteUpdateRevenueSettingsInput) (*siteapi.SiteRevenueSettingsResource, error) {
	t.Helper()
	// test writes: the revenue settings update is the operation under test: every caller asserts what it sets, keeps, refuses or audits
	return c.SiteWorkspacesUpdateRevenueSettings(t.Context(), &in,
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

func TestTheReportingCurrencyIsUnsetAndTheWindowIsFiveDaysUntilChosen(t *testing.T) {
	env := testhelper.Setup(t)

	got := revenueSettings(t, env.SiteActor(t, fixtures.MemberMaryEmail))

	assert.True(t, got.ReportingCurrency.Null)
	assert.Equal(t, siteapi.AttributionWindowDays(5), got.AttributionWindowDays)
}

func TestAnAdminChoosesTheCurrencyAndTheWindowAndEveryMemberReadsThem(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	updated, err := updateRevenueSettings(t, admin, siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency:     siteapi.NewOptNilCurrencyCode("EUR"),
		AttributionWindowDays: siteapi.NewOptAttributionWindowDays(14),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.CurrencyCode("EUR"), updated.ReportingCurrency.Value)
	assert.Equal(t, siteapi.AttributionWindowDays(14), updated.AttributionWindowDays)

	got := revenueSettings(t, env.SiteActor(t, fixtures.MemberMaryEmail))
	assert.Equal(t, siteapi.CurrencyCode("EUR"), got.ReportingCurrency.Value)
	assert.Equal(t, siteapi.AttributionWindowDays(14), got.AttributionWindowDays)
}

func TestAFieldLeftOutOfTheUpdateStaysAsItWas(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := updateRevenueSettings(t, owner, siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("JPY")})
	require.NoError(t, err)

	_, err = updateRevenueSettings(t, owner, siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(7)})
	require.NoError(t, err)

	got := revenueSettings(t, owner)
	assert.Equal(t, siteapi.CurrencyCode("JPY"), got.ReportingCurrency.Value)
	assert.Equal(t, siteapi.AttributionWindowDays(7), got.AttributionWindowDays)
}

func TestAMemberCannotChangeTheRevenueSettings(t *testing.T) {
	env := testhelper.Setup(t)

	_, member := updateRevenueSettings(t, env.SiteActor(t, fixtures.MemberMaryEmail),
		siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("USD")})
	_, outsider := updateRevenueSettings(t, env.SiteActor(t, fixtures.OutsiderOscarEmail),
		siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("USD")})

	testhelper.SiteRefusal(t, member, http.StatusForbidden)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	settings := revenueSettings(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.True(t, settings.ReportingCurrency.Null)
	audits := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audits)
}

func TestAnUnknownCurrencyCodeIsRefusedWithAReasonAndNothingChanges(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := updateRevenueSettings(t, owner, siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("QQQ")})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields)["reportingCurrency"], "unknown currency")
	settings := revenueSettings(t, owner)
	assert.True(t, settings.ReportingCurrency.Null)
	audits := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audits)
}

func TestAWindowOutsideItsBoundsIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, days := range []siteapi.AttributionWindowDays{0, 91} {
		t.Run(fmt.Sprintf("days=%d", days), func(t *testing.T) {
			_, err := owner.SiteWorkspacesUpdateRevenueSettings(t.Context(),
				&siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(days)},
				siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}

	settings := revenueSettings(t, owner)
	assert.Equal(t, siteapi.AttributionWindowDays(5), settings.AttributionWindowDays)
	audits := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audits)
}

func TestEveryChangeOfTheRevenueSettingsIsAuditedAndARepeatIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	_, err := updateRevenueSettings(t, admin, siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency:     siteapi.NewOptNilCurrencyCode("EUR"),
		AttributionWindowDays: siteapi.NewOptAttributionWindowDays(10),
	})
	require.NoError(t, err)
	_, err = updateRevenueSettings(t, admin, siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency:     siteapi.NewOptNilCurrencyCode("EUR"),
		AttributionWindowDays: siteapi.NewOptAttributionWindowDays(10),
	})
	require.NoError(t, err)

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	entry := published[0]
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"reporting_currency":{"from":null,"to":"EUR"},"attribution_window_days":{"from":5,"to":10}}`, string(diff))

	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	actors := lo.Map(recorded, func(e *events.AuditEntry, _ int) string { return e.Actor.Name })
	assert.Equal(t, []string{fixtures.AdminAliceName}, actors)
}

func TestTheFirstOrderCompletedChoosesTheReportingCurrencyAsTheSystemOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := newShop(t, env)

	s.completed("A-1", "10.00", "EUR")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	s.completed("A-2", "10.00", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{}) // river retries a job: every orders job again
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	settings := revenueSettings(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Equal(t, siteapi.CurrencyCode("EUR"), settings.ReportingCurrency.Value)
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	entry := published[0]
	assert.Equal(t, events.ActorSystem, entry.Actor.Kind)
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"reporting_currency":{"from":null,"to":"EUR"}}`, string(diff))
}
