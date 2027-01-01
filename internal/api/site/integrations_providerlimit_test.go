package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A manual limit is the effective one, sourced "manual". Leaving a limit out keeps it; null clears it.
func TestSiteConnectionsUpdateSetsKeepsAndClearsTheProviderLimit(t *testing.T) {
	manual := func(limit int32) siteapi.ProviderLimitValue {
		return siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(limit), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceManual)}
	}
	unlimited := siteapi.ProviderLimitValue{Limit: siteapi.NilInt32{Null: true}, Source: siteapi.NilProviderLimitSource{Null: true}}
	for name, tc := range map[string]struct {
		connectionID int64
		form         *siteapi.SiteUpdateConnectionInput
		limit        siteapi.ProviderLimitStatus
		perSecond    *int
		perDay       *int
	}{
		"both set": {
			fixtures.ConnectionCourierSmtpID,
			&siteapi.SiteUpdateConnectionInput{Name: "Limited", MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14), MaxPerDay: siteapi.NewOptNilMaxPerDay(50000)},
			siteapi.ProviderLimitStatus{PerSecond: manual(14), PerDay: manual(50000), Warnings: []siteapi.ProviderLimitWarning{}},
			new(14), new(50000),
		},
		// One ceiling is enough: nothing to warn about.
		"one set": {
			fixtures.ConnectionCourierSmtpID,
			&siteapi.SiteUpdateConnectionInput{Name: "Limited", MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14)},
			siteapi.ProviderLimitStatus{PerSecond: manual(14), PerDay: unlimited, Warnings: []siteapi.ProviderLimitWarning{}},
			new(14), nil,
		},
		"one left out and one cleared": {
			fixtures.ConnectionCourierPostmarkID,
			&siteapi.SiteUpdateConnectionInput{Name: "Limited", MaxPerDay: siteapi.OptNilMaxPerDay{Set: true, Null: true}},
			siteapi.ProviderLimitStatus{PerSecond: manual(14), PerDay: unlimited, Warnings: []siteapi.ProviderLimitWarning{}},
			new(14), nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(tc.connectionID)}

			updated, err := cora.SiteConnectionsUpdate(t.Context(), tc.form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.limit, updated.ProviderLimit)
			assert.Equal(t, tc.limit.PerSecond.Limit, updated.MaxPerSecond)
			assert.Equal(t, tc.limit.PerDay.Limit, updated.MaxPerDay)
			stored, err := env.Unscoped.Connection.Get(t.Context(), tc.connectionID)
			require.NoError(t, err)
			assert.Equal(t, "Limited", stored.Name)
			assert.Equal(t, tc.perSecond, stored.MaxPerSecond)
			assert.Equal(t, tc.perDay, stored.MaxPerDay)
		})
	}
}

// What the Provider reported of an account and what a member set give the effective limit: the lowest
// of the two, manual on a tie. An account with neither is unlimited, with a warning.
func TestSiteConnectionsGetReportsTheEffectiveLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		connectionID int64
		limit        siteapi.ProviderLimitStatus
	}{
		"no limit": {fixtures.ConnectionCourierSmtpID, siteapi.ProviderLimitStatus{
			PerSecond: siteapi.ProviderLimitValue{Limit: siteapi.NilInt32{Null: true}, Source: siteapi.NilProviderLimitSource{Null: true}},
			PerDay:    siteapi.ProviderLimitValue{Limit: siteapi.NilInt32{Null: true}, Source: siteapi.NilProviderLimitSource{Null: true}},
			Warnings:  []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited},
		}},
		"a manual value below the Provider's": {fixtures.ConnectionCourierSesLimitedID, siteapi.ProviderLimitStatus{
			PerSecond: siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(14), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider)},
			PerDay:    siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(1000), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceManual)},
			Warnings:  []siteapi.ProviderLimitWarning{},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(tc.connectionID)}

			account, err := cora.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.limit, account.ProviderLimit)
		})
	}
}

// The list carries the same limit.
func TestSiteConnectionsListReportsTheEffectiveLimit(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.CourierID)}

	accounts, err := cora.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	byID := lo.KeyBy(accounts, func(row siteapi.ConnectionResource) siteapi.EntityID { return row.ID })
	assert.Equal(t, siteapi.ProviderLimitStatus{
		PerSecond: siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(14), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider)},
		PerDay:    siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(1000), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceManual)},
		Warnings:  []siteapi.ProviderLimitWarning{},
	}, byID[eid(fixtures.ConnectionCourierSesLimitedID)].ProviderLimit)
}
