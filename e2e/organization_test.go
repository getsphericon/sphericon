//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// An Organization Owner invites one person into two Workspaces by one email, and Deactivates them
// everywhere (ADR 0411).
func TestAPersonInvitedIntoTwoWorkspacesByOneEmailIsDeactivatedEverywhere(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t)
	owner := w.SignUpFounder()
	first := w.NameOrganization(owner, "Agency "+uniq())[0]
	organization := first.Organization.Value.ID
	second := w.CreateOrganizationWorkspace(owner, "Client "+uniq())
	person := w.SignUpFounder()

	w.InviteIntoWorkspaces(owner, organization, person.Email, first.ID, second)
	w.AcceptInvitation(person, "You're invited to 2 workspaces on sphericon")
	require.ElementsMatch(t, []siteapi.EntityID{first.ID, second}, w.SeenBy(person))

	w.DeactivateEverywhere(owner, organization, person.Email)

	assert.Empty(t, w.SeenBy(person))
}
