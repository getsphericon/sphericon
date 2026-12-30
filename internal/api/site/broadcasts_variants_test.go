package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A Broadcast holds at most eight Variants (ADR 0152): a create with nine is a 400 naming
// `variants`, and nothing is stored.
func TestSiteBroadcastRefusesANinthVariant(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		variants := body["variants"].([]any)
		body["variants"] = slices.Repeat(variants, 9)
	})))

	_, err := c.SiteSMSBroadcastsCreate(ctx, &siteapi.SiteCreateSMSBroadcastInput{Name: "Nine variants", Variants: testhelper.SiteSMSVariants("Hi")},
		siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	stored, existsErr := env.DB.Scoped(fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Nine variants")).Exist(ctx)

	require.NoError(t, existsErr)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants")
	assert.False(t, stored, "a refused create stores nothing")
}

// The client sends the Variant's id back with its content (ADR 0152): the edit keeps the Variant and
// moves the Broadcast's revision, a save that changes nothing keeps the revision, and an id the
// Broadcast does not have is refused.
func TestSiteBroadcastVariantIsEditedUnderItsID(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail)
	id := int64(fixtures.BroadcastDraftID)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)}
	read := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, nil)

	// test writes: a first save settles what a fixture row was not written through the API with
	_, err := c.SiteEmailBroadcastsUpdate(ctx, read, params)
	require.NoError(t, err)
	before := env.BroadcastRevision(ctx, t, id)
	// test writes: a save that changes nothing
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, nil), params)
	require.NoError(t, err)
	unchanged := env.BroadcastRevision(ctx, t, id)
	// test writes: the subject of the Variant
	saved, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Subject = "Edited subject"
	}), params)
	require.NoError(t, err)
	edited := env.BroadcastRevision(ctx, t, id)
	// test writes: refused
	_, unknown := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].ID = siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID))
	}), params)

	ids := lo.Map(saved.Variants, func(v siteapi.SiteEmailBroadcastVariant, _ int) siteapi.EntityID { return v.ID })
	require.Equal(t, []siteapi.EntityID{read.Variants[0].ID.Value}, ids)
	assert.Equal(t, "Edited subject", saved.Variants[0].Subject)
	assert.Equal(t, before, unchanged, "a save that changes nothing writes nothing")
	assert.Greater(t, edited, unchanged, "a change of the content moves the revision")
	refused := testhelper.SiteRefusal(t, unknown, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants[0].id")
}

// A create records one entry, with the Broadcast's fields and every column of its Variant that is
// content (ADR 0022): a column added to the Variant is recorded or named here as bookkeeping.
func TestSiteBroadcastCreateRecordsItsContent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail)
	bookkeeping := []string{
		broadcastvariant.FieldID, broadcastvariant.FieldCreatedAt, broadcastvariant.FieldUpdatedAt, broadcastvariant.FieldWorkspaceID,
		broadcastvariant.FieldBroadcastID, broadcastvariant.FieldPosition,
		// Set by the pick of a Split test's Winner (ADR 0152), which records its own entry.
		broadcastvariant.FieldWonAt,
	}

	// test writes: an SMS draft
	created, err := c.SiteSMSBroadcastsCreate(ctx, &siteapi.SiteCreateSMSBroadcastInput{Name: "Audited", Variants: testhelper.SiteSMSVariants("Hi")},
		siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	entries := env.AuditEntries(t, fixtures.AcmeID, "broadcast.create", "broadcast.update")
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"broadcast.create"}, actions)
	require.Equal(t, string(created.ID), entries[0].TargetID)
	diff := entries[0].Diff
	assert.Subset(t, lo.Keys(diff), lo.Without(broadcastvariant.Columns, bookkeeping...))
	assert.Equal(t, map[string]any{"to": "Hi"}, diff[broadcastvariant.FieldText])
	assert.Equal(t, map[string]any{"to": "Audited"}, diff[broadcast.FieldName])
}

// One save records one entry (ADR 0022), whether it changes the Broadcast's fields and its content
// or the content alone.
func TestSiteBroadcastSaveRecordsOneEntry(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail)
	id := int64(fixtures.BroadcastDraftID)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)}

	// test writes: a first save settles what a fixture row was not written through the API with
	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, nil), params)
	require.NoError(t, err)
	settled := len(env.AuditEntries(t, fixtures.AcmeID, "broadcast.update"))
	// test writes: the name and the subject
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Renamed"
		in.Variants[0].Subject = "First subject"
	}), params)
	require.NoError(t, err)
	// test writes: the subject alone
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Subject = "Second subject"
	}), params)
	require.NoError(t, err)

	entries := env.AuditEntries(t, fixtures.AcmeID, "broadcast.update")[settled:]
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"broadcast.update", "broadcast.update"}, actions)
	fields := lo.Map(entries, func(e *events.AuditEntry, _ int) []string { return lo.Keys(e.Diff) })
	assert.ElementsMatch(t, []string{broadcast.FieldName, broadcastvariant.FieldSubject}, fields[0])
	assert.ElementsMatch(t, []string{broadcastvariant.FieldSubject}, fields[1])
	assert.Equal(t, map[string]any{"from": "First subject", "to": "Second subject"}, entries[1].Diff[broadcastvariant.FieldSubject])
}
