package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// storedAudit is the Audit log of an Edition whose License has it, holding one entry.
type storedAudit struct {
	app.EditionAudit

	entry *ent.AuditEntry
}

func (storedAudit) Licensed() bool { return true }

func (a storedAudit) List(_ context.Context, _ *scoped.Scoped, _ events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error) {
	return pagination.NewPage([]*ent.AuditEntry{a.entry}, p, 1), nil
}

// editionWithAudit is the Instance of an Edition licensed for the Audit log, holding one entry of a
// Staff member.
func editionWithAudit(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	entry := testhelper.Setup(t).Unscoped.AuditEntry.GetX(t.Context(), fixtures.InitechAuditStaffSuspendID)
	return testhelper.Setup(t, testhelper.WithEdition(func(i do.Injector) {
		do.OverrideValue(i, app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseAudit, instancestates.LicenseStaff}})
		do.OverrideValue(i, app.EditionParts{Audit: storedAudit{entry: entry}})
	}))
}

func TestTheAuditLogOfAnEditionIsReadByATokenWithTheStaffMasked(t *testing.T) {
	env := editionWithAudit(t)
	auditor := env.ExternalScoped(t, apitokens.ScopeAuditRead)

	page, err := auditor.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{})

	require.NoError(t, err)
	got := page.Items[0]
	assert.Equal(t, externalapi.AuditActor{Kind: externalapi.AuditActorKindStaff, ID: externalapi.NilString{Null: true}, Name: externalapi.NewNilString(events.StaffLabel)}, got.Actor)
	assert.Equal(t, fixtures.InitechAuditStaffSuspendAction, string(got.Action))
	assert.True(t, got.IP.Null, "no address")
}

func TestTheAuditLogOfAnEditionNeedsTheAuditReadScope(t *testing.T) {
	env := editionWithAudit(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := reader.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "a token without audit:read")
}
