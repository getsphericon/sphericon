package integrations_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Secrets are redacted on read, so an edit re-sends a blank secret: blank keeps the stored one,
// but only while the destination it was saved for is unchanged.

// stored opens the config an Integration keeps, as the provider reads it.
func stored[T any](t *testing.T, env *testhelper.TestEnv, id int64) T {
	t.Helper()
	return storedIn[T](t, env, fixtures.AcmeID, id)
}

// storedIn is stored for an Integration of the Workspace ws.
func storedIn[T any](t *testing.T, env *testhelper.TestEnv, ws, id int64) T {
	t.Helper()
	row := env.DB.Scoped(ws).Integration().Query().Where(integration.ID(id)).OnlyX(t.Context())
	plain, err := env.Cipher.Decrypt(row.ConfigEncrypted)
	require.NoError(t, err)
	var c T
	require.NoError(t, json.Unmarshal(plain, &c))
	return c
}

func editSMTP(env *testhelper.TestEnv, id int64, c integrations.SMTPConfig) error {
	// test writes: Update is the operation under test: every caller asserts the merged SMTP config or its refusal
	_, err := testhelper.Module[*integrations.Module](env).Update(context.Background(), env.DB.Scoped(fixtures.AcmeID), id,
		integrations.UpdateInput{Revision: new(env.Unscoped.Integration.GetX(context.Background(), id).Revision), Config: patch.Set(integrations.ConfigInput{SMTP: &c})})
	return err
}

func editSES(env *testhelper.TestEnv, id int64, c integrations.SESConfig) error {
	return editSESIn(env, fixtures.AcmeID, id, c)
}

// editSESIn is editSES on an Integration of the Workspace ws.
func editSESIn(env *testhelper.TestEnv, ws, id int64, c integrations.SESConfig) error {
	// test writes: Update is the operation under test: every caller asserts the merged SES config or its refusal
	_, err := testhelper.Module[*integrations.Module](env).Update(context.Background(), env.DB.Scoped(ws), id,
		integrations.UpdateInput{Revision: new(env.Unscoped.Integration.GetX(context.Background(), id).Revision), Config: patch.Set(integrations.ConfigInput{SES: &c})})
	return err
}

func TestASuppliedSMTPPasswordReplacesTheStoredOne(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "smtp.acme.test", Port: 587, Username: "u", Password: "stored", From: "a@acme.test"}))

	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "smtp2.acme.test", Port: 25, Password: "rotated", From: "a@acme.test"}))

	got := stored[smtp.Config](t, env, id)
	assert.Equal(t, "rotated", got.Password, "a supplied password goes wherever the Integration points")
}

func TestABlankSMTPPasswordKeepsTheStoredOneForTheSameDestination(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "smtp.acme.test", Port: 587, Username: "u", Password: "stored", From: "a@acme.test"}))

	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "smtp.acme.test", Port: 587, Username: "u", From: "new@acme.test"}))

	got := stored[smtp.Config](t, env, id)
	assert.Equal(t, "stored", got.Password)
	assert.Equal(t, "new@acme.test", got.From.String(), "the other fields take the edit")
}

func TestABlankSMTPPasswordIsRefusedForAMovedDestination(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "smtp.acme.test", Port: 587, Username: "u", Password: "stored", From: "a@acme.test"}))

	for name, moved := range map[string]integrations.SMTPConfig{
		"host":     {Host: "attacker.example", Port: 587, Username: "u", From: "a@acme.test"},
		"port":     {Host: "smtp.acme.test", Port: 25, Username: "u", From: "a@acme.test"},
		"username": {Host: "smtp.acme.test", Port: 587, Username: "other", From: "a@acme.test"},
	} {
		var verr *validation.RefusalError
		require.ErrorAs(t, editSMTP(env, id, moved), &verr, name)
	}
	got := stored[smtp.Config](t, env, id)
	assert.Equal(t, "smtp.acme.test", got.Host, "the stored secret never follows a moved destination")
}

// An unauthenticated relay has nothing to leak, so it may move freely.
func TestAnSMTPRelayWithoutAPasswordMovesFreely(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "relay.acme.test", Port: 25, From: "a@acme.test"}))

	require.NoError(t, editSMTP(env, id, integrations.SMTPConfig{Host: "relay2.acme.test", Port: 25, From: "a@acme.test"}))

	got := stored[smtp.Config](t, env, id)
	assert.Equal(t, "relay2.acme.test", got.Host)
}

const compatibleEndpoint = "https://email.example.com"

// compatibleReady is the fixture's SES-compatible service with the Provider limit it requires (the
// Integration of Compat): which kind of SES an Integration is, is fixed when it is created (ADR 0234).
const compatibleReady = int64(fixtures.IntegrationCompatSesID)

func TestABlankSESSecretKeepsTheStoredOneForTheSameDestination(t *testing.T) {
	env := testhelper.Setup(t)
	id := compatibleReady

	require.NoError(t, editSESIn(env, fixtures.DomCompatID, id, integrations.SESConfig{Region: "eu-west-1", AccessKeyID: "AKIA1234", Endpoint: compatibleEndpoint, From: "new@acme.test"}))

	got := storedIn[ses.Config](t, env, fixtures.DomCompatID, id)
	assert.Equal(t, "stored", got.SecretAccessKey)
	assert.Equal(t, "new@acme.test", got.From.String(), "the other fields take the edit")
}

func TestABlankSESSecretIsRefusedForAMovedDestination(t *testing.T) {
	env := testhelper.Setup(t)
	id := compatibleReady

	for name, moved := range map[string]integrations.SESConfig{
		"region":   {Region: "us-east-1", AccessKeyID: "AKIA1234", Endpoint: compatibleEndpoint, From: "a@acme.test"},
		"key id":   {Region: "eu-west-1", AccessKeyID: "AKIA9999", Endpoint: compatibleEndpoint, From: "a@acme.test"},
		"endpoint": {Region: "eu-west-1", AccessKeyID: "AKIA1234", Endpoint: "https://attacker.example", From: "a@acme.test"},
		"cleared":  {Region: "eu-west-1", AccessKeyID: "AKIA1234", From: "a@acme.test"},
	} {
		var verr *validation.RefusalError
		require.ErrorAs(t, editSESIn(env, fixtures.DomCompatID, id, moved), &verr, name)
	}
	got := storedIn[ses.Config](t, env, fixtures.DomCompatID, id)
	assert.Equal(t, compatibleEndpoint, got.Endpoint, "the stored secret never follows a moved destination")
}
