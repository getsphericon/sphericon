package external_test

import (
	"net/http"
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

// The distinct actions are names, not rows with a creation instant: they page in ascending order,
// by an opaque cursor, and every action is read once.
func TestExternalEventActionsListPagesTheActionsAscendingByCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	ctx := t.Context()

	want, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().Order(ent.Asc(event.FieldAction)).GroupBy(event.FieldAction).Strings(ctx)
	require.NoError(t, err)
	pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.EventActionList, error) {
		return c.EventActionsList(ctx, externalapi.EventActionsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(10)})
	})

	got := lo.Map(lo.Flatten(pages), func(a externalapi.EventActionResource, _ int) string { return a.Action })
	assert.Equal(t, want, got)
	pageActions := lo.Map(pages, func(p []externalapi.EventActionResource, _ int) []string {
		return lo.Map(p, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	})
	assert.Equal(t, lo.Chunk(want, 10), pageActions, "pages of ten")
}

func TestExternalEventActionsListRefusesACursorItDidNotHandOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)

	// Invalid base64, invalid UTF-8 and an embedded NUL, respectively.
	for _, cursor := range []string{"not a cursor!", "__main__", "YQBi"} {
		_, err := c.EventActionsList(t.Context(), externalapi.EventActionsListParams{Cursor: externalapi.NewOptString(cursor)})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	}
}

// An Erasure removes the Events of the erased Contact, so an action no other Event carries leaves
// the list.
func TestExternalEventActionsListDropsAnActionWhoseLastEventWasErased(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	list := func() []string {
		pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.EventActionList, error) {
			return c.EventActionsList(ctx, externalapi.EventActionsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(5)})
		})
		return lo.Map(lo.Flatten(pages), func(a externalapi.EventActionResource, _ int) string { return a.Action })
	}
	require.Contains(t, list(), fixtures.EventExportCustomAction)

	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	err := eraser.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactId: entityIDString(fixtures.ContactExportSubjectID)})
	require.NoError(t, err)

	assert.NotContains(t, list(), fixtures.EventExportCustomAction)
}
