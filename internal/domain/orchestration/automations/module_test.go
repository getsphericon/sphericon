package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestModuleIsConfinedToTheScopedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	acme, globex := scoped.New(env.DB, fixtures.AcmeID), scoped.New(env.DB, fixtures.GlobexID)

	_, err := m.Get(ctx, acme, fixtures.AutomationGlobexID)
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Get(ctx, globex, fixtures.AutomationWelcomeSeriesID)
	require.ErrorIs(t, err, automations.ErrNotFound)

	_, err = m.Publish(ctx, acme, fixtures.AutomationGlobexID, testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationGlobexID))
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Archive(ctx, acme, fixtures.AutomationGlobexID)
	require.ErrorIs(t, err, automations.ErrNotFound)

	// test writes: the Create under test: it stamps the Workspace of the scope on the new Automation
	created, err := m.Create(ctx, acme, automations.CreateInput{Name: "New", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.ContactCreated}}})
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, created.WorkspaceID)

	page, err := m.List(ctx, globex, pagination.Params{Page: 1, PageSize: 100}, automations.ListFilter{})
	require.NoError(t, err)
	for _, a := range page.Items {
		assert.EqualValues(t, fixtures.GlobexID, a.Automation.WorkspaceID)
	}
}
