package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organizationauditentry"
	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// OrganizationAuditEntries are the entries of the Organization audit log of the Organization id,
// oldest first; with actions, only those of these actions. Without an Edition no operation reads the log.
func (env *TestEnv) OrganizationAuditEntries(t *testing.T, id int64, actions ...string) []*ent.OrganizationAuditEntry {
	t.Helper()
	q := env.DB.OrganizationAuditEntry.Query().
		Where(organizationauditentry.OrganizationID(id)).
		Order(ent.Asc(organizationauditentry.FieldID))
	if len(actions) > 0 {
		q.Where(organizationauditentry.ActionIn(actions...))
	}
	entries, err := q.All(t.Context())
	require.NoError(t, err)
	return entries
}

// AddOrganizationOwner gives the User a second Organization Owner role beside the present ones, in
// the Organization of the Workspace: the last one cannot delete themself (ADR 0411), and a test of
// another rule of User deletion starts where that one does not refuse.
func (env *TestEnv) AddOrganizationOwner(t *testing.T, workspaceID, userID int64) {
	t.Helper()
	ws, err := env.DB.Workspace.Get(t.Context(), workspaceID)
	require.NoError(t, err)
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the state under test, which the appointment makes only from a Workspace's members
		return tx.OrganizationRole.Create().
			SetOrganizationID(*ws.OrganizationID).SetUserID(userID).SetRole(organizationrole.Owner).
			Exec(t.Context())
	})
}
