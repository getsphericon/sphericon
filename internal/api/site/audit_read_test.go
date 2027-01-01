package site_test

import (
	"context"
	"io"
	"iter"
	"testing"

	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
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

func (a storedAudit) List(_ context.Context, _ *scoped.Scoped, _ events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error) {
	return pagination.NewPage([]*ent.AuditEntry{a.entry}, p, 1), nil
}

func (a storedAudit) Facets(context.Context, *scoped.Scoped) (auditlog.Facets, error) {
	return auditlog.Facets{Actors: []auditlog.Actor{auditlog.StaffActor()}, Actions: []auditaction.Action{a.entry.Action}, TargetTypes: []string{a.entry.TargetType}}, nil
}

func (a storedAudit) Export(context.Context, *scoped.Scoped, events.AuditFilter) (iter.Seq2[[]byte, error], error) {
	return func(yield func([]byte, error) bool) {
		_ = yield([]byte("action\n"), nil) && yield([]byte(a.entry.Action+"\n"), nil)
	}, nil
}

// withStoredAudit is an Instance whose Edition stores the entry of a Staff member's suspension.
func withStoredAudit(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	entry, err := testhelper.Setup(t).Unscoped.AuditEntry.Get(t.Context(), fixtures.InitechAuditStaffSuspendID)
	require.NoError(t, err)
	return testhelper.Setup(t, testhelper.WithEdition(func(i do.Injector) {
		do.OverrideValue(i, app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseAudit, instancestates.LicenseStaff}})
		do.OverrideValue(i, app.EditionParts{Audit: storedAudit{entry: entry}})
	}))
}

// maskedStaff is a Staff member as a customer sees them: that staff acted, and never who.
var maskedStaff = siteapi.AuditActor{Kind: siteapi.AuditActorKindStaff, ID: siteapi.NilString{Null: true}, Name: siteapi.NewNilString(events.StaffLabel)}

func TestSiteAuditListShowsTheEntriesOfAnEditionWithTheStaffMasked(t *testing.T) {
	env := withStoredAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAuditListParams{WorkspaceID: eid(fixtures.AcmeID)}

	page, err := john.SiteAuditList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(e siteapi.AuditEntryResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.InitechAuditStaffSuspendID)}, ids)
	entry := page.Items[0]
	assert.Equal(t, maskedStaff, entry.Actor)
	assert.Equal(t, siteapi.AuditAction(fixtures.InitechAuditStaffSuspendAction), entry.Action)
	assert.True(t, entry.IP.Null, "no address")
	assert.True(t, entry.UserAgent.Null, "no user agent")
}

func TestSiteAuditFacetsAnswersWithTheStaffMasked(t *testing.T) {
	env := withStoredAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAuditFacetsParams{WorkspaceID: eid(fixtures.AcmeID)}

	facets, err := john.SiteAuditFacets(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteAuditFacets{
		Actors:      []siteapi.AuditActor{maskedStaff},
		Actions:     []siteapi.AuditAction{siteapi.AuditAction(fixtures.InitechAuditStaffSuspendAction)},
		TargetTypes: []string{"workspace"},
	}, facets)
}

func TestSiteAuditExportAnswersTheAuditLogAsAFile(t *testing.T) {
	env := withStoredAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAuditExportParams{WorkspaceID: eid(fixtures.AcmeID)}

	file, err := john.SiteAuditExport(t.Context(), params)

	require.NoError(t, err)
	content, err := io.ReadAll(file.Response)
	require.NoError(t, err)
	assert.Contains(t, file.ContentDisposition, "audit-log-")
	assert.Equal(t, "action\nworkspace.suspend\n", string(content))
}

func TestSiteAuditSetRetentionSetsTheWindow(t *testing.T) {
	env := withStoredAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAuditSetRetentionParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteAuditRetentionInput{RetentionDays: siteapi.NewNilRetentionDays(90)}

	set, err := john.SiteAuditSetRetention(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilRetentionDays(90), set.RetentionDays)
	acme, err := env.DB.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	assert.Equal(t, new(90), acme.RetentionDays)
}

func TestSiteAuditGetRetentionAnswersTheWindow(t *testing.T) {
	env := withStoredAudit(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteAuditGetRetentionParams{WorkspaceID: eid(fixtures.LarchID)}

	read, err := lea.SiteAuditGetRetention(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilRetentionDays(30), read.RetentionDays)
}
