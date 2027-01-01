package site_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
)

// acmeExport is the CSV export of every Acme Contact with every column.
func acmeExport(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return exportOf(t, env, fixtures.AcmeID)
}

// exportOf is the CSV export of every Contact of the Workspace with every column.
func exportOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) string {
	t.Helper()
	const session = "the exporting session"
	exports := testhelper.Module[*contactsexport.Module](env)
	workspace := scoped.New(env.DB, workspaceID)
	// test writes: a sequence under test: the export is what the import of it must read back
	link, err := exports.Link(t.Context(), workspace, contactsexport.LinkInput{
		Session: session, Columns: lo.Map(siteapi.ContactCsvColumn("").AllValues(), func(c siteapi.ContactCsvColumn, _ int) contactsexport.Column { return contactsexport.Column(c) }),
	})
	require.NoError(t, err)
	// test writes: a sequence under test: opening the one-time link is what makes the export
	file, err := exports.Open(t.Context(), workspace, contactsexport.OpenInput{Token: link.Token, Session: session})
	require.NoError(t, err)
	var csvFile strings.Builder
	for chunk, err := range file.Chunks {
		require.NoError(t, err)
		csvFile.Write(chunk)
	}
	return csvFile.String()
}

// withConsentEvidence gives wording and brand as the evidence of each consent column, as the Member
// fills in what a proposal leaves blank.
func withConsentEvidence(in *contactimports.MappingInput) {
	for _, column := range in.Mapping.Columns {
		if column.Kind == csvimport.KindConsent {
			column.Fact.Evidence.Wording = csvimport.EvidencePart{Text: "Sign me up for the newsletter"}
			column.Fact.Evidence.Brand = csvimport.EvidencePart{Text: "Globex"}
		}
	}
}

// An export holds how each Confirmation was collected, which a proposal reads as the consent's
// source, but not the wording the person was shown nor the brand they agreed to hear from: the
// proposal leaves both blank.
func TestSiteContactImportsCreateProposesAnExportsConsentWithoutTheEvidenceItLacks(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader(acmeExport(t, env))}

	imp, err := jane.SiteContactImportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	at := slices.Index(imp.Header, "email.confirmation")
	require.GreaterOrEqual(t, at, 0)
	evidence := imp.Mapping.Columns[at].OneOf.ContactImportConsentColumn.Evidence
	assert.Empty(t, evidence.Wording, "no wording is made up")
	assert.Empty(t, evidence.Brand, "no brand is made up")
	assert.Equal(t, siteapi.NewNilInt32(narrow.Int32(at)), evidence.SourceColumn, "the provenance is the source")
}

// The proposal of an export is not saved until the Member gives the consent's evidence it lacks.
func TestSiteContactImportsSaveMappingRefusesAnExportsConsentWithoutItsEvidence(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	imp := uploadedImport(t, env, fixtures.GlobexOwnerMembershipID, "email,email.confirmation\nann@example.com,double_opt_in\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.GlobexID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn(), consentColumn(siteapi.ContactImportConsentEvidenceInput{
		WordingColumn: siteapi.NilInt32{Null: true}, SourceColumn: siteapi.NewNilInt32(1), BrandColumn: siteapi.NilInt32{Null: true},
	}))

	_, err := jane.SiteContactImportsSaveMapping(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "columns[1].evidence.wording")
}

// globexStates are the Channel states of Globex's Contacts, by the Contact's email, else phone.
func globexStates(t *testing.T, env *testhelper.TestEnv) (byKey map[string]*ent.Contact, statesByKey map[string]eligibility.ContactStates) {
	t.Helper()
	globex := scoped.New(env.DB, fixtures.GlobexID)
	contacts, err := globex.Contact().Query().WithTags().All(t.Context())
	require.NoError(t, err)
	states, err := eligibility.New().ChannelStates(t.Context(), globex, contacts)
	require.NoError(t, err)
	key := func(c *ent.Contact) string {
		return lo.CoalesceOrEmpty(lo.FromPtr(c.Email).String(), lo.FromPtr(c.Phone))
	}
	byKey = lo.SliceToMap(contacts, func(c *ent.Contact) (string, *ent.Contact) { return key(c), c })
	statesByKey = lo.SliceToMap(contacts, func(c *ent.Contact) (string, eligibility.ContactStates) { return key(c), states[c.ID] })
	return byKey, statesByKey
}

// A Workspace's export imports into another Workspace as it is (ADR 0138): the mapping the app
// proposes from the export's headers saves and runs unchanged, and brings the Contacts with their
// keys, attributes, Tags and Custom fields (created in their types), the opt-outs of everything and
// of broadcasts (on SMS, where a person stops everything, as one of everything), each
// Suppression as a manual one and each Confirmation as an imported one; an opt-out of a single
// Automation comes back as nothing.
func TestSiteContactImportsRunImportsAnotherWorkspacesExportAsItIs(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	imp := readyImport(t, env, fixtures.GlobexOwnerMembershipID, acmeExport(t, env), withConsentEvidence)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.GlobexID), ImportID: eid(imp.Import.ID)}

	_, err := jane.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	require.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	contacts, states := globexStates(t, env)
	types := fieldTypes(t, env, fixtures.GlobexID)
	assert.Equal(t, customfieldtype.String, types["plan"])
	assert.Equal(t, customfieldtype.Number, types["courses_completed"])
	assert.Equal(t, customfieldtype.Bool, types["is_trial"])
	alice := contacts[fixtures.ContactAliceEmail]
	require.NotNil(t, alice)
	assert.Equal(t, createdvia.Import, alice.CreatedVia)
	assert.Equal(t, "Smith", lo.FromPtr(alice.LastName))
	assert.Subset(t, lo.Map(alice.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name }), []string{"vip", "newsletter"})
	subject := contacts["export.subject@example.com"]
	require.NotNil(t, subject)
	assert.Equal(t, "+14155550800", lo.FromPtr(subject.Phone), "the export's phone reads back")
	assert.Equal(t, "user:export-subject", lo.FromPtr(subject.SubjectID))
	assert.Equal(t, "Europe/Berlin", lo.FromPtr(subject.TimeZone))
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, scopes(states["scarlett.sql@codebasics.dev"][channels.Email]))
	bob := states[fixtures.ContactBobEmail][channels.Email]
	require.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, scopes(bob))
	assert.WithinDuration(t, time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), bob.OptOuts[0].At, 0)
	assert.Empty(t, scopes(states["leo.devops@codebasics.dev"][channels.Email]), "an opt-out of one Automation means nothing in another Workspace")
	assert.Equal(t, eligibility.StateSuppressed, states[fixtures.ContactBouncedEmail][channels.Email].State)
	require.NotNil(t, states[fixtures.ContactBouncedEmail][channels.Email].Suppression)
	assert.Equal(t, suppressionfact.Manual, states[fixtures.ContactBouncedEmail][channels.Email].Suppression.Reason)
	require.NotNil(t, states["liam.python@codebasics.dev"][channels.Email].Confirmation)
	liam := states["liam.python@codebasics.dev"][channels.Email].Confirmation
	assert.Equal(t, provenance.ImportedConfirmation, liam.Provenance)
	assert.WithinDuration(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), liam.At, 0)
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, scopes(states["+13125557505"][channels.SMS]))
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, scopes(states["+13125557504"][channels.SMS]), "on SMS an opt-out of broadcasts comes back as one of everything")
}

// fieldTypes are the types of the Workspace's Custom fields, by key.
func fieldTypes(t *testing.T, env *testhelper.TestEnv, workspaceID int64) map[string]customfieldtype.Type {
	t.Helper()
	fields := scoped.New(env.DB, workspaceID).CustomField().Query().AllX(t.Context())
	return lo.SliceToMap(fields, func(f *ent.CustomField) (string, customfieldtype.Type) { return f.Key, f.Type })
}

// proposedKinds are the kinds of the columns an upload's proposal maps, by the file's header.
func proposedKinds(t *testing.T, imp *siteapi.SiteContactImport) map[string]csvimport.Kind {
	t.Helper()
	return lo.SliceToMap(lo.Range(len(imp.Header)), func(i int) (string, csvimport.Kind) {
		raw, err := imp.Mapping.Columns[i].MarshalJSON()
		require.NoError(t, err)
		var col struct {
			Kind csvimport.Kind `json:"kind"`
		}
		require.NoError(t, json.Unmarshal(raw, &col))
		return imp.Header[i], col.Kind
	})
}

// Every header an export writes is proposed as what it means, or deliberately ignored: the
// Contact's Created via, timestamps and Sources and each Channel's state are the exporting Workspace's own, and
// Telegram has no Confirmation an import records.
func TestSiteContactImportsCreateProposesEveryHeaderOfAnExport(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader(acmeExport(t, env))}

	imp, err := jane.SiteContactImportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	kinds := proposedKinds(t, imp)
	assert.Equal(t, map[string]csvimport.Kind{
		string(siteapi.ContactCsvColumnSubjectID): csvimport.KindKey, string(siteapi.ContactCsvColumnEmail): csvimport.KindKey, "emailVerified": csvimport.KindEmailVerified, string(siteapi.ContactCsvColumnPhone): csvimport.KindKey,
		string(siteapi.ContactCsvColumnFirstName): csvimport.KindAttribute, string(siteapi.ContactCsvColumnLastName): csvimport.KindAttribute, string(siteapi.ContactCsvColumnTimeZone): csvimport.KindAttribute, string(siteapi.ContactCsvColumnCountry): csvimport.KindAttribute,
		string(siteapi.ContactCsvColumnLocale): csvimport.KindAttribute, string(siteapi.ContactCsvColumnBirthday): csvimport.KindAttribute, string(siteapi.ContactCsvColumnCity): csvimport.KindAttribute, string(siteapi.ContactCsvColumnAvatar): csvimport.KindAttribute,
		string(siteapi.ContactCsvColumnCreatedVia): csvimport.KindIgnore, string(siteapi.ContactCsvColumnCreatedAt): csvimport.KindIgnore, string(siteapi.ContactCsvColumnUpdatedAt): csvimport.KindIgnore,
		"customFields.courses_completed": csvimport.KindNewCustomField, "customFields.is_trial": csvimport.KindNewCustomField,
		"customFields.plan": csvimport.KindNewCustomField, "customFields.renewal_on": csvimport.KindNewCustomField,
		"customFields.signup_source": csvimport.KindNewCustomField, "customFields.trial_ends_at": csvimport.KindNewCustomField,
		string(siteapi.ContactCsvColumnTags): csvimport.KindTags,
		"email.state":                        csvimport.KindIgnore, "email.optedOutScopes": csvimport.KindRefusal, "email.optedOutAt": csvimport.KindTime,
		"email.suppressionReason": csvimport.KindRefusal, "email.confirmation": csvimport.KindConsent, "email.confirmedAt": csvimport.KindTime,
		"sms.state": csvimport.KindIgnore, "sms.optedOutScopes": csvimport.KindRefusal, "sms.optedOutAt": csvimport.KindTime,
		"sms.suppressionReason": csvimport.KindRefusal, "sms.confirmation": csvimport.KindConsent, "sms.confirmedAt": csvimport.KindTime,
		"telegram.state": csvimport.KindIgnore, "telegram.optedOutScopes": csvimport.KindRefusal, "telegram.optedOutAt": csvimport.KindTime,
		"telegram.suppressionReason": csvimport.KindRefusal, "telegram.confirmation": csvimport.KindIgnore, "telegram.confirmedAt": csvimport.KindIgnore,
		"whatsapp.state": csvimport.KindIgnore, "whatsapp.optedOutScopes": csvimport.KindRefusal, "whatsapp.optedOutAt": csvimport.KindTime,
		"whatsapp.suppressionReason": csvimport.KindRefusal, "whatsapp.confirmation": csvimport.KindConsent, "whatsapp.confirmedAt": csvimport.KindTime,
	}, lo.OmitBy(kinds, func(header string, _ csvimport.Kind) bool { return strings.Contains(header, "Source.") }))
	ofSources := lo.PickBy(kinds, func(header string, _ csvimport.Kind) bool { return strings.Contains(header, "Source.") })
	assert.Contains(t, ofSources, "firstSource.kind")
	assert.Equal(t, []csvimport.Kind{csvimport.KindIgnore}, lo.Uniq(lo.Values(ofSources)))
}

// A Custom field header of an export maps to the Workspace's own field of its key.
func TestSiteContactImportsCreateMapsAnExportsFieldToTheWorkspacesOwn(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader("email,customFields.courses_completed,customFields.score\nann.moved@example.com,'-3,4\n")}

	imp, err := john.SiteContactImportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	kinds := proposedKinds(t, imp)
	assert.Equal(t, map[string]csvimport.Kind{
		"email": csvimport.KindKey, "customFields.courses_completed": csvimport.KindCustomField, "customFields.score": csvimport.KindNewCustomField,
	}, kinds)
}

// A cell the export guarded with an apostrophe reads back as it was written, while an apostrophe a cell
// begins with otherwise is the cell's own. A new field is typed as its cells read once read back.
func TestSiteContactImportsRunReadsAnExportsGuardedCellsBackAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,customFields.courses_completed,customFields.signup_source,customFields.score\n"+
		"ann.moved@example.com,'-3,'hello,'-1.5\nbob.moved@example.com,2,'=x,4\n")
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	types := fieldTypes(t, env, fixtures.AcmeID)
	assert.Equal(t, customfieldtype.Number, types["score"])
	ann := contactByEmail(t, env, "ann.moved@example.com")
	assert.Equal(t, map[string]any{"courses_completed": json.Number("-3"), "signup_source": "'hello", "score": json.Number("-1.5")}, map[string]any(ann.CustomFields))
	bob := contactByEmail(t, env, "bob.moved@example.com")
	assert.Equal(t, "=x", bob.CustomFields["signup_source"])
}

// A new field's column whose cells read as numbers only once their leading zero or plus sign is
// lost (a postal code, a dialling code) is proposed as text and keeps them; a column of numbers that
// mean numbers is proposed as a number.
func TestSiteContactImportsRunKeepsAnExportsCodesAsText(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,customFields.zip,customFields.dialling,customFields.score\n"+
		"ann.moved@example.com,02134,'+44,0\nbob.moved@example.com,10001,'+1,-0.5\n")
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	types := fieldTypes(t, env, fixtures.AcmeID)
	assert.Equal(t, customfieldtype.String, types["zip"])
	assert.Equal(t, customfieldtype.String, types["dialling"])
	assert.Equal(t, customfieldtype.Number, types["score"])
	ann := contactByEmail(t, env, "ann.moved@example.com")
	assert.Equal(t, map[string]any{"zip": "02134", "dialling": "+44", "score": json.Number("0")}, map[string]any(ann.CustomFields))
}

// The date columns of an export save unchanged: a blank one is proposed in the format the export
// writes (ISO for the birthday, RFC 3339 for a datetime field), and a datetime field's column, which
// holds a date alone or a date and time as each was written, reads both in RFC 3339; a new field of
// such values is a datetime field.
func TestSiteContactImportsRunReadsAnExportsDateColumnsUnchanged(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,birthday,customFields.renewal_on,customFields.trial_ends_at,customFields.seen_at,customFields.met_on\n"+
		"ann.moved@example.com,,,2026-03-01T10:00:00Z,2026-02-01T09:30:00Z,2026-01-05\n"+
		"bob.moved@example.com,,,2026-04-01,2026-02-02,\n")
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 0, done.ReportRows, "no value is dropped")
	types := fieldTypes(t, env, fixtures.AcmeID)
	assert.Equal(t, customfieldtype.Datetime, types["seen_at"])
	assert.Equal(t, customfieldtype.Datetime, types["met_on"])
	ann := contactByEmail(t, env, "ann.moved@example.com")
	assert.Equal(t, "2026-03-01T10:00:00Z", ann.CustomFields["trial_ends_at"])
	assert.Equal(t, "2026-01-05", ann.CustomFields["met_on"])
	bob := contactByEmail(t, env, "bob.moved@example.com")
	assert.Equal(t, "2026-04-01", bob.CustomFields["trial_ends_at"])
	assert.Equal(t, "2026-02-02", bob.CustomFields["seen_at"])
}

// A refusal cell whose items name the same refusal twice records it once: an export's SMS opt-out
// of everything and of broadcasts is one opt-out of everything.
func TestSiteContactImportsRunRecordsARefusalNamedTwiceInACellOnce(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "phone,sms.optedOutScopes\n'+14155550199,\"everything,broadcasts\"\n")
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.Created)
	assert.Equal(t, 1, done.Import.OptedOut)
}

// The export lists a Topic a Contact's address left among its opted-out scopes, with the time of the
// latest (ADR 0276).
func TestSiteContactCsvExportsDownloadListsTheTopicsLeft(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.BcTopicOwnerEmail, nil)
	owner := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.BcTopicID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnEmailChannel},
	})

	file, err := owner.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	alice := byEmail(t, csvExportRows(t, file), fixtures.ContactBcTopicAliceEmail)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicBcTopicPromotionsID).String(), alice["email.optedOutScopes"])
	_, err = time.Parse(time.RFC3339, alice["email.optedOutAt"])
	require.NoError(t, err, "the time of the latest opt-out is written")
}

// An export that names a Topic left imports into another Workspace with no error and records no opt-out
// of a Topic: its id is the exporting Workspace's own, as an Automation's is (ADR 0276).
func TestSiteContactImportsRunRecordsNoOptOutOfAnotherWorkspacesTopic(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	imp := readyImport(t, env, fixtures.GlobexOwnerMembershipID, exportOf(t, env, fixtures.BcTopicID), withConsentEvidence)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.GlobexID), ImportID: eid(imp.Import.ID)}

	_, err := jane.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	require.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	_, states := globexStates(t, env)
	alice := scopes(states[fixtures.ContactBcTopicAliceEmail][channels.Email])
	assert.Empty(t, alice)
}
