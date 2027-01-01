package integrations_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func reload(t *testing.T, s *scoped.Scoped, id int64) *ent.Integration {
	t.Helper()
	row, err := s.Integration().QueryWithDiscarded().Where(integration.ID(id)).
		WithProviderState().WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() }).Only(t.Context())
	require.NoError(t, err)
	return row
}

// accountOf is the id of the Connection Integration id sends through.
func accountOf(t *testing.T, s *scoped.Scoped, id int64) int64 {
	t.Helper()
	return *reload(t, s, id).ConnectionID
}

// refreshQuota refreshes the provider quota of Integration id, read afresh, through m and fails the
// test on an error.
func refreshQuota(t *testing.T, m *integrations.EmailProvider, s *scoped.Scoped, id int64) {
	t.Helper()
	// test writes: RefreshQuota is the operation under test: every caller asserts the stored quota it wrote
	err := m.RefreshQuota(t.Context(), s, accountOf(t, s, id))
	require.NoError(t, err)
}

func TestRefreshQuotaStoresTheProviderValuesAndFeedsTheCeiling(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	ses.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, new(14), row.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond)
	assert.Equal(t, new(50000), row.Edges.Connection.Edges.ProviderState.ProviderMaxPerDay)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt)
	assert.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt)
	eff := providerlimit.EffectiveOf(row)
	assert.Equal(t, providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}, eff.PerSecond)

	// A manual value below the provider's wins as a value.
	quotas := scoped.New(env.DB, fixtures.DomQuotasID)
	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), quotas, fixtures.IntegrationQuotasPerSecondID)
	eff = providerlimit.EffectiveOf(reload(t, quotas, fixtures.IntegrationQuotasPerSecondID))
	assert.Equal(t, providerlimit.Value{Limit: new(5), Source: providerlimit.SourceManual}, eff.PerSecond)
}

func TestRefreshQuotaFailureKeepsManualOrUnlimitedAndRecordsAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomQuotasID)
	ses := env.SES
	ses.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))

	err := testhelper.Module[*integrations.EmailProvider](env).RefreshQuota(t.Context(), s, accountOf(t, s, fixtures.IntegrationQuotasPerDayID))
	require.NoError(t, err, "a failed lookup is recorded, never returned: it must not fail a save or a job")

	row := reload(t, s, fixtures.IntegrationQuotasPerDayID)
	assert.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt)
	assert.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt, "a failed lookup still counts as a check")
	eff := providerlimit.EffectiveOf(row)
	standing := providerlimit.StandingOfSender(row)
	assert.True(t, standing.QuotaUnavailable)
	assert.False(t, standing.QuotaNotReported, "a failed lookup says nothing of what the provider tells")
	assert.Equal(t, providerlimit.Value{Limit: new(1000), Source: providerlimit.SourceManual}, eff.PerDay)
	assert.Equal(t, providerlimit.Value{}, eff.PerSecond, "no manual value and no provider value is unlimited")
}

// An account the provider refuses is its owners' to repair, so the log of the application says nothing.
func TestOnlyAQuotaTheApplicationFailedToReadIsLogged(t *testing.T) {
	for name, tc := range map[string]struct {
		err    error
		logged bool
	}{
		"the provider refuses the account": {fmt.Errorf("provider check: %w", messaging.ErrAccountUnavailable), false},
		"the provider was not reached":     {errors.New("timeout"), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, fixtures.AcmeID)
			env.SES.SetQuotaErr(tc.err)
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			t.Cleanup(func() { slog.SetDefault(previous) })

			refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesID)

			assert.Equal(t, tc.logged, bytes.Contains(logs.Bytes(), []byte("quota")), logs.String())
			row := reload(t, s, fixtures.IntegrationAcmeSesID)
			assert.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt, "the UI warns either way")
		})
	}
}

func TestRefreshQuotaKeepsTheMomentOfTheFirstFailure(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	ses.SetQuotaErr(errors.New("AccessDenied"))
	module := testhelper.Module[*integrations.EmailProvider](env)
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)
	first := reload(t, s, fixtures.IntegrationAcmeSesID)

	account := accountOf(t, s, fixtures.IntegrationAcmeSesID)
	require.NoError(t, module.RefreshQuota(t.Context(), s, account))

	second := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, first.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt, second.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt, "a further failure keeps the first moment")
	assert.True(t, second.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt.After(*first.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt), "the last check still moves")
}

func TestRefreshQuotaSuccessAfterFailureClearsTheWarning(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	ses.SetQuotaErr(errors.New("AccessDenied"))
	module := testhelper.Module[*integrations.EmailProvider](env)

	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)
	failed := reload(t, s, fixtures.IntegrationAcmeSesID)
	require.NotNil(t, failed.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt)

	ses.SetQuota(messaging.Quota{PerSecond: new(1)})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt)
	assert.Equal(t, new(1), row.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderMaxPerDay)
}

func TestRefreshQuotaFailureKeepsTheLastKnownProviderValues(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	ses.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	module := testhelper.Module[*integrations.EmailProvider](env)
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	ses.SetQuotaErr(errors.New("timeout"))
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt)
	assert.Equal(t, new(14), row.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond, "a transient blip must not lift a ceiling that was known")
}

// A check that succeeds with no quota is the Provider not telling it, not a failed read: nothing
// read before it limits the account any more, and the limit set by hand is what is left.
func TestRefreshQuotaOfAProviderThatTellsNoneEndsTheFailureAndTheKnownQuota(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomQuotasID)
	module := testhelper.Module[*integrations.EmailProvider](env)
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(500), Enforcement: providers.EnforcementProbation, Sandbox: true})
	refreshQuota(t, module, s, fixtures.IntegrationQuotasPerDayID)
	env.SES.SetQuotaErr(errors.New("timeout"))
	refreshQuota(t, module, s, fixtures.IntegrationQuotasPerDayID)

	env.SES.SetQuotaUntold()
	refreshQuota(t, module, s, fixtures.IntegrationQuotasPerDayID)

	row := reload(t, s, fixtures.IntegrationQuotasPerDayID)
	state := row.Edges.Connection.Edges.ProviderState
	assert.Nil(t, state.ProviderQuotaFailedAt)
	assert.NotNil(t, state.ProviderQuotaCheckedAt)
	standing := providerlimit.StandingOfSender(row)
	warnings := standing.Warnings()
	assert.Empty(t, warnings)
	assert.True(t, standing.QuotaNotReported)
	eff := providerlimit.EffectiveOf(row)
	assert.Equal(t, providerlimit.Value{Limit: new(1000), Source: providerlimit.SourceManual}, eff.PerDay, "the limit set by hand")
	assert.Equal(t, providerlimit.Value{}, eff.PerSecond, "no limit set by hand is none")
}

func TestRefreshQuotaIgnoresProvidersThatCannotReportOne(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeDefaultID)

	row := reload(t, s, fixtures.IntegrationAcmeDefaultID)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaFailedAt, "SMTP has no quota to fail")
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt)
}

func TestRefreshQuotaClearsAProviderValueTheProviderStoppedReporting(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	module := testhelper.Module[*integrations.EmailProvider](env)
	ses.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	ses.SetQuota(messaging.Quota{PerSecond: new(14)})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)
	withoutDay := reload(t, s, fixtures.IntegrationAcmeSesID)

	ses.SetQuota(messaging.Quota{PerDay: new(50000)})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)
	withoutSecond := reload(t, s, fixtures.IntegrationAcmeSesID)

	assert.Nil(t, withoutDay.Edges.Connection.Edges.ProviderState.ProviderMaxPerDay, "a daily ceiling the provider no longer reports is lifted, not kept")
	assert.Equal(t, new(14), withoutDay.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond)
	assert.Nil(t, withoutSecond.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond, "so is a per-second one")
	assert.Equal(t, new(50000), withoutSecond.Edges.Connection.Edges.ProviderState.ProviderMaxPerDay)
}

func TestRefreshQuotaReturnsAnErrorWhenTheStoredConfigCannotBeRead(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	ses.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	// test writes: a stored config that is no ciphertext is the case under test; as a fixture row it would break every test that reads all stored secrets (re-encryption)
	require.NoError(t, env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeSesID).SetConfigEncrypted("not a ciphertext").Exec(t.Context()))

	err := testhelper.Module[*integrations.EmailProvider](env).RefreshQuota(t.Context(), s, accountOf(t, s, fixtures.IntegrationAcmeSesID))

	require.ErrorContains(t, err, "decrypt integration")
	require.ErrorIs(t, err, secrets.ErrCiphertext)
	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderMaxPerSecond, "no provider value is stored from a config that could not be read")
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt)
}

func TestRefreshQuotaStoresTheAccountStanding(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	module := testhelper.Module[*integrations.EmailProvider](env)
	ses.SetQuota(messaging.Quota{Enforcement: providers.EnforcementProbation, Sandbox: true})

	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	require.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderEnforcement)
	assert.Equal(t, providers.EnforcementProbation, *row.Edges.Connection.Edges.ProviderState.ProviderEnforcement)
	assert.True(t, row.Edges.Connection.Edges.ProviderState.ProviderSandbox)
	assert.Equal(t, []providerlimit.StandingWarning{
		providerlimit.WarningProviderProbation, providerlimit.WarningProviderSandbox,
	}, providerlimit.StandingOfSender(row).Warnings(), "what the provider says of the account is the Connection's")
	assert.Equal(t, []providerlimit.Warning{providerlimit.WarningUnlimited}, providerlimit.EffectiveOf(row).Warnings())
}

func TestRefreshQuotaClearsTheStandingWhenTheAccountRecovers(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	module := testhelper.Module[*integrations.EmailProvider](env)
	ses.SetQuota(messaging.Quota{Enforcement: providers.EnforcementShutdown, Sandbox: true})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	ses.SetQuota(messaging.Quota{})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderEnforcement)
	assert.False(t, row.Edges.Connection.Edges.ProviderState.ProviderSandbox)
}

func TestRefreshQuotaFailureKeepsTheLastKnownStanding(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ses := env.SES
	module := testhelper.Module[*integrations.EmailProvider](env)
	ses.SetQuota(messaging.Quota{Enforcement: providers.EnforcementShutdown, Sandbox: true})
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	ses.SetQuotaErr(errors.New("timeout"))
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesID)

	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	require.NotNil(t, row.Edges.Connection.Edges.ProviderState.ProviderEnforcement, "a failed read says nothing about the account, so the last answer stands")
	assert.Equal(t, providers.EnforcementShutdown, *row.Edges.Connection.Edges.ProviderState.ProviderEnforcement)
	assert.True(t, row.Edges.Connection.Edges.ProviderState.ProviderSandbox)
	assert.Equal(t, holdreason.ProviderStopped, providerlimit.StandingOfSender(row).Hold(), "a failed read warns and does not lift an earlier stop")
	assert.Contains(t, providerlimit.StandingOfSender(row).Warnings(), providerlimit.WarningProviderQuotaUnavailable)
}

// failStateWrites makes every write to a Connection's provider state that which picks fail with
// err.
func failStateWrites(env *testhelper.TestEnv, which func(*ent.ConnectionProviderStateMutation) bool, err error) {
	env.Unscoped.ConnectionProviderState.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if state, ok := m.(*ent.ConnectionProviderStateMutation); ok && which(state) {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	})
}

// A write RefreshQuota cannot make is returned, whichever it is: the stored answer of a lookup or
// of its failure, or the mark or the clearing of a failure (each guarded by its state).
func TestRefreshQuotaReturnsAWriteItCannotMake(t *testing.T) {
	injected := errors.New("injected failure")
	checked := func(m *ent.ConnectionProviderStateMutation) bool { _, ok := m.ProviderQuotaCheckedAt(); return ok }
	for name, tc := range map[string]struct {
		which     func(*ent.ConnectionProviderStateMutation) bool
		lookupErr error
	}{
		"the provider values":          {checked, nil},
		"the check of a failed lookup": {checked, errors.New("timeout")},
		"the clearing of a failure": {
			func(m *ent.ConnectionProviderStateMutation) bool { return m.ProviderQuotaFailedAtCleared() }, nil,
		},
		"the mark of a failure": {
			func(m *ent.ConnectionProviderStateMutation) bool { _, ok := m.ProviderQuotaFailedAt(); return ok }, errors.New("timeout"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, fixtures.AcmeID)
			ses := env.SES
			ses.SetQuota(messaging.Quota{PerSecond: new(14)})
			ses.SetQuotaErr(tc.lookupErr)
			failStateWrites(env, tc.which, injected)

			err := testhelper.Module[*integrations.EmailProvider](env).RefreshQuota(t.Context(), s, accountOf(t, s, fixtures.IntegrationAcmeSesID))

			require.ErrorIs(t, err, injected)
		})
	}
}

// A stored config the provider cannot build a sender from is an error, not a provider without a
// quota: nothing is written.
func TestRefreshQuotaReturnsAConfigTheProviderCannotBuildFrom(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	sealed, err := env.Cipher.Encrypt([]byte(`{"providerId":"ses","address":"not an address"}`))
	require.NoError(t, err)
	// test writes: a config no save leaves, which the read under test meets
	env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeSesID).SetConfigEncrypted(sealed).ExecX(t.Context())

	err = testhelper.Module[*integrations.EmailProvider](env).RefreshQuota(t.Context(), s, accountOf(t, s, fixtures.IntegrationAcmeSesID))

	require.ErrorIs(t, err, messaging.ErrUnusableConfig)
	row := reload(t, s, fixtures.IntegrationAcmeSesID)
	assert.Nil(t, row.Edges.Connection.Edges.ProviderState.ProviderQuotaCheckedAt)
}
