package site_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// readSiteExport decodes the streamed body as the contract's ContactExportDocument,
// which fails on a missing member or a malformed value.
func readSiteExport(t *testing.T, res siteapi.SiteContactsExportRes) siteapi.ContactExportDocument {
	t.Helper()
	ok, isOK := res.(*siteapi.SiteContactsExportOKApplicationOctetStreamHeaders)
	require.Truef(t, isOK, "got %T", res)
	assert.Contains(t, ok.ContentDisposition, "attachment")
	raw, err := io.ReadAll(ok.Response)
	require.NoError(t, err)
	var doc siteapi.ContactExportDocument
	require.NoError(t, doc.Decode(jx.DecodeBytes(raw)), string(raw))
	require.NoError(t, doc.Validate())
	return doc
}

// Exporting Contacts is the Permission contacts:export (ADR 0061): an admin runs a subject-access
// request, a plain member is refused.
func TestSiteContactsExportIsForOwnersAndAdmins(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](800)),
	}

	res, err := env.SiteActor(t, fixtures.AdminAliceEmail).SiteContactsExport(t.Context(), params)
	require.NoError(t, err)
	doc := readSiteExport(t, res)
	ctx := t.Context()
	wantEvents := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactExportSubjectID)).IDsX(ctx)
	eventIDs := lo.Map(doc.Events, func(e siteapi.ContactExportEvent, _ int) int64 { return testhelper.Key(e.ID) })
	assert.ElementsMatch(t, wantEvents, eventIDs)
	// The Contact's messages and the ones sent to its address with no Contact named, such as a
	// Transactional send.
	wantMessages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Or(
		outboundmessage.ContactID(fixtures.ContactExportSubjectID), outboundmessage.Destination(fixtures.ContactExportSubjectEmail),
	)).IDsX(ctx)
	messageIDs := lo.Map(doc.OutboundMessages, func(m siteapi.ContactExportOutboundMessage, _ int) int64 { return testhelper.Key(m.ID) })
	assert.ElementsMatch(t, wantMessages, messageIDs)
	wantRecipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ContactID(fixtures.ContactExportSubjectID)).IDsX(ctx)
	recipientIDs := lo.Map(doc.BroadcastRecipients, func(r siteapi.ContactExportBroadcastRecipient, _ int) int64 { return testhelper.Key(r.ID) })
	assert.ElementsMatch(t, wantRecipients, recipientIDs)

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteContactsExport(t.Context(), params)
	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, siteapi.ProblemCodePermissionRequired, refused.Code)
}

func TestSiteContactsExportByEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := owner.SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Email:       siteapi.NewOptEmailAddress(fixtures.ContactExportSubjectEmail),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)

	assert.Equal(t, testhelper.EID[siteapi.EntityId](800), doc.Contact.ID)
	assert.Equal(t, fixtures.ContactExportSubjectEmail, doc.Contact.Email.Value)
}

func TestSiteContactsExportStaysInsideTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// A foreign Contact is not found through the caller's own Workspace.
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteContactsExport(ctx, siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](900)),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// A non-member cannot address the Workspace at all.
	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = outsider.SiteContactsExport(ctx, siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](800)),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
