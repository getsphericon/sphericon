package auditlog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Instance without the Enterprise Edition's Audit log refuses every read of it, and its
// retention window, as unlicensed: the refusal every surface answers alike.
func TestTheAuditLogOfAnInstanceWithoutItsLicenseIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	log := auditlog.New(nil, testhelper.Module[*workspaces.Module](env))

	_, err := log.Page(t.Context(), s, auditlog.Query{Page: pagination.Params{Page: 1, PageSize: 10}})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Facets(t.Context(), s)
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Export(t.Context(), s, events.AuditFilter{})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Retention(t.Context(), s)
	require.ErrorIs(t, err, auditlog.ErrRetentionUnlicensed)
	_, err = log.SetRetention(t.Context(), s, new(int64(1)), new(30))
	require.ErrorIs(t, err, auditlog.ErrRetentionUnlicensed)
	assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).RetentionDays, "the window stays unset")
}
