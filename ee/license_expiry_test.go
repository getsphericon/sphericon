package ee_test

import (
	"crypto/ed25519"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/auditentries"
	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// lapse is a key pair and the keys it signs for the lapse scenarios (ADR 0035): one that
// expired yesterday, one that is still valid, and one signed by somebody else.
type lapse struct {
	pub                    ed25519.PublicKey
	expired, valid, forged string
	expiredOn              time.Time
}

// lapseNow is the frozen clock of the lapse scenarios, so the keys' dates never drift.
var lapseNow = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

func lapseClock() time.Time { return lapseNow }

func newLapse(t *testing.T) lapse {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	_, other, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	l := lapse{pub: pub, expiredOn: lapseNow.Add(-24 * time.Hour)}
	future := lapseNow.Add(24 * time.Hour)
	features := []licensekey.Feature{licensekey.FeatureAudit, licensekey.FeatureRetention, licensekey.FeatureStaff}
	l.expired, err = licensekey.Issue(priv, &l.expiredOn, features...)
	require.NoError(t, err)
	l.valid, err = licensekey.Issue(priv, &future, features...)
	require.NoError(t, err)
	l.forged, err = licensekey.Issue(other, &future, features...)
	require.NoError(t, err)
	return l
}

// The Staff console shows when the key expired (internal/api/staff); no Workspace does.
func TestAnExpiredLicenseKeyBootsAsTheCore(t *testing.T) {
	l := newLapse(t)
	env := eetest.Setup(t, eetest.WithLicenseKey(l.pub, l.expired), testhelper.WithClock(lapseClock))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := john.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired, "the Audit log is dark without its feature")
	// test writes: building the report reads the Instance's state row through Ensure, which inserts it when absent (the fixtures hold it, so nothing is written); the report is what the test reads
	report, err := testhelper.Module[*instancestates.Telemetry](env).TelemetryReport(t.Context())
	require.NoError(t, err)

	assert.Equal(t, telemetryapi.TelemetryEditionCore, report.Edition, "a lapsed key reports the core")
}

func TestAForgedLicenseKeyIsRefusedEvenWhenItIsNotExpired(t *testing.T) {
	l := newLapse(t)

	_, err := licensekey.Load(l.forged, l.pub, lapseNow, slog.Default())

	assert.ErrorIs(t, err, licensekey.ErrInvalid)
}

func TestRenewingTheKeyRestoresTheAuditLogWithItsData(t *testing.T) {
	l := newLapse(t)
	env := eetest.Setup(t, eetest.WithLicenseKey(l.pub, l.expired), testhelper.WithClock(lapseClock))
	acme := env.DB.Scoped(fixtures.AcmeID)
	stored := acme.AuditEntry().Query().Order(ent.Desc(auditentry.FieldID)).IDsX(t.Context())
	require.NotEmpty(t, stored, "the fixtures carry an Audit entry")
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired, "dark while the key is lapsed")

	// Renewal: the same database read under the renewed key, as after a restart.
	renewed, err := licensekey.Parse(l.valid, l.pub, lapseNow)
	require.NoError(t, err)
	log := auditentries.NewLog(env.Unscoped, renewed, env.Bus)
	require.True(t, log.Licensed())
	page, err := log.Entries(t.Context(), acme, auditlog.EntriesInput{Limit: len(stored) + 1})
	require.NoError(t, err)
	listed := lo.Map(page.Items, func(e *ent.AuditEntry, _ int) int64 { return e.ID })
	assert.Equal(t, stored, listed, "nothing was deleted or altered while lapsed")
}
