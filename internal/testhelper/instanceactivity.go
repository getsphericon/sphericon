package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// SetActivityDestination selects the Workspace that receives the Instance activity, through the
// Staff console client c.
func SetActivityDestination(t *testing.T, c *staffapi.Client, workspaceID int64) {
	t.Helper()
	// test writes: the selection of the destination is what each caller asserts: where the activity is recorded after it, or its audit entry and refusal
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{
		WorkspaceID: EID[staffapi.EntityID](workspaceID),
	})
	require.NoError(t, err)
}

// ActivityEvents reads the Events of the Instance activity of action in the Workspace after the
// consumer ran the facts its owners published: the Instance activity is recorded by a job (ADR 0231).
func (env *TestEnv) ActivityEvents(t *testing.T, reader *siteapi.Client, workspaceID int64, action string) []siteapi.SiteEventResource {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	list, err := reader.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: EID[siteapi.EntityID](workspaceID),
		Action:      siteapi.NewOptString(action),
	})
	require.NoError(t, err)
	return list.Items
}

// EventsOfAddress reads the Events of the Workspace that name address, newest first, of action when
// it is not empty: a page at a time, since the Events list has no address filter (an address never
// travels in a URL, ADR 0330).
func EventsOfAddress(t *testing.T, reader *siteapi.Client, workspaceID int64, address, action string) []siteapi.SiteEventResource {
	t.Helper()
	const pageSize = 100
	var found []siteapi.SiteEventResource
	for page := int32(1); ; page++ {
		params := siteapi.SiteEventsListParams{
			WorkspaceID: EID[siteapi.EntityID](workspaceID),
			Page:        siteapi.NewOptInt32(page),
			PageSize:    siteapi.NewOptInt32(pageSize),
		}
		if action != "" {
			params.Action = siteapi.NewOptString(action)
		}
		list, err := reader.SiteEventsList(t.Context(), params)
		require.NoError(t, err)
		for i := range list.Items {
			if e := &list.Items[i]; !e.Email.Null && e.Email.Value == address {
				found = append(found, *e)
			}
		}
		if len(list.Items) < pageSize {
			return found
		}
	}
}
