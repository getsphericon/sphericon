//go:build e2e

package e2e

import "testing"

// An Owner makes a Join link; a person signs up from it through the real flow, reaches the
// Workspace from the verify mail alone, and the link's creator is told.
func TestAPersonSigningUpFromAJoinLinkReachesTheWorkspaceAndTheLinkCreatorIsTold(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t)
	token := w.CreateJoinLink()

	joiner := w.SignUpFromJoinLink(token)

	w.RequireJoinedByLink(joiner)
}
