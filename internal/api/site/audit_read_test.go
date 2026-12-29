package site_test

import (
	"context"
	"io"
	"iter"
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// storedAudit is the Audit log of an Edition whose License has it: it holds one entry and answers what
// the core asks of it.
type storedAudit struct {
	app.EditionAudit

	entry *ent.AuditEntry
}

func (storedAudit) Licensed() bool          { return true }
func (storedAudit) RetentionLicensed() bool { return true }

func (a storedAudit) List(_ context.Context, _ *ent.Scoped, _ events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error) {
	return pagination.NewPage([]*ent.AuditEntry{a.entry}, p, 1), nil
}

func (a storedAudit) Facets(context.Context, *ent.Scoped) (auditlog.Facets, error) {
	return auditlog.Facets{Actors: []auditlog.Actor{auditlog.StaffActor()}, Actions: []auditaction.Action{a.entry.Action}, TargetTypes: []string{a.entry.TargetType}}, nil
}

func (a storedAudit) Export(context.Context, *ent.Scoped, events.AuditFilter) (iter.Seq2[[]byte, error], error) {
	return func(yield func([]byte, error) bool) {
		_ = yield([]byte("action\n"), nil) && yield([]byte(a.entry.Action+"\n"), nil)
	}, nil
}

// withStoredAudit is an Instance whose Edition stores the entry of a Staff member's suspension.
func withStoredAudit(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	entry := testhelper.Setup(t).Unscoped.AuditEntry.GetX(t.Context(), fixtures.InitechAuditStaffSuspendID)
	return testhelper.Setup(t, testhelper.WithEdition(func(i do.Injector) {
		do.OverrideValue(i, app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseAudit, instancestates.LicenseStaff}})
		do.OverrideValue(i, app.EditionParts{Audit: storedAudit{entry: entry}})
	}))
}

func TestTheAuditLogOfAnEditionIsListedWithTheStaffMasked(t *testing.T) {
	env := withStoredAudit(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	page, err := owner.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: acme})
	require.NoError(t, err)
	facets, err := owner.SiteAuditFacets(t.Context(), siteapi.SiteAuditFacetsParams{WorkspaceID: acme})
	require.NoError(t, err)

	staff := siteapi.AuditActor{Kind: siteapi.AuditActorKindStaff, ID: siteapi.NilString{Null: true}, Name: siteapi.NewNilString(events.StaffLabel)}
	entry := page.Items[0]
	assert.Equal(t, staff, entry.Actor)
	assert.Equal(t, fixtures.InitechAuditStaffSuspendAction, string(entry.Action))
	assert.True(t, entry.IP.Null, "no address")
	assert.True(t, entry.UserAgent.Null, "no user agent")
	assert.Equal(t, siteapi.SiteAuditFacets{Actors: []siteapi.AuditActor{staff}, Actions: []siteapi.AuditAction{entry.Action}, TargetTypes: []string{"workspace"}}, *facets)
}

func TestTheAuditLogOfAnEditionIsDownloadedAsAFile(t *testing.T) {
	env := withStoredAudit(t)

	file, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	content, err := io.ReadAll(file.Response)
	require.NoError(t, err)

	assert.Contains(t, file.ContentDisposition, "audit-log-")
	assert.Equal(t, "action\nworkspace.suspend\n", string(content))
}

func TestTheAuditRetentionWindowIsSetAndRead(t *testing.T) {
	env := withStoredAudit(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	// test writes: the set is the operation under test.
	set, err := owner.SiteAuditSetRetention(t.Context(), &siteapi.SiteAuditRetentionInput{RetentionDays: siteapi.NewNilRetentionDays(90)}, siteapi.SiteAuditSetRetentionParams{WorkspaceID: acme})
	require.NoError(t, err)
	read, err := owner.SiteAuditGetRetention(t.Context(), siteapi.SiteAuditGetRetentionParams{WorkspaceID: acme})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewNilRetentionDays(90), read.RetentionDays)
	assert.Equal(t, set, read)
}
