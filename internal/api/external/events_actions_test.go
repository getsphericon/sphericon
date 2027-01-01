package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The distinct actions are a bounded set of names: one response holds every action of the token's
// Workspace once, in ascending order (ADR 0342), and no other tenant's.
func TestExternalEventActionsListAnswersEveryActionAscendingInOneResponse(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	want, err := scoped.New(env.DB, fixtures.AcmeID).Event().Query().Order(ent.Asc(event.FieldAction)).GroupBy(event.FieldAction).Strings(t.Context())
	require.NoError(t, err)

	list, err := reader.EventActionsList(t.Context())

	require.NoError(t, err)
	actions := lo.Map(list.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	assert.Equal(t, want, actions)
	assert.Contains(t, actions, "page_view")
	assert.Contains(t, actions, "purchase")
	assert.NotContains(t, actions, fixtures.EventGlobexAction, "another tenant's action leaked")
}

// An Erasure removes the Events of the erased Contact, so an action no other Event carries leaves
// the list, which is read from the Events.
func TestExternalAnErasureTakesTheContactsActionsOutOfTheEvents(t *testing.T) {
	env := testhelper.Setup(t)
	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	carrying := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.Action(fixtures.EventExportCustomAction))
	require.NotEmpty(t, carrying.Clone().IDsX(t.Context()))
	params := externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)}

	err := eraser.ContactsDelete(t.Context(), params)

	require.NoError(t, err)
	left := carrying.IDsX(t.Context())
	assert.Empty(t, left)
}
