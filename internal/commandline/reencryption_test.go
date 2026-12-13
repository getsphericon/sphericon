package commandline_test

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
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
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/httpspec"
	"github.com/getsphericon/sphericon/internal/kernel/ruleaction"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

	staffInvitations := setUpStaffInvitationSecrets(t, env, now)

	// An Enrollment stands on the first version of the Slack Automation (fixture), so editing its
	// steps leaves that version as it was and adds a second: both hold sealed secrets.
	slack := testhelper.LatestSteps(ctx, t, env.Unscoped, fixtures.AutomationNotifySlackID)
	_, err = testhelper.Module[*automations.Module](env).Update(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationNotifySlackID, automations.UpdateInput{Revision: new(env.AutomationRevision(ctx, t, fixtures.AutomationNotifySlackID)), Steps: new(automationstep.Root(
		automationstep.Step{ID: slack.Steps[0].ID, Payload: automationstep.HTTP{Name: "notify", URL: "https://hooks.example.test/v2", Body: `{"v":2}`, Secret: testhelper.SigningSecret("second-version")}},
	))})
	require.NoError(t, err)
	slackVersions, err := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(fixtures.AutomationNotifySlackID)).
		Order(automationversion.ByVersion()).Select(automationversion.FieldVersion).Ints(ctx)
	require.NoError(t, err)
	require.Equal(t, []int{1, 2}, slackVersions)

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

	integrationRows, err = env.Unscoped.Integration.Query().All(ctx)
	require.NoError(t, err)
	for _, row := range integrationRows {
		_, err := retired.Decrypt(row.ConfigEncrypted)
		require.NoError(t, err, "integration %d under the retired keyset", row.ID)
	}
	archivedIntegration := lo.ContainsBy(integrationRows, func(row *ent.Integration) bool { return row.ID == fixtures.IntegrationAcmeArchivedID })
	assert.True(t, archivedIntegration, "the archived Integration is re-encrypted too")
	withParams := lo.Filter(integrationRows, func(row *ent.Integration, _ int) bool { return row.ParamsEncrypted != "" })
	for _, row := range withParams {
		_, err := retired.Decrypt(row.ParamsEncrypted)
		require.NoError(t, err, "integration %d params", row.ID)
	}
	webhooks, err := env.Unscoped.WebhookEndpoint.Query().All(ctx)
	require.NoError(t, err)
	for _, row := range webhooks {
		_, err := retired.Decrypt(row.SecretEncrypted)
		require.NoError(t, err, "webhook endpoint %d", row.ID)
	}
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
	assertStaffInvitationSecretsReadable(t, env, retired, staffInvitations)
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
	readSlackVersions := lo.FilterMap(rows, func(row *ent.AutomationVersion, _ int) (int, bool) {
		return row.Version, row.AutomationID == fixtures.AutomationNotifySlackID
	})
	assert.ElementsMatch(t, []int{1, 2}, readSlackVersions, "an older version is read along with the latest")

	// The old keyset alone no longer reads the rewritten rows: the rotation took effect.
	_, err = keysetCipher(t, cfg.EncryptionKey).Decrypt(integrationRows[0].ConfigEncrypted)
	assert.ErrorIs(t, err, secrets.ErrCiphertext)
}

const rotationDeliveryEmail = "rotation-queued@example.com"

type staffInvitationSecrets struct {
	activationID int64
	totpSecret   string
	deliveryID   int64
}

func setUpStaffInvitationSecrets(t *testing.T, env *testhelper.TestEnv, now time.Time) staffInvitationSecrets {
	t.Helper()
	ctx := t.Context()
	// A pending Staff activation holds a sealed TOTP secret until the invitee confirms it.
	// test writes: the sign-in seals a Staff session whose invitations the test then rotates the key under
	session := env.StaffSignIn(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, func() string {
		code, err := totp.GenerateCode(fixtures.StaffEnrolledTotpSecret, now)
		require.NoError(t, err)
		return code
	})
	actor := env.StaffWithToken(t, session.Value)
	// test writes: the invitation seals a TOTP secret under the key the rotation re-encrypts, so the sealing is part of what the test checks
	issued, err := actor.StaffInvitationsCreate(ctx, &staffapi.StaffInvitationInput{
		Email: "rotation-invite@example.com", Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	messages := env.SystemMail.To("rotation-invite@example.com")
	require.NotEmpty(t, messages)
	_, remainder, found := strings.Cut(messages[0].Text, "\n\n")
	require.True(t, found)
	activationURL, _, _ := strings.Cut(remainder, "\n\n")
	link, err := url.Parse(activationURL)
	require.NoError(t, err)
	// test writes: the activation start seals the invitee's TOTP secret under the key the rotation re-encrypts
	activation, err := env.StaffAnonymous(t).StaffActivationStart(ctx, &staffapi.StaffActivationStartInput{
		Token: link.Fragment, Password: "a password for the rotation test",
	})
	require.NoError(t, err)

	// test writes: the queued invitation seals its activation URL under the key the rotation re-encrypts
	queued, err := actor.StaffInvitationsCreate(ctx, &staffapi.StaffInvitationInput{
		Email: rotationDeliveryEmail, Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateQueued, queued.Invitation.DeliveryState)

	return staffInvitationSecrets{
		activationID: testhelper.Key(issued.Invitation.ID),
		totpSecret:   activation.Enrolment.Secret,
		deliveryID:   testhelper.Key(queued.Invitation.ID),
	}
}

func assertStaffInvitationSecretsReadable(t *testing.T, env *testhelper.TestEnv, retired *secrets.Cipher, expected staffInvitationSecrets) {
	t.Helper()
	ctx := t.Context()
	invitation, err := env.DB.StaffInvitation.Get(ctx, expected.activationID)
	require.NoError(t, err)
	invitationSecret, err := retired.Decrypt(invitation.TotpSecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, expected.totpSecret, string(invitationSecret))

	pendingDelivery, err := env.DB.StaffInvitation.Get(ctx, expected.deliveryID)
	require.NoError(t, err)
	queuedURL, err := retired.Decrypt(pendingDelivery.ActivationURLEncrypted)
	require.NoError(t, err)
	queuedLink, err := url.Parse(string(queuedURL))
	require.NoError(t, err)
	// test writes: the activation inspect is the request that proves the queued invitation's re-encrypted link still opens
	recipient, err := env.StaffAnonymous(t).StaffActivationInspect(ctx, &staffapi.StaffInvitationLinkInput{Token: queuedLink.Fragment})
	require.NoError(t, err)
	assert.EqualValues(t, rotationDeliveryEmail, recipient.Email)
}

// A Rule version's http Actions are sealed per field too, and a Firing reads its version after the
// Rule is deleted: every version of a deleted Rule, its draft included, reads under the retired key.
func TestReencryptCoversEveryVersionOfADeletedRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)

	// The HTTP Rule (fixture) has a live version with one http Action and an older one with two;
	// a draft with a header and a signing secret makes a third version. The Rule has Firings, so
	// deleting it discards it and keeps every version for them.
	acme := env.DB.Scoped(fixtures.AcmeID)
	module := testhelper.Module[*rules.Module](env)
	_, err = module.Update(ctx, acme, fixtures.RuleHTTPExecutionID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme, fixtures.RuleHTTPExecutionID)), Actions: &[]ruleaction.Action{{
		Type: ruleaction.HTTP,
		URL:  "https://hooks.example.test/rule", Body: "{}", Secret: ruleDraftSecret,
		Headers: []httpspec.Header{{Name: "Authorization", Value: "Bearer rule-draft"}},
	}}})
	require.NoError(t, err)
	require.NoError(t, module.Delete(ctx, acme, fixtures.RuleHTTPExecutionID))

	rotatedKeyset, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	_, err = reencrypt(ctx, env, keysetCipher(t, rotatedKeyset), &bytes.Buffer{})
	require.NoError(t, err)
	retiredKeyset, err := secrets.Retire(rotatedKeyset)
	require.NoError(t, err)
	opener := rules.New(keysetCipher(t, retiredKeyset), env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), nil, time.Now)

	versions, err := env.Unscoped.RuleVersion.Query().Where(ruleversion.RuleID(fixtures.RuleHTTPExecutionID)).Order(ruleversion.ByVersion()).All(ctx)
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
	require.ErrorContains(t, err, "re-encryption stopped: integrations.config_encrypted")
	assert.Empty(t, counts)
	assert.NotContains(t, out.String(), "run it once more")
	assert.NotContains(t, out.String(), "can be retired")
}
