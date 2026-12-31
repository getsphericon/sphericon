package doctor_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type checkedSystemMail struct {
	testhelper.SystemMailFixture
}

func (p *checkedSystemMail) Provider() providerexec.Provider {
	provider := p.SystemMailFixture.Provider()
	provider.Connection = p
	return provider
}

func (*checkedSystemMail) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if req.GetAccount().GetCredentials().GetValues()["permit"] != "operator-fixture" {
		return &integrationv1.CheckConnectionResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}, nil
	}
	if req.GetAccount().GetSettingsVersion() != 7 || req.GetUseSettings()["station"] != "north" {
		return &integrationv1.CheckConnectionResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
	}
	return &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
	}, nil
}

func TestDiagnoseChecksSystemMailWithoutDelivery(t *testing.T) {
	t.Run("embedded relay", diagnoseEmbeddedSystemMail)
	t.Run("remote adapter", diagnoseAvailableSystemMail)
	t.Run("unconfigured", diagnoseUnconfiguredSystemMail)
	t.Run("invalid credentials", diagnoseInvalidSystemMailCredentials)
	t.Run("remote outage", diagnoseUnavailableSystemMailExecutor)
	t.Run("unsupported", diagnoseUnsupportedSystemMailProbe)
}

func diagnoseEmbeddedSystemMail(t *testing.T) {
	t.Helper()
	relay := testhelper.NewMailSink(t)
	credentials, err := json.Marshal(map[string]string{"host": relay.Host, "port": strconv.Itoa(relay.Port)})
	require.NoError(t, err)
	t.Setenv("SPHERICON_PROVIDER_OPTIONS", `{"smtp":{"allowPrivateHosts":true}}`)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_PROVIDER", "smtp")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_EXECUTOR", "")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", string(credentials))
	t.Setenv("SPHERICON_SYSTEM_EMAIL_SETTINGS", "")

	check, _ := systemMailCheck(t)
	assert.Equal(t, doctor.Pass, check.Status)
	assert.Empty(t, relay.Messages())
}

func diagnoseAvailableSystemMail(t *testing.T) {
	t.Helper()
	fixture := new(checkedSystemMail)
	client, _ := testhelper.ProviderExecutorServer(t, fixture.Provider())
	configureDoctorSender(t, client)

	check, _ := systemMailCheck(t)
	assert.Equal(t, doctor.Pass, check.Status)
	assert.Empty(t, fixture.Messages())

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	sender, err := app.NewSystemSender(t.Context(), cfg, time.Now)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, sender.Shutdown()) })
	_, err = sender.Send(t.Context(), messaging.EmailMessage{To: "reader@example.test", Text: "System sender test"})
	require.NoError(t, err)
	var recipients []string
	for _, message := range fixture.Messages() {
		recipients = append(recipients, message.GetEnvelopeTo()...)
	}
	assert.Equal(t, []string{"reader@example.test"}, recipients)
}

func diagnoseUnconfiguredSystemMail(t *testing.T) {
	t.Helper()
	t.Setenv("SPHERICON_SYSTEM_EMAIL_PROVIDER", "")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", "")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_SETTINGS", "")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_EXECUTOR", "")
	t.Setenv("SPHERICON_MODE", string(config.ModeSelfHosted))

	check, _ := systemMailCheck(t)
	assert.Equal(t, doctor.Skip, check.Status)
	assert.Contains(t, check.Detail, "no System sender is configured")
}

func diagnoseInvalidSystemMailCredentials(t *testing.T) {
	t.Helper()
	fixture := new(checkedSystemMail)
	client, _ := testhelper.ProviderExecutorServer(t, fixture.Provider())
	configureDoctorSender(t, client)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", `{"permit":"wrong-secret"}`)

	check, out := systemMailCheck(t)
	assert.Equal(t, doctor.Fail, check.Status)
	assert.Contains(t, check.Detail, "rejected the System sender credentials")
	assert.NotContains(t, out, "wrong-secret")
	assert.Empty(t, fixture.Messages())
}

func diagnoseUnavailableSystemMailExecutor(t *testing.T) {
	t.Helper()
	fixture := new(checkedSystemMail)
	client, stop := testhelper.ProviderExecutorServer(t, fixture.Provider())
	stop()
	configureDoctorSender(t, client)

	check, _ := systemMailCheck(t)
	assert.Equal(t, doctor.Fail, check.Status)
	assert.Contains(t, check.Detail, `cannot discover Provider "example-courier" at executor "notices"`)
	assert.Empty(t, fixture.Messages())
}

func diagnoseUnsupportedSystemMailProbe(t *testing.T) {
	t.Helper()
	fixture := new(testhelper.SystemMailFixture)
	client, _ := testhelper.ProviderExecutorServer(t, fixture.Provider())
	configureDoctorSender(t, client)

	check, _ := systemMailCheck(t)
	assert.Equal(t, doctor.Warn, check.Status)
	assert.Contains(t, check.Detail, "does not support a System sender account check")
	assert.Empty(t, fixture.Messages())
}

func configureDoctorSender(t *testing.T, client config.RemoteExecutor) {
	t.Helper()
	execution, err := json.Marshal(map[string]any{"services": map[string]config.RemoteExecutor{"notices": client}})
	require.NoError(t, err)
	t.Setenv("SPHERICON_PROVIDER_EXECUTION", string(execution))
	t.Setenv("SPHERICON_SYSTEM_EMAIL_EXECUTOR", "notices")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_PROVIDER", testhelper.SystemFixtureProvider)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_FROM", testhelper.SystemFixtureFrom)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", `{"permit":"operator-fixture"}`)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_SETTINGS", `{"station":"north"}`)
}

func systemMailCheck(t *testing.T) (check doctor.Check, output string) {
	t.Helper()
	t.Setenv("SPHERICON_DATABASE_URL", testhelper.RealDBURL(t))
	seams := stubbed(nil)
	seams.ProbeSystemMail = doctor.DefaultSeams().ProbeSystemMail
	var out bytes.Buffer
	err := doctor.Diagnose(t.Context(), config.EnvTest, seams, &out, true)
	require.ErrorIs(t, err, doctor.ErrChecksFailed, "the offline DNS seam publishes no DKIM records")
	var report doctor.Report
	require.NoError(t, json.Unmarshal(out.Bytes(), &report))
	return find(t, report, "system mail"), out.String()
}
