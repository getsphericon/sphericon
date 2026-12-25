package commandline_test

import (
	"bytes"
	"context"
	"net/url"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/ruleversion"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// ruleDraftSecret is the signing secret of the http Action of a Rule draft.
var ruleDraftSecret = testhelper.SigningSecret("rule-draft")

// reencrypt runs `sphericon encryption-key reencrypt` the way the command does: cipher sweeps the
// core owners' columns of stored secrets the wiring lists (app.SecretSweeps) over the test's raw
// client, and the report of the run is written to out. It returns what the run counted and what
// the report returned. The Enterprise Edition's columns are swept in its own tests.
func reencrypt(ctx context.Context, env *testhelper.TestEnv, cipher *secrets.Cipher, out *bytes.Buffer) ([]secrets.Count, error) {
	sweeps := app.SecretSweeps(env.DB, env.Unscoped)
	counts, err := cipher.Reencrypt(ctx, sweeps...)
	return counts, commandline.WriteReencryptionReport(out, counts, err)
}

func total(counts []secrets.Count, pick func(secrets.Count) int) int {
	var n int
	for _, c := range counts {
		n += pick(c)
	}
	return n
}

// The operator's rotation end to end: rotate the keyset, re-encrypt, see a second run do nothing,
// retire the old key, and read every stored secret with what is left.
func TestRotateReencryptAndRetireLeaveEveryStoredSecretReadable(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	ctx := t.Context()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)

	// Reseal's Automation holds a live version and a draft, both with sealed secrets (fixture).
	resealVersions, err := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(fixtures.AutomationResealID)).
		Order(automationversion.ByVersion()).Select(automationversion.FieldVersion).Ints(ctx)
	require.NoError(t, err)
	require.Equal(t, []int{1, 2}, resealVersions)

	// test writes: the start under the old key ties the database to it, which the rotation has to carry over
	require.NoError(t, instancestates.NewEncryptionKey(env.Unscoped, env.Cipher).Claim(ctx))

	rotatedKeyset, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	rotated := keysetCipher(t, rotatedKeyset)

	// The fixtures were sealed under the old key; the rotated keyset still reads them.
	integrationRows, err := env.Unscoped.Integration.Query().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, integrationRows)
	for _, row := range integrationRows {
		_, err := rotated.Decrypt(row.ConfigEncrypted)
		require.NoError(t, err, "integration %d under the rotated keyset", row.ID)
	}

	var first bytes.Buffer
	counts, err := reencrypt(ctx, env, rotated, &first)
	require.NoError(t, err)
	assert.Contains(t, first.String(), "run it once more", "a run that rewrote asks for another")
	assert.Positive(t, total(counts, func(c secrets.Count) int { return c.Rewritten }))
	assert.Zero(t, total(counts, func(c secrets.Count) int { return c.Raced }))
	for _, c := range counts {
		assert.Positive(t, c.Rewritten, "%s holds a fixture that was rewritten", c.Column)
	}

	var second bytes.Buffer
	again, err := reencrypt(ctx, env, rotated, &second)
	require.NoError(t, err)
	assert.Contains(t, second.String(), "the older keys can be retired", "a run that found everything current points to retire")
	assert.Zero(t, total(again, func(c secrets.Count) int { return c.Rewritten }), "a second run is idempotent")
	for i, c := range again {
		assert.GreaterOrEqual(t, c.Current, counts[i].Rewritten, "%s: everything rewritten is current now", c.Column)
	}

	retiredKeyset, err := secrets.Retire(rotatedKeyset)
	require.NoError(t, err)
	retired := keysetCipher(t, retiredKeyset)
	require.NoError(t, instancestates.NewEncryptionKey(env.Unscoped, retired).Verify(ctx), "the retired keyset is still this database's")

	integrationRows, err = env.Unscoped.Integration.Query().All(ctx)
	require.NoError(t, err)
	for _, row := range integrationRows {
		_, err := retired.Decrypt(row.ConfigEncrypted)
		require.NoError(t, err, "integration %d under the retired keyset", row.ID)
	}
	archivedIntegration := lo.ContainsBy(integrationRows, func(row *ent.Integration) bool { return row.ID == fixtures.IntegrationAcmeArchivedID })
	assert.True(t, archivedIntegration, "the archived Integration is re-encrypted too")
	withSettings := lo.Filter(integrationRows, func(row *ent.Integration, _ int) bool { return row.InboundSettingsEncrypted != "" })
	for _, row := range withSettings {
		_, err := retired.Decrypt(row.InboundSettingsEncrypted)
		require.NoError(t, err, "integration %d inbound settings", row.ID)
	}
	assertWebhookSecretsReadable(t, env, retired)
	domains, err := env.Unscoped.SendingDomain.Query().All(ctx)
	require.NoError(t, err)
	for _, row := range domains {
		_, err := retired.Decrypt(row.DkimPrivateKeyEncrypted)
		require.NoError(t, err, "sending domain %d", row.ID)
	}
	archivedDomain := lo.ContainsBy(domains, func(row *ent.SendingDomain) bool { return row.ID == fixtures.SendingDomainArchivedID })
	assert.True(t, archivedDomain, "the archived Sending domain is re-encrypted too")
	staff, err := env.DB.StaffMember.Query().All(ctx)
	require.NoError(t, err)
	enrolled := lo.Filter(staff, func(row *ent.StaffMember, _ int) bool { return row.TotpSecretEncrypted != "" })
	for _, row := range enrolled {
		_, err := retired.Decrypt(row.TotpSecretEncrypted)
		require.NoError(t, err, "staff member %d", row.ID)
	}
	assertStaffInvitationSecretsReadable(t, env, retired)
	factors, err := env.DB.SecondFactor.Query().All(ctx)
	require.NoError(t, err)
	withSecondFactor := lo.Filter(factors, func(row *ent.SecondFactor, _ int) bool { return row.SecretEncrypted != "" })
	require.NotEmpty(t, withSecondFactor)
	for _, row := range withSecondFactor {
		_, err := retired.Decrypt(row.SecretEncrypted)
		require.NoError(t, err, "second factor %d", row.ID)
	}
	rows, err := env.Unscoped.AutomationVersion.Query().All(ctx)
	require.NoError(t, err)
	var sealedFields int
	for _, row := range rows {
		httpSteps := lo.Filter(row.Steps.Steps, func(st automationstep.Step, _ int) bool { return st.Kind() == automationstep.KindHTTP })
		for _, st := range httpSteps {
			s := st.Payload.(automationstep.HTTP)
			fields := make([]string, 0, 2+len(s.Headers))
			fields = append(fields, s.URL, s.Secret)
			for _, h := range s.Headers {
				fields = append(fields, h.Value)
			}
			present := lo.Filter(fields, func(value string, _ int) bool { return value != "" })
			for _, f := range present {
				_, err := retired.Decrypt(f)
				require.NoError(t, err, "automation %d HTTP step %s", row.ID, st.ID)
				sealedFields++
			}
		}
	}
	assert.Positive(t, sealedFields, "the fixtures hold HTTP steps")
	readResealVersions := lo.FilterMap(rows, func(row *ent.AutomationVersion, _ int) (int, bool) {
		return row.Version, row.AutomationID == fixtures.AutomationResealID
	})
	assert.ElementsMatch(t, []int{1, 2}, readResealVersions, "an older version is read along with the latest")

	referenced, err := env.Unscoped.BusinessEventDelivery.Get(ctx, fixtures.BusinessEventDeliveryReferenceFailedID)
	require.NoError(t, err)
	var reference integrationv1.NotificationReference
	deliveries := businesseventdeliveries.New(env.Unscoped, env.Bus, time.Now, retired)
	require.NoError(t, deliveries.OpenReference(referenced, &reference))
	assert.Equal(t, "facts", string(reference.GetFacts()))

	// The old keyset alone no longer reads the rewritten rows: the rotation took effect.
	_, err = keysetCipher(t, cfg.EncryptionKey).Decrypt(integrationRows[0].ConfigEncrypted)
	assert.ErrorIs(t, err, secrets.ErrCiphertext)
}

func assertWebhookSecretsReadable(t *testing.T, env *testhelper.TestEnv, retired *secrets.Cipher) {
	t.Helper()
	webhooks, err := env.Unscoped.WebhookEndpoint.Query().All(t.Context())
	require.NoError(t, err)
	for _, row := range webhooks {
		_, err := retired.Decrypt(row.SecretEncrypted)
		require.NoError(t, err, "webhook endpoint %d", row.ID)
	}
	rotating := lo.Filter(webhooks, func(row *ent.WebhookEndpoint, _ int) bool { return row.PreviousSecretEncrypted != nil })
	require.NotEmpty(t, rotating, "a fixture endpoint is in the overlap of a rotation")
	for _, row := range rotating {
		_, err := retired.Decrypt(*row.PreviousSecretEncrypted)
		require.NoError(t, err, "webhook endpoint %d previous secret", row.ID)
	}
}

func assertStaffInvitationSecretsReadable(t *testing.T, env *testhelper.TestEnv, retired *secrets.Cipher) {
	t.Helper()
	ctx := t.Context()
	invitation, err := env.DB.StaffInvitation.Get(ctx, fixtures.StaffInvitationRotationActivationID)
	require.NoError(t, err)
	invitationSecret, err := retired.Decrypt(invitation.TotpSecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, fixtures.StaffInvitationRotationActivationTotpSecret, string(invitationSecret))

	pendingDelivery, err := env.DB.StaffInvitation.Get(ctx, fixtures.StaffInvitationRotationQueuedID)
	require.NoError(t, err)
	queuedURL, err := retired.Decrypt(pendingDelivery.ActivationURLEncrypted)
	require.NoError(t, err)
	queuedLink, err := url.Parse(string(queuedURL))
	require.NoError(t, err)
	// test writes: the activation inspect is the request that proves the queued invitation's re-encrypted link still opens
	recipient, err := env.StaffAnonymous(t).StaffActivationLookupCreate(ctx, &staffapi.StaffInvitationLinkInput{Token: queuedLink.Fragment})
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.StaffInvitationRotationQueuedEmail, recipient.Email)
}

// A Rule version's http Actions are sealed per field too, and a Firing reads its version after the
// Rule is deleted: every version of a deleted Rule, its draft included, reads under the retired key.
func TestReencryptCoversEveryVersionOfADeletedRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)

	// Reseal's deleted Rule (fixture) fired, so deleting it discarded it and kept every version: an
	// older one with two http Actions, the live one, and a draft with a header and a signing secret.
	rotatedKeyset, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	_, err = reencrypt(ctx, env, keysetCipher(t, rotatedKeyset), &bytes.Buffer{})
	require.NoError(t, err)
	retiredKeyset, err := secrets.Retire(rotatedKeyset)
	require.NoError(t, err)
	opener := rules.New(keysetCipher(t, retiredKeyset), env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	versions, err := env.Unscoped.RuleVersion.Query().Where(ruleversion.RuleID(fixtures.RuleResealDeletedID)).Order(ruleversion.ByVersion()).All(ctx)
	require.NoError(t, err)
	versionNumbers := lo.Map(versions, func(v *ent.RuleVersion, _ int) int { return v.Version })
	require.Equal(t, []int{1, 2, 3}, versionNumbers)
	var opened []httpcall.Opened
	for _, v := range versions {
		for _, a := range v.Actions {
			o, err := opener.OpenHTTP(a)
			require.NoError(t, err, "rule version %d http Action %s", v.ID, a.ID)
			opened = append(opened, o)
		}
	}
	openedURLs := lo.Map(opened, func(o httpcall.Opened, _ int) string { return o.URL })
	assert.Equal(t, []string{
		"https://hooks.example.com/notify", "https://hooks.example.com/notify",
		"https://hooks.example.com/notify", "https://hooks.example.test/rule",
	}, openedURLs, "the older version's two Actions, the live one and the draft's")

	assert.Contains(t, opened, httpcall.Opened{
		URL: "https://hooks.example.test/rule", Secret: ruleDraftSecret,
		Headers: map[string]string{"Authorization": "Bearer rule-draft"},
	})
}

// Every Webhook endpoint's secret opens under the retired keyset, the previous one of a rotation included.
func assertWebhookSecretsReadable(t *testing.T, env *testhelper.TestEnv, retired *secrets.Cipher) {
	t.Helper()
	webhooks, err := env.Unscoped.WebhookEndpoint.Query().All(t.Context())
	require.NoError(t, err)
	for _, row := range webhooks {
		_, err := retired.Decrypt(row.SecretEncrypted)
		require.NoError(t, err, "webhook endpoint %d", row.ID)
	}
	rotating := lo.Filter(webhooks, func(row *ent.WebhookEndpoint, _ int) bool { return row.PreviousSecretEncrypted != nil })
	require.NotEmpty(t, rotating, "a fixture endpoint is in the overlap of a rotation")
	for _, row := range rotating {
		_, err := retired.Decrypt(*row.PreviousSecretEncrypted)
		require.NoError(t, err, "webhook endpoint %d previous secret", row.ID)
	}
}

// A value the keyset cannot read means a key is missing: the run stops and says where.
func TestReencryptStopsOnAValueNoKeyReads(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	foreign, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	foreignKey := keysetCipher(t, foreign)
	var out bytes.Buffer

	counts, err := reencrypt(ctx, env, foreignKey, &out)

	require.ErrorIs(t, err, secrets.ErrCiphertext)
	require.ErrorContains(t, err, "re-encryption stopped: connection_topic_subscriptions.verification_settings_encrypted")
	assert.Empty(t, counts)
	assert.NotContains(t, out.String(), "run it once more")
	assert.NotContains(t, out.String(), "can be retired")
}
