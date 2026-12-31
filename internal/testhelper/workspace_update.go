package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// WorkspaceAsRead is the update of the Workspace the frontend sends back (ADR 0206): the Workspace
// as c reads it, which a test then changes in the one field it is about, such as its Timezone.
func WorkspaceAsRead(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) siteapi.SiteUpdateWorkspaceInput {
	t.Helper()
	read, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return Resend[siteapi.SiteUpdateWorkspaceInput](t, read)
}

// SetTimezone changes the time zone of the Workspace as the frontend does: its update with the
// Workspace as read and the zone changed.
func SetTimezone(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, zone string) (*siteapi.SiteWorkspaceUpdateResult, error) {
	t.Helper()
	body := WorkspaceAsRead(t, c, workspaceID)
	body.Timezone = siteapi.NewOptTimeZoneName(siteapi.TimeZoneName(zone))
	// test writes: the time zone update is the operation under test: every caller asserts the zone it sets or its refusal
	return c.SiteWorkspacesUpdate(t.Context(), &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: workspaceID})
}
