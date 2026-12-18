package external_test

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/visitor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// readExport reads the streamed body to the end and decodes it as the contract's
// ContactExportDocument, so a missing member or a malformed value fails here. It
// also returns the raw body for the checks a typed decode cannot make.
func readExport(t *testing.T, res externalapi.ContactExportsCreateRes) (doc externalapi.ContactExportDocument, raw []byte, contentType string) {
	t.Helper()
	ok, isOK := res.(*externalapi.ContactExportsCreateOKApplicationOctetStreamHeaders)
	require.Truef(t, isOK, "got %T", res)
	raw, err := io.ReadAll(ok.Response)
	require.NoError(t, err)
	require.NoError(t, doc.Decode(jx.DecodeBytes(raw)), string(raw))
	require.NoError(t, doc.Validate())
	return doc, raw, ok.ContentDisposition
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// camel turns a snake_case column name into the contract's camelCase key.
func camel(column string) string {
	parts := strings.Split(column, "_")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

func TestExternalContactsExportByIDReturnsTheFullBundle(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportSubjectID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, disposition := readExport(t, res)

	assert.Contains(t, disposition, "attachment")
	assert.Equal(t, fixtures.ContactExportSubjectEmail, doc.Contact.Email.Value)
	assert.Equal(t, "user:export-subject", doc.Contact.SubjectId.Value)
	assert.Equal(t, "Eva", doc.Contact.FirstName.Value)
	customFields := jsonOf(t, doc.Contact.CustomFields.Value)
	assert.JSONEq(t, `{"plan":"pro","seats":4}`, customFields)

	tagNames := lo.Map(doc.Tags, func(tg externalapi.ContactExportTag, _ int) string { return tg.Name })
	assert.ElementsMatch(t, []string{"vip", "newsletter"}, tagNames)
	visitors := lo.Map(doc.Visitors, func(v externalapi.ContactExportVisitor, _ int) string { return v.VisitorId })
	assert.ElementsMatch(t, []string{"vis-export-laptop", "vis-export-phone"}, visitors)

	actions := lo.Map(doc.Events, func(e externalapi.ContactExportEvent, _ int) string { return e.Action })
	assert.ElementsMatch(t, []string{"export_subject_custom", systemevent.MessageSent, systemevent.EmailConfirmed}, actions)

	unsubscribed := lo.Map(doc.Unsubscribes, func(u externalapi.ContactExportUnsubscribe, _ int) string {
		return u.Destination + " " + string(u.SendingSource.Kind)
	})
	assert.Equal(t, []string{fixtures.ContactExportSubjectEmail + " broadcasts"}, unsubscribed)
	suppressed := lo.Map(doc.Suppressions, func(s externalapi.ContactExportSuppression, _ int) string { return s.Destination + " " + s.Reason })
	assert.Equal(t, []string{fixtures.ContactExportSubjectEmail + " manual"}, suppressed)
	confirmed := lo.Map(doc.Confirmations, func(c externalapi.ContactExportConfirmation, _ int) string { return c.Destination + " " + c.Provenance })
	assert.Equal(t, []string{fixtures.ContactExportSubjectEmail + " double_opt_in"}, confirmed)
	sends := lo.Map(doc.OutboundMessages, func(m externalapi.ContactExportOutboundMessage, _ int) string {
		return m.Kind + " " + m.ProviderMessageId.Value
	})
	assert.ElementsMatch(t, []string{"transactional <fixture-800@codebasics.dev>", "transactional <fixture-801@codebasics.dev>", "broadcast "}, sends,
		"the transactional sends, one to an address with no Contact link, and the Broadcast recipient's own")
	recipientOf := lo.Map(doc.BroadcastRecipients, func(r externalapi.ContactExportBroadcastRecipient, _ int) int64 { return testhelper.Key(r.BroadcastId) })
	assert.Equal(t, []int64{fixtures.BroadcastSentID}, recipientOf)
}

// The document is the contract's typed projection, not the stored rows. Goverter
// guarantees every DTO field has a source; it cannot notice a stored column that
// has no DTO field, which for an Art. 15 export would be silently withheld data. So
// every column of each exported entity is either a field of its DTO or named here as
// deliberately left out: the tenant id (every row is the caller's), the contact
// back-reference (the document is that contact), internal links and keys, the Instance origin of a message (a setting, not the subject's data),
// updated_at on rows that are written once, and an Event's typed copies of keys its exported
// properties already carry.
func TestExternalContactsExportMembersCoverEveryStoredColumn(t *testing.T) {
	// renamed names the DTO key of a column the export shows in its own words.
	coveredAs := func(dto reflect.Type, columns []string, renamed map[string]string, left ...string) {
		t.Helper()
		keys := lo.Map(reflect.VisibleFields(dto), func(f reflect.StructField, _ int) string {
			return strings.Split(f.Tag.Get("json"), ",")[0]
		})
		want := lo.Map(lo.Without(columns, left...), func(col string, _ int) string {
			if key, ok := renamed[col]; ok {
				return key
			}
			return camel(col)
		})
		assert.ElementsMatch(t, want, keys, dto.Name())
	}
	covered := func(dto reflect.Type, columns []string, left ...string) {
		t.Helper()
		coveredAs(dto, columns, nil, left...)
	}
	// The revision counts the row's writes for editors (ADR 0119).
	// The User an Internal Contact refers to is the Instance's own, never shown to a customer's API
	// or export (ADR 0231).
	covered(reflect.TypeFor[externalapi.ContactExportContact](), contact.Columns, "workspace_id", contact.FieldRevision, contact.FieldUserID)
	// The name's key is the name lower-cased (tagname): the name itself is exported.
	covered(reflect.TypeFor[externalapi.ContactExportTag](), tag.Columns, "workspace_id", "updated_at", tag.FieldNameKey)
	// The Event source a Visitor belongs to is shown as its namespace: tracker, segment or rudderstack.
	coveredAs(reflect.TypeFor[externalapi.ContactExportVisitor](), visitor.Columns, map[string]string{visitor.FieldEventSourceID: "namespace"},
		"workspace_id", "contact_id", "updated_at")
	// Whether an Agent connection without mcp:send wrote the Event (ADR 0132) says what the Event may start,
	// nothing about the person. email_run_at orders suppression evidence by the linked send time
	// (exported on the Outbound message), or the Event's own occurred_at (ADR 0186).
	// Whether the Complaint rate counts the Event (ADR 0232) is the Workspace's reputation accounting,
	// nothing about the person.
	// The Event source of its Visitor is shown as the visitor's namespace, as on the Visitor.
	coveredAs(reflect.TypeFor[externalapi.ContactExportEvent](), event.Columns, map[string]string{event.FieldEventSourceID: "visitorNamespace"},
		"workspace_id", "contact_id", "updated_at",
		// The input identifies the Workspace's delivery route. Visitor identity belongs to the platform.
		event.FieldEventSourceInputID, event.FieldEmailInComplaintRate,
		// Internal reaction eligibility and cycle protection are not personal attributes.
		event.FieldAutomationChain, event.FieldLinkedOnRecording, event.FieldRuleCaused, event.FieldReactionSuppressed,
		event.FieldMachine, event.FieldCaptured, event.FieldBroadcastID, event.FieldAutomationID,
		event.FieldAutomationVersionID, event.FieldAutomationStepID, event.FieldURL, event.FieldSendLocked, event.FieldEmailRunAt,
		// An anonymized Event has no Contact, so a Contact's export never holds one.
		event.FieldAnonymized)
	// The Automation or the Topic an opt-out names is exported inside its sendingSource, not as a field of its own.
	covered(reflect.TypeFor[externalapi.ContactExportUnsubscribe](), unsubscribe.Columns, "workspace_id", "contact_id", "updated_at",
		unsubscribe.FieldAutomationID, unsubscribe.FieldTopicID)
	covered(reflect.TypeFor[externalapi.ContactExportSuppression](), suppression.Columns, "workspace_id", "contact_id", "updated_at", suppression.FieldOrigin)
	covered(reflect.TypeFor[externalapi.ContactExportConfirmation](), confirmation.Columns, "workspace_id", "contact_id", "updated_at")
	covered(reflect.TypeFor[externalapi.ContactExportOutboundMessage](), outboundmessage.Columns,
		"workspace_id", "contact_id", "updated_at", "idempotency_key", "broadcast_recipient_id", "automation_run_id", "automation_version_id", "integration_id", "app_origin",
		// The Topic a message was sent for is exported inside its sendingSource, as the Automation is.
		outboundmessage.FieldTopicID,
		// The sending account and its management mode describe the Workspace route.
		outboundmessage.FieldAcceptedConnectionID, outboundmessage.FieldAcceptedConnectionManaged,
		// The rendered subject (#899) is kept for the feeds only: #899 leaves the export as it was.
		outboundmessage.FieldSubject,
		// Since when and why a send waited (ADR 0178) is the pace of the Workspace's sending, nothing
		// about the person, as a recipient's deferral is; so is how the Sending window judged it (ADR
		// 0134), which the number already exported decides.
		outboundmessage.FieldDeferredSince, outboundmessage.FieldDeferralCause, outboundmessage.FieldWindowZones,
		// The number of the Automation version that sent the message (ADR 0191) keys its Step's
		// figures, as the version's id does: the Workspace's own Automation, nothing about the person.
		outboundmessage.FieldAutomationVersionNumber,
		// The attempt number and the lease end of a claim (ADR 0245) are the send's machinery.
		outboundmessage.FieldAttempt, outboundmessage.FieldLeaseEndsAt,
		// When a send was handed to the provider (ADR 0245) is the send's machinery, as the claim is.
		outboundmessage.FieldHandedOverAt,
		// The earliest hard bounce (ADR 0269) is what a Broadcast's check reads to hold itself; the bounce
		// itself, whatever its kind, is exported as bouncedAt.
		outboundmessage.FieldHardBouncedAt)
	covered(reflect.TypeFor[externalapi.ContactExportBroadcastRecipient](), broadcastrecipient.Columns,
		"workspace_id", "contact_id", "updated_at", "outbound_message_id", "deferred_until", broadcastrecipient.FieldDeferralCause,
		broadcastrecipient.FieldDeferredSince, broadcastrecipient.FieldDueAt)
}

// No tenant id and no rendered message content reach the document.
func TestExternalContactsExportLeaksNoInternals(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportSubjectID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	_, raw, _ := readExport(t, res)

	for _, leaked := range []string{"workspaceId", "workspace_id", `"body"`, `"html"`, "renderedBody"} {
		assert.NotContains(t, string(raw), leaked)
	}
}

func TestExternalContactsExportByEmailMatchesByID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		Email: externalapi.NewOptEmailAddress("Export.Subject@Example.com"),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	assert.Equal(t, entityIDString(fixtures.ContactExportSubjectID), doc.Contact.ID)
	actions := lo.Map(doc.Events, func(e externalapi.ContactExportEvent, _ int) string { return e.Action })
	assert.ElementsMatch(t, []string{"export_subject_custom", systemevent.MessageSent, systemevent.EmailConfirmed}, actions)
}

func TestExternalContactsExportEmptyMembersAreArrays(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactBobID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, raw, _ := readExport(t, res)
	assert.Empty(t, doc.Visitors)
	assert.Empty(t, doc.Tags)
	assert.Contains(t, string(raw), `"visitors":[]`, "an empty member is an array, never null")
	assert.Contains(t, string(raw), `"tags":[]`)
	unsubscribed := lo.Map(doc.Unsubscribes, func(u externalapi.ContactExportUnsubscribe, _ int) string {
		return u.Destination + " " + string(u.SendingSource.Kind)
	})
	assert.Equal(t, []string{fixtures.ContactBobEmail + " broadcasts"}, unsubscribed, "bob's broadcasts opt-out belongs to his Destination")
}

func TestExternalContactsExportStreamsLargeContacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The fixtures give the Contact more Events than two pages of the keyset reader.
	stored, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().Where(event.ContactID(fixtures.ContactExportHeavyID)).IDs(ctx)
	require.NoError(t, err)

	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	res, err := c.ContactExportsCreate(ctx, &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportHeavyID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)

	// The document stays one valid JSON value across the keyset pages and holds
	// every Event of the Contact.
	doc, _, _ := readExport(t, res)
	exported := lo.Map(doc.Events, func(e externalapi.ContactExportEvent, _ int) int64 { return testhelper.Key(e.ID) })
	assert.ElementsMatch(t, stored, exported)
}

// Exporting a Contact is a scope of its own, as on /site it is a Permission of its own (ADR
// 0061): reading and writing Contacts does not export one.
func TestExternalContactsExportNeedsTheExportScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite).ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportSubjectID)),
	}, externalapi.ContactExportsCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, "the API token lacks a scope this operation needs: contacts:export", refused.Detail.Value)
}

func TestExternalContactsExportIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	ctx := t.Context()

	_, err := c.ContactExportsCreate(ctx, &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactGlobexID)),
	}, externalapi.ContactExportsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.ContactExportsCreate(ctx, &externalapi.ContactExportInput{
		Email: externalapi.NewOptEmailAddress(fixtures.ContactGlobexEmail),
	}, externalapi.ContactExportsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalContactsExportNeedsExactlyOneIdentifier(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	ctx := t.Context()

	_, err := c.ContactExportsCreate(ctx, &externalapi.ContactExportInput{}, externalapi.ContactExportsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.ContactExportsCreate(ctx, &externalapi.ContactExportInput{
		ID:    externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportSubjectID)),
		Email: externalapi.NewOptEmailAddress(fixtures.ContactExportSubjectEmail),
	}, externalapi.ContactExportsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// An export through a token is audited as contact.export, naming the Contact (ADR 0022).
func TestExternalContactsExportIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	_, err := c.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactExportSubjectID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == events.ActionContactExport
	})

	targets := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.ContactExportSubjectID, 10)}, targets)
	assert.Equal(t, contact.Label, entries[0].TargetType)
	assert.Equal(t, events.ActorAPIToken, entries[0].Actor.Kind)
}
