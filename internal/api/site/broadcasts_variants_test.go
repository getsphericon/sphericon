package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A Broadcast holds at most eight Variants (ADR 0152): a create with nine is a 400 naming
// `variants`, and nothing is stored.
func TestSiteBroadcastsCreateRefusesANinthVariant(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.Name = "Nine variants"
	form.Variants = slices.Repeat(form.Variants, 9)

	_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "variants")
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Nine variants")).IDsX(t.Context())
	assert.Empty(t, stored)
}

// The client sends the Variant's id back with its content (ADR 0152): the edit keeps the Variant, and
// a change of the content alone moves the Broadcast's revision (ADR 0119).
func TestSiteBroadcastsUpdateEditsAVariantUnderItsID(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := storedDraftForm(gofakeit.New(1))
	form.Variants[0].Subject = "Edited subject"

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	ids := lo.Map(updated.Variants, func(v siteapi.SiteEmailBroadcastVariant, _ int) siteapi.EntityID { return v.ID })
	assert.Equal(t, []siteapi.EntityID{form.Variants[0].ID.Value}, ids)
	assert.Equal(t, "Edited subject", updated.Variants[0].Subject)
	assert.Equal(t, siteapi.Revision(2), updated.Revision)
}

// An id the Broadcast has no Variant of is refused: this one is another Broadcast's.
func TestSiteBroadcastsUpdateRefusesAVariantOfAnotherBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Variants[0].ID = siteapi.NewOptEntityID(eid(fixtures.BroadcastScheduledID))

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "variants[0].id")
}

// A create records one entry, with the Broadcast's fields and every column of its Variant that is
// content (ADR 0022): a column added to the Variant is recorded or named here as bookkeeping.
func TestSiteBroadcastsCreateRecordsItsContent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	content := lo.Without(broadcastvariant.Columns,
		broadcastvariant.FieldID, broadcastvariant.FieldCreatedAt, broadcastvariant.FieldUpdatedAt, broadcastvariant.FieldWorkspaceID,
		broadcastvariant.FieldBroadcastID, broadcastvariant.FieldPosition,
		// Set by the pick of a Split test's Winner (ADR 0152), which records its own entry.
		broadcastvariant.FieldWonAt)

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, "broadcast.create", "broadcast.update")
	require.Equal(t, []auditaction.Action{"broadcast.create"}, auditActions(entries))
	assert.Equal(t, string(created.ID), entries[0].TargetID)
	diff := entries[0].Diff
	assert.Empty(t, lo.Without(content, lo.Keys(diff)...), "content the entry leaves out")
	assert.Equal(t, map[string]any{"to": string(form.Name)}, diff[broadcast.FieldName])
	assert.Equal(t, map[string]any{"to": form.Variants[0].Subject.Value}, diff[broadcastvariant.FieldSubject])
}

// One save records one entry (ADR 0022), whether it changes the Broadcast's fields and its content
// or the content alone.
func TestSiteBroadcastsUpdateRecordsOneEntry(t *testing.T) {
	for name, tc := range map[string]struct {
		name   siteapi.Name
		fields []string
	}{
		"the name and the content": {"Renamed", []string{broadcast.FieldName, broadcastvariant.FieldSubject}},
		"the content alone":        {fixtures.BroadcastDraftName, []string{broadcastvariant.FieldSubject}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := storedDraftForm(gofakeit.New(1))
			form.Name = tc.name
			form.Variants[0].Subject = "Edited subject"

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			entries := env.AuditEntries(t, fixtures.AcmeID, "broadcast.update")
			require.Equal(t, []auditaction.Action{"broadcast.update"}, auditActions(entries))
			diff := entries[0].Diff
			assert.ElementsMatch(t, tc.fields, lo.Keys(diff))
			assert.Equal(t, map[string]any{"from": draftSubject, "to": "Edited subject"}, diff[broadcastvariant.FieldSubject])
		})
	}
}
