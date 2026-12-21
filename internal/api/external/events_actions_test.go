package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The distinct actions are a bounded set of names: one response holds every action once, in
// ascending order (ADR 0342).
func TestExternalEventActionsListAnswersEveryActionAscendingInOneResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	ctx := t.Context()

	want, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().Order(ent.Asc(event.FieldAction)).GroupBy(event.FieldAction).Strings(ctx)
	require.NoError(t, err)
	list, err := c.EventActionsList(ctx)
	require.NoError(t, err)

	assert.Equal(t, want, lo.Map(list.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action }))
}

// An Erasure removes the Events of the erased Contact, so an action no other Event carries leaves
// the list.
func TestExternalEventActionsListDropsAnActionWhoseLastEventWasErased(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	list := func() []string {
		l, err := c.EventActionsList(ctx)
		require.NoError(t, err)
		return lo.Map(l.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	}
	require.Contains(t, list(), fixtures.EventExportCustomAction)

	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	err := eraser.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)})
	require.NoError(t, err)

	assert.NotContains(t, list(), fixtures.EventExportCustomAction)
}
