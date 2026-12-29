package site_test

import (
	"context"
	"io"
	"iter"
	"net/http"
	"testing"
	"time"

	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// storedOrganizationAudit is the Organization audit log of an Edition whose License has the Audit
// log: it holds one entry and keeps what the core last asked it.
type storedOrganizationAudit struct {
	app.EditionAudit

	listedOf     int64
	listedFilter auditlog.OrganizationFilter
	exported     auditlog.OrganizationExportInput
}

func (*storedOrganizationAudit) Licensed() bool { return true }

func (a *storedOrganizationAudit) OrganizationList(_ context.Context, in auditlog.OrganizationListInput) (pagination.Page[*ent.OrganizationAuditEntry], error) {
	a.listedOf, a.listedFilter = in.OrganizationID, in.Filter
	entry := &ent.OrganizationAuditEntry{
		ID: 1, CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ActorKind: auditactor.OrganizationToken, ActorID: new("9"), ActorName: new("provisioning"),
		Action: organizationaudit.ActionRename, Diff: map[string]any{"name": map[string]any{events.DiffFrom: "Acme", events.DiffTo: "Acme Group"}},
	}
	return pagination.NewPage([]*ent.OrganizationAuditEntry{entry}, in.Page, 1), nil
}

func (*storedOrganizationAudit) OrganizationFacets(context.Context, int64) (auditlog.OrganizationFacets, error) {
	return auditlog.OrganizationFacets{Actors: []auditlog.Actor{{Kind: events.ActorUser, ID: new("1"), Name: new("John")}}, Actions: []string{organizationaudit.ActionRename}}, nil
}

func (a *storedOrganizationAudit) OrganizationExport(_ context.Context, in auditlog.OrganizationExportInput) (iter.Seq2[[]byte, error], error) {
	a.exported = in
	return func(yield func([]byte, error) bool) { _ = yield([]byte("action\n"), nil) }, nil
}

func withStoredOrganizationAudit(t *testing.T) (*testhelper.TestEnv, *storedOrganizationAudit) {
	t.Helper()
	log := &storedOrganizationAudit{}
	return testhelper.Setup(t, testhelper.WithEdition(func(i do.Injector) {
		do.OverrideValue(i, app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseAudit, instancestates.LicenseStaff}})
		do.OverrideValue(i, app.EditionParts{Audit: log})
	})), log
}

func TestAnOrganizationOwnerReadsTheOrganizationAuditLog(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := organizationID(fixtures.AcmeOrganizationID)

	page, err := owner.SiteOrganizationAuditList(t.Context(), siteapi.SiteOrganizationAuditListParams{
		OrganizationID: acme,
		Action:         siteapi.NewOptOrganizationAuditAction(siteapi.OrganizationAuditActionOrganizationRename),
		ActorKind:      siteapi.NewOptAuditActorKind(siteapi.AuditActorKindOrganizationToken),
		ActorID:        siteapi.NewOptString("9"),
	})
	require.NoError(t, err)
	facets, err := owner.SiteOrganizationAuditFacets(t.Context(), siteapi.SiteOrganizationAuditFacetsParams{OrganizationID: acme})
	require.NoError(t, err)

	assert.Equal(t, int64(fixtures.AcmeOrganizationID), log.listedOf)
	assert.Equal(t, auditlog.OrganizationFilter{ActorKind: events.ActorOrganizationToken, ActorID: "9", Action: organizationaudit.ActionRename}, log.listedFilter)
	actions := lo.Map(page.Items, func(e siteapi.SiteOrganizationAuditEntry, _ int) siteapi.OrganizationAuditAction { return e.Action })
	kinds := lo.Map(page.Items, func(e siteapi.SiteOrganizationAuditEntry, _ int) siteapi.AuditActorKind { return e.Actor.Kind })
	actors := lo.Map(facets.Actors, func(actor siteapi.AuditActor, _ int) string { return actor.Name.Value })
	assert.Equal(t, []siteapi.OrganizationAuditAction{siteapi.OrganizationAuditActionOrganizationRename}, actions)
	assert.Equal(t, []siteapi.AuditActorKind{siteapi.AuditActorKindOrganizationToken}, kinds)
	assert.Equal(t, []siteapi.OrganizationAuditAction{siteapi.OrganizationAuditActionOrganizationRename}, facets.Actions)
	assert.Equal(t, []string{"John"}, actors)
}

func TestTheOrganizationAuditLogIsExportedAsItsOwner(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)

	file, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOrganizationAuditExport(t.Context(), siteapi.SiteOrganizationAuditExportParams{
		OrganizationID: organizationID(fixtures.AcmeOrganizationID),
		Action:         siteapi.NewOptOrganizationAuditAction(siteapi.OrganizationAuditActionOrganizationRename),
	})
	require.NoError(t, err)
	content, err := io.ReadAll(file.Response)
	require.NoError(t, err)

	assert.Contains(t, file.ContentDisposition, "organization-audit-log-")
	assert.Equal(t, "action\n", string(content))
	assert.Equal(t, int64(fixtures.AcmeOrganizationID), log.exported.OrganizationID)
	assert.Equal(t, events.ActorUser, log.exported.Actor.Kind, "the Owner is the one the export is recorded by")
	assert.Equal(t, auditlog.OrganizationFilter{Action: organizationaudit.ActionRename}, log.exported.Filter)
}

// organizationAuditReads asks every read of the Organization audit log and answers their errors.
func organizationAuditReads(t *testing.T, c *siteapi.Client, id siteapi.EntityID) []error {
	t.Helper()
	_, listed := c.SiteOrganizationAuditList(t.Context(), siteapi.SiteOrganizationAuditListParams{OrganizationID: id})
	_, faceted := c.SiteOrganizationAuditFacets(t.Context(), siteapi.SiteOrganizationAuditFacetsParams{OrganizationID: id})
	_, exported := c.SiteOrganizationAuditExport(t.Context(), siteapi.SiteOrganizationAuditExportParams{OrganizationID: id})
	return []error{listed, faceted, exported}
}

func TestOnlyAnOrganizationOwnerReadsTheOrganizationAuditLog(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)
	token, err := mintOrganizationToken(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), "provisioning")
	require.NoError(t, err)

	for name, want := range map[string]struct {
		client *siteapi.Client
		of     int64
		status int
	}{
		"a Billing member of it":  {env.SiteActor(t, fixtures.ProviderOnlyPiaEmail), fixtures.AcmeOrganizationID, http.StatusForbidden},
		"a member of a Workspace": {env.SiteActor(t, fixtures.MemberMaryEmail), fixtures.AcmeOrganizationID, http.StatusNotFound},
		"an Organization token":   {env.SiteWithToken(t, token.Token), fixtures.HarborOrganizationID, http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			for _, err := range organizationAuditReads(t, want.client, organizationID(want.of)) {
				testhelper.SiteRefusal(t, err, want.status)
			}
			assert.Zero(t, log.listedOf)
			assert.Zero(t, log.exported.OrganizationID)
		})
	}
}

func TestTheOrganizationAuditLogIsRefusedWithoutAnEdition(t *testing.T) {
	env := testhelper.Setup(t)

	for _, err := range organizationAuditReads(t, env.SiteActor(t, fixtures.OwnerJohnEmail), organizationID(fixtures.AcmeOrganizationID)) {
		testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
	}
}
