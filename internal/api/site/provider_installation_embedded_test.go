//go:build provider_installation

package site_test

import (
	"testing"

	"github.com/getsphericon/integrations/integrationstest"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The installation script rebuilds the app against a catalog with new adapters.
func TestSiteEmbeddedProviderInstallation(t *testing.T) {
	t.Run("email", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WorkspaceMailThroughExecutor())
		emailJourney(t, env, integrationstest.InstalledEmail(), "mailbox", "byline")
	})
	t.Run("event source", func(t *testing.T) {
		env := testhelper.Setup(t)
		eventSourceJourney(t, env)
	})
}
