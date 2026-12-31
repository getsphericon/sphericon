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
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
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

// What the list is asked reaches the log as it was asked, and an entry keeps who made it: here a script
// with an Organization token.
func TestSiteOrganizationAuditListAnswersTheOwnerTheFilteredLog(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteOrganizationAuditListParams{
		OrganizationID: eid(fixtures.AcmeOrganizationID),
		Action:         siteapi.NewOptOrganizationAuditAction(siteapi.OrganizationAuditActionOrganizationRename),
		ActorKind:      siteapi.NewOptAuditActorKind(siteapi.AuditActorKindOrganizationToken),
		ActorID:        siteapi.NewOptString("9"),
	}

	page, err := john.SiteOrganizationAuditList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeOrganizationID), log.listedOf)
	assert.Equal(t, auditlog.OrganizationFilter{ActorKind: events.ActorOrganizationToken, ActorID: "9", Action: organizationaudit.ActionRename}, log.listedFilter)
	entries := lo.Map(page.Items, func(e siteapi.SiteOrganizationAuditEntry, _ int) string {
		return string(e.Action) + " by " + string(e.Actor.Kind) + " " + e.Actor.Name.Value
	})
	assert.Equal(t, []string{"organization.rename by organization_token provisioning"}, entries)
}

func TestSiteOrganizationAuditFacetsAnswersTheOwnerWhatTheLogCanBeFilteredBy(t *testing.T) {
	env, _ := withStoredOrganizationAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteOrganizationAuditFacetsParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	facets, err := john.SiteOrganizationAuditFacets(t.Context(), params)

	require.NoError(t, err)
	actors := lo.Map(facets.Actors, func(actor siteapi.AuditActor, _ int) string { return actor.Name.Value })
	assert.Equal(t, []string{"John"}, actors)
	assert.Equal(t, []siteapi.OrganizationAuditAction{siteapi.OrganizationAuditActionOrganizationRename}, facets.Actions)
}

// The Owner is the one the export is recorded by.
func TestSiteOrganizationAuditExportIsMadeAsTheOwner(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteOrganizationAuditExportParams{
		OrganizationID: eid(fixtures.AcmeOrganizationID),
		Action:         siteapi.NewOptOrganizationAuditAction(siteapi.OrganizationAuditActionOrganizationRename),
	}

	file, err := john.SiteOrganizationAuditExport(t.Context(), params)

	require.NoError(t, err)
	content, err := io.ReadAll(file.Response)
	require.NoError(t, err)
	assert.Contains(t, file.ContentDisposition, "organization-audit-log-")
	assert.Equal(t, "action\n", string(content))
	assert.Equal(t, int64(fixtures.AcmeOrganizationID), log.exported.OrganizationID)
	assert.Equal(t, events.SessionActor(fixtures.OwnerJohnID, fixtures.OwnerJohnName), log.exported.Actor)
	assert.Equal(t, auditlog.OrganizationFilter{Action: organizationaudit.ActionRename}, log.exported.Filter)
}

// organizationAuditReads are the reads of the Organization audit log of the Organization id.
func organizationAuditReads(id siteapi.EntityID) map[string]func(ctx context.Context, c *siteapi.Client) error {
	return map[string]func(ctx context.Context, c *siteapi.Client) error{
		"the list": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteOrganizationAuditList(ctx, siteapi.SiteOrganizationAuditListParams{OrganizationID: id})
			return err
		},
		"the facets": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteOrganizationAuditFacets(ctx, siteapi.SiteOrganizationAuditFacetsParams{OrganizationID: id})
			return err
		},
		"the export": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteOrganizationAuditExport(ctx, siteapi.SiteOrganizationAuditExportParams{OrganizationID: id})
			return err
		},
	}
}

func TestOnlyAnOrganizationOwnerReadsTheOrganizationAuditLog(t *testing.T) {
	env, log := withStoredOrganizationAudit(t)
	token := credentials.OrganizationToken.Value(fixtures.OrganizationTokenTidewaterPrefix, fixtures.OrganizationTokenTidewaterSecret)

	for who, tc := range map[string]struct {
		actor        *siteapi.Client
		organization int64
		status       int
	}{
		"a Billing member of it":  {env.SiteActor(t, fixtures.ProviderOnlyPiaEmail), fixtures.AcmeOrganizationID, http.StatusForbidden},
		"a member of a Workspace": {env.SiteActor(t, fixtures.MemberMaryEmail), fixtures.AcmeOrganizationID, http.StatusNotFound},
		"an Organization token":   {env.SiteWithToken(t, token), fixtures.TidewaterOrganizationID, http.StatusUnauthorized},
	} {
		for what, read := range organizationAuditReads(eid(tc.organization)) {
			t.Run(what+" to "+who, func(t *testing.T) {
				err := read(t.Context(), tc.actor)

				testhelper.SiteRefusal(t, err, tc.status)
				assert.Zero(t, log.listedOf)
				assert.Zero(t, log.exported.OrganizationID)
			})
		}
	}
}

func TestTheOrganizationAuditLogIsRefusedWithoutAnEdition(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for what, read := range organizationAuditReads(eid(fixtures.AcmeOrganizationID)) {
		t.Run(what, func(t *testing.T) {
			err := read(t.Context(), john)

			testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
		})
	}
}
