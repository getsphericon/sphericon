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
// which fails on a missing member or a malformed value. The download names the contract's one
// media type.
func readSiteExport(t *testing.T, res any) siteapi.ContactExportDocument {
	t.Helper()
	var body io.Reader
	var disposition, contentType string
	switch ok := res.(type) {
	case *siteapi.SiteContactDataExportsCreateOKHeaders:
		body, disposition, contentType = ok.Response, ok.ContentDisposition, ok.ContentType
	case *siteapi.SitePrivacyDataExportsCreateOKHeaders:
		body, disposition, contentType = ok.Response, ok.ContentDisposition, ok.ContentType
	default:
		require.Failf(t, "not a Data export", "got %T", res)
	}
	assert.Contains(t, disposition, "attachment")
	assert.Equal(t, "application/json", contentType)
	raw, err := io.ReadAll(body)
	require.NoError(t, err)
	var doc siteapi.ContactExportDocument
	require.NoError(t, doc.Decode(jx.DecodeBytes(raw)), string(raw))
	require.NoError(t, doc.Validate())
	// The stream writes its own JSON envelope. A typed decoder can silently skip an
	// extra field, including one the export must never disclose (ADR 0021).
	encoded, err := doc.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, string(encoded), string(raw))
	return doc
}

// Exporting Contacts is the Permission contacts:export (ADR 0061): an admin runs a subject-access
// request, a plain member is refused.
func TestSiteContactsExportIsForOwnersAndAdmins(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		ContactID:   testhelper.EID[siteapi.EntityID](800),
	}

	res, err := env.SiteActor(t, fixtures.AdminAliceEmail).SiteContactDataExportsCreate(t.Context(), params)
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

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteContactDataExportsCreate(t.Context(), params)
	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
}

func TestSiteContactsExportByEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := owner.SitePrivacyDataExportsCreate(t.Context(), &siteapi.SitePrivacyRequestInput{Email: fixtures.ContactExportSubjectEmail}, siteapi.SitePrivacyDataExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	doc := readSiteExport(t, res)

	assert.Equal(t, testhelper.EID[siteapi.EntityID](800), doc.Contact.ID)
	assert.Equal(t, fixtures.ContactExportSubjectEmail, doc.Contact.Email.Value)
}

func TestSiteContactsExportStaysInsideTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// A foreign Contact is not found through the caller's own Workspace.
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](900)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// A non-member cannot address the Workspace at all.
	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = outsider.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](800)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
