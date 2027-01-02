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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// readExport reads the streamed body to the end and decodes it as the contract's
// ContactExportDocument, so a missing member or a malformed value fails here. It
// also returns the raw body for the checks a typed decode cannot make. The download names the
// contract's one media type.
func readExport(t *testing.T, res any) (doc externalapi.ContactExportDocument, raw []byte, disposition string) {
	t.Helper()
	var body io.Reader
	var contentType string
	switch ok := res.(type) {
	case *externalapi.ContactDataExportsCreateOKHeaders:
		body, disposition, contentType = ok.Response, ok.ContentDisposition, ok.ContentType
	case *externalapi.PrivacyDataExportsCreateOKHeaders:
		body, disposition, contentType = ok.Response, ok.ContentDisposition, ok.ContentType
	default:
		require.Failf(t, "not a Data export", "got %T", res)
	}
	assert.Equal(t, "application/json", contentType)
	raw, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, doc.Decode(jx.DecodeBytes(raw)), string(raw))
	require.NoError(t, doc.Validate())
	// The stream writes its own JSON envelope. A typed decoder can silently skip an
	// extra field, including one the export must never disclose (ADR 0021).
	encoded, err := doc.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, string(encoded), string(raw))
	return doc, raw, disposition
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

	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)})
	require.NoError(t, err)
	doc, _, disposition := readExport(t, res)

	assert.Contains(t, disposition, "attachment")
	assert.Equal(t, fixtures.ContactExportSubjectEmail, doc.Contact.Email.Value)
	assert.Equal(t, "user:export-subject", doc.Contact.SubjectID.Value)
	assert.Equal(t, "Eva", doc.Contact.FirstName.Value)
	customFields := jsonOf(t, doc.Contact.CustomFields.Value)
	assert.JSONEq(t, `{"plan":"pro","seats":4}`, customFields)

	tagNames := lo.Map(doc.Tags, func(tg externalapi.ContactExportTag, _ int) string { return tg.Name })
	assert.ElementsMatch(t, []string{"vip", "newsletter"}, tagNames)
	visitors := lo.Map(doc.Visitors, func(v externalapi.ContactExportVisitor, _ int) string { return v.VisitorID })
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
		return m.Kind + " " + m.ProviderMessageID.Value
	})
	assert.ElementsMatch(t, []string{"transactional <fixture-800@codebasics.dev>", "transactional <fixture-801@codebasics.dev>", "broadcast "}, sends,
		"the transactional sends, one to an address with no Contact link, and the Broadcast recipient's own")
	recipientOf := lo.Map(doc.BroadcastRecipients, func(r externalapi.ContactExportBroadcastRecipient, _ int) int64 { return testhelper.Key(r.BroadcastID) })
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
	// The User a Contact refers to and the time of the answer applied from them are the Instance's own,
	// never shown to a customer's API or export (ADR 0231).
	// The transaction id that a Warehouse feed reads the table by (ADR 0417) is storage bookkeeping.
	// The column of Created via is named `source` (ADR 0425).
	coveredAs(reflect.TypeFor[externalapi.ContactExportContact](), contact.Columns, map[string]string{contact.FieldCreatedVia: "createdVia"},
		"workspace_id", contact.FieldRevision, contact.FieldUserID, contact.FieldUserConsentAppliedAt, contact.FieldWrittenXid,
		// The Workspace's own Connection that a vouched address rests on: the export says how it was verified.
		contact.FieldEmailVerifiedConnectionID)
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
		// The transaction id that the Analytics store reads the table by (ADR 0347) is storage bookkeeping.
		event.FieldWrittenXid,
		// Internal reaction eligibility and cycle protection are not personal attributes.
		event.FieldLinkedOnRecording, event.FieldRuleCaused, event.FieldReactionSuppressed,
		event.FieldMachine, event.FieldCaptured, event.FieldBroadcastID, event.FieldAutomationID,
		event.FieldAutomationVersionID, event.FieldAutomationStepID, event.FieldURL, event.FieldSendLocked, event.FieldEmailRunAt,
		// An anonymized Event has no Contact, so a Contact's export never holds one.
		event.FieldAnonymized)
	// The Automation or the Topic an opt-out names is exported inside its sendingSource, not as a field of its own.
	covered(reflect.TypeFor[externalapi.ContactExportUnsubscribe](), unsubscribe.Columns, "workspace_id", "contact_id", "updated_at",
		unsubscribe.FieldAutomationID, unsubscribe.FieldTopicID)
	covered(reflect.TypeFor[externalapi.ContactExportSuppression](), suppression.Columns, "workspace_id", "contact_id", "updated_at", suppression.FieldOrigin)
	covered(reflect.TypeFor[externalapi.ContactExportConfirmation](), confirmation.Columns, "workspace_id", "contact_id", "updated_at")
	// Observations wait only under an id with no number, which no Contact's export holds.
	covered(reflect.TypeFor[externalapi.ContactExportWhatsappUserID](), whatsappuserkey.Columns, "workspace_id", "contact_id", "updated_at", "waiting")
	covered(reflect.TypeFor[externalapi.ContactExportOutboundMessage](), outboundmessage.Columns,
		"workspace_id", "contact_id", "updated_at", "idempotency_key", "broadcast_recipient_id", "automation_run_id", "automation_version_id", "integration_id", outboundmessage.FieldLinkOrigin,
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
		outboundmessage.FieldHardBouncedAt,
		outboundmessage.FieldWhatsappTemplateName, outboundmessage.FieldWhatsappTemplateLanguage)
	covered(reflect.TypeFor[externalapi.ContactExportBroadcastRecipient](), broadcastrecipient.Columns,
		"workspace_id", "contact_id", "updated_at", "outbound_message_id", "deferred_until", broadcastrecipient.FieldDeferralCause,
		broadcastrecipient.FieldDeferredSince, broadcastrecipient.FieldDueAt,
		// When the send queue may take the Recipient is how it is sent, nothing about the person (ADR 0398).
		broadcastrecipient.FieldQueueAt,
		// Which Variant of a Split test the Recipient is sent, and whether with the test share, is drawn
		// from ids alone (ADR 0152): how it is sent, nothing about the person.
		broadcastrecipient.FieldVariantID, broadcastrecipient.FieldInTest)
}

// No tenant id and no rendered message content reach the document.
func TestExternalContactsExportLeaksNoInternals(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)})
	require.NoError(t, err)
	_, raw, _ := readExport(t, res)

	for _, leaked := range []string{"workspaceId", "workspace_id", `"body"`, `"html"`, "renderedBody"} {
		assert.NotContains(t, string(raw), leaked)
	}
}

func TestExternalContactsExportByEmailMatchesByID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.PrivacyDataExportsCreate(t.Context(), &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress("Export.Subject@Example.com")})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	assert.Equal(t, entityIDString(fixtures.ContactExportSubjectID), doc.Contact.ID)
	actions := lo.Map(doc.Events, func(e externalapi.ContactExportEvent, _ int) string { return e.Action })
	assert.ElementsMatch(t, []string{"export_subject_custom", systemevent.MessageSent, systemevent.EmailConfirmed}, actions)
}

func TestExternalContactsExportEmptyMembersAreArrays(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactBobID)})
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

// Both visits have the same Visitor, now bound to Bob. Only one still has no Contact (ADR 0021).
func TestADataExportLeavesOutTheVisitsOfWhoUsedTheBrowserBefore(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearerFor(t, fixtures.SqExportSourceID, apitokens.ScopeContactsExport)
	c := env.ExternalWithToken(t, token)

	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{
		ContactID: entityIDString(fixtures.ContactSqExportSourceBobID),
	})
	require.NoError(t, err)
	doc, raw, _ := readExport(t, res)

	visits := lo.KeyBy(doc.Events, func(e externalapi.ContactExportEvent) int64 { return testhelper.Key(e.ID) })
	anonymous, ok := visits[fixtures.EventSqExportSourceAnonymousVisitID]
	require.True(t, ok, "the anonymous visit belongs in Bob's export")
	visited := testhelper.JSONValue[string](t, anonymous.Properties.Value["url"])
	assert.Equal(t, "https://shop.example/anonymous", visited)
	assert.NotContains(t, visits, int64(fixtures.EventSqExportSourceAliceVisitID))
	assert.NotContains(t, string(raw), "https://shop.example/before")
}

func TestExternalContactsExportStreamsLargeContacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The fixtures give the Contact more Events than two pages of the keyset reader.
	stored, err := scoped.New(env.DB, fixtures.AcmeID).Event().Query().Where(event.ContactID(fixtures.ContactExportHeavyID)).IDs(ctx)
	require.NoError(t, err)

	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	res, err := c.ContactDataExportsCreate(ctx, externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactExportHeavyID)})
	require.NoError(t, err)

	// The document stays one valid JSON value across the keyset pages and holds
	// every Event of the Contact.
	doc, _, _ := readExport(t, res)
	exported := lo.Map(doc.Events, func(e externalapi.ContactExportEvent, _ int) int64 { return testhelper.Key(e.ID) })
	assert.ElementsMatch(t, stored, exported)
}

// Exporting a Contact is a scope of its own, as on /ui it is a Permission of its own (ADR
// 0061): reading and writing Contacts does not export one.
func TestExternalContactsExportNeedsTheExportScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite).ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, "the API token lacks a scope this operation needs: contacts:export", refused.Detail.Value)
}

func TestExternalContactsExportIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	params := externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactGlobexID)}

	_, err := c.ContactDataExportsCreate(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalPrivacyExportIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)
	form := &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactGlobexEmail)}

	_, err := c.PrivacyDataExportsCreate(t.Context(), form)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// An export through a token is audited as contact.export, naming the Contact (ADR 0022).
func TestExternalContactsExportIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsExport)

	_, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactExportSubjectID)})
	require.NoError(t, err)
	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.ContactExport
	})

	targets := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.ContactExportSubjectID, 10)}, targets)
	assert.Equal(t, contact.Label, entries[0].TargetType)
	assert.Equal(t, events.ActorAPIToken, entries[0].Actor.Kind)
}

// The export of a Contact that took back an erased person's number lists the refusals the hash
// keeps, since they refuse its texts too. Fixtures: the returning Contact and the hashed refusals.
func TestExternalContactsExportOfAContactWithAnErasedNumberListsTheRefusalsItsHashKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactErasedReturnerExportPhone
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ErasedID, apitokens.ScopeContactsExport))

	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactErasedReturnerExportID)})
	require.NoError(t, err)

	doc, _, _ := readExport(t, res)
	stops := lo.Map(doc.Unsubscribes, func(u externalapi.ContactExportUnsubscribe, _ int) string { return u.Channel + ":" + u.Destination })
	exportedSuppressions := lo.Map(doc.Suppressions, func(u externalapi.ContactExportSuppression, _ int) string { return u.Channel + ":" + u.Destination })
	assert.Equal(t, []string{"sms:" + phone.Hash(number)}, stops)
	assert.Equal(t, []string{"sms:" + phone.Hash(number)}, exportedSuppressions)
}
