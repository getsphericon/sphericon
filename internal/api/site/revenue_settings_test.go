package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// Every Member reads the revenue settings: Acme has chosen none, and SqShopfrontYen reports in yen.
func TestAMemberReadsTheReportingCurrencyAndTheWindow(t *testing.T) {
	for name, tc := range map[string]struct {
		member    string
		workspace int64
		currency  siteapi.NilCurrencyCode
	}{
		"unset until chosen": {fixtures.MemberMaryEmail, fixtures.AcmeID, siteapi.NilCurrencyCode{Null: true}},
		"as chosen":          {fixtures.ShopfrontMemberSamEmail, fixtures.SqShopfrontYenID, siteapi.NewNilCurrencyCode("JPY")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			member := env.SiteActor(t, tc.member)
			params := siteapi.SiteWorkspacesGetRevenueSettingsParams{WorkspaceID: eid(tc.workspace)}

			settings, err := member.SiteWorkspacesGetRevenueSettings(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.currency, settings.ReportingCurrency)
			assert.Equal(t, siteapi.AttributionWindowDays(5), settings.AttributionWindowDays)
		})
	}
}

func TestAnAdminChoosesTheCurrencyAndTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.ReportingCurrency = siteapi.NewOptNilCurrencyCode("EUR")
	form.AttributionWindowDays = siteapi.NewOptAttributionWindowDays(14)

	settings, err := alice.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("EUR"), settings.ReportingCurrency)
	assert.Equal(t, siteapi.AttributionWindowDays(14), settings.AttributionWindowDays)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	assert.Equal(t, new("EUR"), stored.ReportingCurrency)
	assert.Equal(t, 14, stored.AttributionWindowDays)
}

// SqShopfrontYen reports in yen, and its window is 5 days.
func TestAFieldLeftOutOfTheUpdateStaysAsItWas(t *testing.T) {
	for name, tc := range map[string]struct {
		form     siteapi.SiteUpdateRevenueSettingsInput
		currency siteapi.CurrencyCode
		window   siteapi.AttributionWindowDays
	}{
		"the window alone": {
			siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(7)}, "JPY", 7,
		},
		"the currency alone": {
			siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("EUR")}, "EUR", 5,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			sheila := env.SiteActor(t, fixtures.ShopfrontOwnerSheilaEmail)
			params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.SqShopfrontYenID)}

			settings, err := sheila.SiteWorkspacesUpdateRevenueSettings(t.Context(), &tc.form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewNilCurrencyCode(tc.currency), settings.ReportingCurrency)
			assert.Equal(t, tc.window, settings.AttributionWindowDays)
			stored, err := env.DB.Workspace.Get(t.Context(), fixtures.SqShopfrontYenID)
			require.NoError(t, err)
			assert.Equal(t, new(string(tc.currency)), stored.ReportingCurrency)
			assert.Equal(t, int(tc.window), stored.AttributionWindowDays)
		})
	}
}

// assertAcmesRevenueSettingsAreUntouched checks what a refused update of Acme's settings left: nothing chosen, the window of
// 5 days, and no audit entry.
func assertAcmesRevenueSettingsAreUntouched(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	acme := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Nil(t, acme.ReportingCurrency)
	assert.Equal(t, 5, acme.AttributionWindowDays)
	assert.Nil(t, acme.AdWindowDays)
	audits := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audits)
}

func TestOnlyAnOwnerOrAnAdminChangesTheRevenueSettings(t *testing.T) {
	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"a Member is refused":            {fixtures.MemberMaryEmail, http.StatusForbidden},
		"an outsider finds no Workspace": {fixtures.OutsiderOscarEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeRevenueSettingsForm(gofakeit.New(1))

			_, err := reader.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			assertAcmesRevenueSettingsAreUntouched(t, env)
		})
	}
}

func TestAnUnknownCurrencyCodeIsRefusedWithAReasonAndNothingChanges(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.ReportingCurrency = siteapi.NewOptNilCurrencyCode("QQQ")

	_, err := john.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields["reportingCurrency"], "unknown currency")
	assertAcmesRevenueSettingsAreUntouched(t, env)
}

func TestAChangeOfTheRevenueSettingsIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.ReportingCurrency = siteapi.NewOptNilCurrencyCode("EUR")
	form.AttributionWindowDays = siteapi.NewOptAttributionWindowDays(10)
	form.AdWindowDays = siteapi.OptAdWindowDays{}

	_, err := alice.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	require.NoError(t, err)
	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	actors := lo.Map(recorded, func(e *events.AuditEntry, _ int) string { return e.Actor.Name })
	require.Equal(t, []string{fixtures.AdminAliceName}, actors)
	diff, err := json.Marshal(recorded[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"reporting_currency":{"from":null,"to":"EUR"},"attribution_window_days":{"from":5,"to":10}}`, string(diff))
}

// SqShopfrontYen has these settings already.
func TestRevenueSettingsSentAsTheyAreAreNoChangeToAudit(t *testing.T) {
	env := testhelper.Setup(t)
	sheila := env.SiteActor(t, fixtures.ShopfrontOwnerSheilaEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.SqShopfrontYenID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.ReportingCurrency = siteapi.NewOptNilCurrencyCode("JPY")
	form.AttributionWindowDays = siteapi.NewOptAttributionWindowDays(5)
	form.AdWindowDays = siteapi.OptAdWindowDays{}

	_, err := sheila.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	require.NoError(t, err)
	audits := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audits)
}

// The Instance makes the choice, not a person, and the second Order, in another currency, changes nothing.
func TestTheFirstOrderCompletedChoosesTheReportingCurrencyAsTheSystemOnce(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.SqShopfrontNewID)
	buyers.record(orderFact("first", noonDaysAgo(2), "Order Completed", orderIn("A-1", "10.00", "EUR")))
	buyers.record(orderFact("second", noonDaysAgo(1), "Order Completed", orderIn("A-2", "10.00", "USD")))
	sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	params := siteapi.SiteWorkspacesGetRevenueSettingsParams{WorkspaceID: eid(fixtures.SqShopfrontNewID)}

	settings, err := sam.SiteWorkspacesGetRevenueSettings(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("EUR"), settings.ReportingCurrency)
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	assert.Equal(t, events.ActorSystem, published[0].Actor.Kind)
	diff, err := json.Marshal(published[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"reporting_currency":{"from":null,"to":"EUR"}}`, string(diff))
}

// Of a system's two stores, one is counted by its own reports and one by the forwarded copy.
func TestTheOwnerChoosesTheOrderFeedOfEachStore(t *testing.T) {
	env := testhelper.Setup(t)
	sheila := env.SiteActor(t, fixtures.ShopfrontOwnerSheilaEmail)
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(fixtures.ShopfrontID)}
	form := fakeRevenueSettingsForm(gofakeit.New(1))
	form.AuthoritativeOrderFeeds = []siteapi.SiteOrderFeedRuleInput{
		{System: "storefront", Store: "alpine", Feed: siteapi.OrderFeedDirect},
		{System: "storefront", Store: "coast", Feed: siteapi.OrderFeedForwarded},
	}

	settings, err := sheila.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteOrderFeedRule{
		{System: "storefront", Store: "alpine", Feed: siteapi.OrderFeedDirect},
		{System: "storefront", Store: "coast", Feed: siteapi.OrderFeedForwarded},
	}, settings.AuthoritativeOrderFeeds)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.ShopfrontID)
	require.NoError(t, err)
	assert.Equal(t, []orderorigin.Rule{
		{System: "storefront", Store: "alpine", Feed: orderorigin.Direct},
		{System: "storefront", Store: "coast", Feed: orderorigin.Forwarded},
	}, stored.AuthoritativeOrderFeeds)
}
