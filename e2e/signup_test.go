//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A person signs up, follows the verify mail, names their Organization and reaches the first
// Workspace, named by their domain (ADR 0411).
func TestAPersonWhoSignsUpNamesTheirOrganizationAndReachesTheFirstWorkspace(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t)
	founder := w.SignUpFounder()
	offered := w.OfferedOrganizationName(founder)
	assert.Equal(t, "E2e", offered)
	name := "Founders " + uniq()

	listed := w.NameOrganization(founder, name)

	assert.Equal(t, ownersDomain, listed[0].Name)
	assert.Equal(t, name, listed[0].Organization.Value.Name)
}
