package site_test

import (
	"encoding/csv"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactimportreportrow"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// importMember is the Membership with its User, as the site hands the Member who acts on an import.
func importMember(t *testing.T, env *testhelper.TestEnv, membershipID int64) *ent.Membership {
	t.Helper()
	return env.Unscoped.Membership.Query().Where(membership.ID(membershipID)).WithUser().OnlyX(t.Context())
}

// uploadedImport is an import of file that the Member uploaded into their Workspace.
func uploadedImport(t *testing.T, env *testhelper.TestEnv, membershipID int64, file string) contactimports.View {
	t.Helper()
	member := importMember(t, env, membershipID)
	// test writes: a sequence under test: what the upload read of the file is what the mapping, the preview and the run work on
	imp, err := testhelper.Module[*contactimports.Module](env).Upload(t.Context(), scoped.New(env.DB, member.WorkspaceID),
		contactimports.UploadInput{File: strings.NewReader(file), MembershipID: member.ID})
	require.NoError(t, err)
	return imp
}

// readyImport is an uploadedImport whose mapping the Member saved: the one the app proposes, "no" its
// answer to the question whether the file's addresses are verified (ADR 0428), as edits change it.
func readyImport(t *testing.T, env *testhelper.TestEnv, membershipID int64, file string, edits ...func(in *contactimports.MappingInput)) contactimports.View {
	t.Helper()
	member := importMember(t, env, membershipID)
	imp := uploadedImport(t, env, membershipID, file)
	in := contactimports.MappingInput{Mapping: imp.Mapping, Role: member.Role, MembershipID: member.ID, MemberName: member.Edges.User.Name}
	in.Mapping.EmailVerified = &csvimport.VerifiedAnswer{}
	for _, edit := range edits {
		edit(&in)
	}
	// test writes: a sequence under test: the preview and the run apply the mapping saved for the file
	saved, err := testhelper.Module[*contactimports.Module](env).SaveMapping(t.Context(), scoped.New(env.DB, member.WorkspaceID), imp.Import.ID, in)
	require.NoError(t, err)
	return saved
}

// runningImport is a readyImport the Member ran, its job still queued.
func runningImport(t *testing.T, env *testhelper.TestEnv, membershipID int64, file string, edits ...func(in *contactimports.MappingInput)) contactimports.View {
	t.Helper()
	member := importMember(t, env, membershipID)
	imp := readyImport(t, env, membershipID, file, edits...)
	// test writes: a sequence under test: the run writes the rows and the report, and its queued job is what a later act must stop
	running, err := testhelper.Module[*contactimports.Module](env).Run(t.Context(), scoped.New(env.DB, member.WorkspaceID), imp.Import.ID, member)
	require.NoError(t, err)
	return running
}

// endedImport works the jobs a run queued and reads the import as it ended.
func endedImport(t *testing.T, env *testhelper.TestEnv, imp contactimports.View) contactimports.View {
	t.Helper()
	env.PerformEnqueuedJobs(t)
	return readImport(t, env, imp)
}

// readImport is the import as it stands now.
func readImport(t *testing.T, env *testhelper.TestEnv, imp contactimports.View) contactimports.View {
	t.Helper()
	read, err := testhelper.Module[*contactimports.Module](env).Get(t.Context(), scoped.New(env.DB, imp.Import.WorkspaceID), imp.Import.ID)
	require.NoError(t, err)
	return read
}

// importAudits are the contact.import Audit entries recorded so far.
func importAudits(t *testing.T, env *testhelper.TestEnv) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.ContactImport
	})
}

// mappedColumns are the columns of a mapping the test saves on its import.
func mappedColumns(columns ...csvimport.Column) func(in *contactimports.MappingInput) {
	return func(in *contactimports.MappingInput) { in.Mapping.Columns = columns }
}

// skipImportColumn is an explicit decision to skip a position.
func skipImportColumn() siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportIgnoreColumnInputContactImportColumnInputSum(siteapi.ContactImportIgnoreColumnInput{
		Kind: siteapi.ContactImportIgnoreColumnInputKindIgnore,
	})}
}

// emailColumn is the column of the email addresses that name the file's Contacts.
func emailColumn() siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportKeyColumnInputContactImportColumnInputSum(siteapi.ContactImportKeyColumnInput{
		Kind: siteapi.ContactImportKeyColumnInputKindKey, Key: siteapi.ContactImportKeyEmail,
	})}
}

// attributeColumn is a column of a core attribute, its dates written in format (none when null).
func attributeColumn(attribute siteapi.ContactImportAttribute, format siteapi.NilContactImportDateFormat) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportAttributeColumnInputContactImportColumnInputSum(siteapi.ContactImportAttributeColumnInput{
		Kind: siteapi.ContactImportAttributeColumnInputKindAttribute, Attribute: attribute, DateFormat: format,
	})}
}

// previewRowNumbers are the numbers of a preview's rows, in their order.
func previewRowNumbers(rows []siteapi.ContactImportPreviewRow) []int32 {
	return lo.Map(rows, func(row siteapi.ContactImportPreviewRow, _ int) int32 { return row.Row })
}

// issueReasons are the reasons of an import row's issues, in their order.
func issueReasons(issues []siteapi.ContactImportIssue) []siteapi.ContactImportIssueReason {
	return lo.Map(issues, func(issue siteapi.ContactImportIssue, _ int) siteapi.ContactImportIssueReason { return issue.Reason })
}

// contactByEmail is Acme's Contact of address with its Tags, nil when it has none.
func contactByEmail(t *testing.T, env *testhelper.TestEnv, address string) *ent.Contact {
	t.Helper()
	c, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.Email(emailaddress.Address(address))).WithTags().Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return c
}

// tagNames are the names of a Contact's Tags.
func tagNames(c *ent.Contact) []string {
	return lo.Map(c.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name })
}

// Every operation of an import needs contacts:import (ADR 0138): a member is refused each one.
func TestSiteContactImportsAreRefusedToAMemberWithoutContactsImport(t *testing.T) {
	ws, id := eid(fixtures.AcmeID), eid(fixtures.ContactImportAcmeDoneID)
	for name, send := range map[string]func(t *testing.T, mary *siteapi.Client) error{
		"upload": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			// test writes: the upload is the operation under test: it is refused
			_, err := mary.SiteContactImportsCreate(t.Context(), siteapi.SiteContactImportsCreateReq{Data: strings.NewReader("email\na@example.com\n")},
				siteapi.SiteContactImportsCreateParams{WorkspaceID: ws})
			return err
		},
		"read": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			_, err := mary.SiteContactImportsGet(t.Context(), siteapi.SiteContactImportsGetParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"save the mapping": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			// test writes: the save is the operation under test: it is refused
			_, err := mary.SiteContactImportsSaveMapping(t.Context(), &siteapi.ContactImportMappingInput{
				Columns: []siteapi.ContactImportColumnInput{}, DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint,
				DefaultCountry: siteapi.NilCountryCode{Null: true}, EmailVerified: siteapi.NilBool{Null: true},
			}, siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"preview": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			_, err := mary.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"run": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			// test writes: the run is the operation under test: it is refused
			_, err := mary.SiteContactImportsRun(t.Context(), siteapi.SiteContactImportsRunParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"cancel": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			// test writes: the cancel is the operation under test: it is refused
			_, err := mary.SiteContactImportsCancel(t.Context(), siteapi.SiteContactImportsCancelParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"report link": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			// test writes: the link is the operation under test: it is refused
			_, err := mary.SiteContactImportsCreateReportLink(t.Context(), siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: ws, ImportID: id})
			return err
		},
		"report": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			_, err := mary.SiteContactImportsReport(t.Context(), siteapi.SiteContactImportsReportParams{WorkspaceID: ws, ImportID: id, Token: "x"})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := send(t, mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
		})
	}
}

// A file saved with a byte order mark and semicolons uploads; its mapping is proposed from its
// header, the date column with the one format its sample reads in, numbers with a comma. An unknown
// or repeated column is left for the Member to decide, and a semicolon inside a quoted cell splits nothing.
func TestSiteContactImportsCreateReadsAFileWithABOMAndSemicolons(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader(
		"\xEF\xBB\xBFEmail;First name;birthday;Notes;email\nann@example.com;\"Ann; the first\";1990-02-03;;dup@example.com\nbob@example.com;Bob\n")}

	imp, err := john.SiteContactImportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactImportProgressStateUploaded, imp.ProgressState)
	assert.Equal(t, siteapi.ContactImportDelimiterSemicolon, imp.Delimiter)
	assert.Equal(t, []string{"Email", "First name", "birthday", "Notes", "email"}, imp.Header)
	assert.Equal(t, int32(2), imp.Rows)
	assert.Equal(t, int32(1), imp.MalformedRows)
	assert.Equal(t, siteapi.ContactImportDecimalSeparatorComma, imp.Mapping.DecimalSeparator)
	kinds := lo.Map(imp.Mapping.Columns, func(c siteapi.ContactImportColumn, _ int) string { return string(c.OneOf.Type) })
	assert.Equal(t, []string{"undecided", "attribute", "attribute", "undecided", "undecided"}, kinds)
	assert.Equal(t, siteapi.ContactImportAttributeFirstName, imp.Mapping.Columns[1].OneOf.ContactImportAttributeColumn.Attribute)
	assert.Equal(t, siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatYyyyMinusMmMinusDd), imp.Mapping.Columns[2].OneOf.ContactImportAttributeColumn.DateFormat)
	assert.True(t, strings.HasPrefix(imp.Mapping.Tag, "Imported "))
	assert.True(t, imp.Mapping.EmailVerified.Null, "no answer is preselected (ADR 0428)")
}

// A date column whose sample reads in two formats is proposed with none.
func TestSiteContactImportsCreateProposesNoFormatForAnAmbiguousDateColumn(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader("email,birthday\nann@example.com,03/04/1990\n")}

	imp, err := john.SiteContactImportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, imp.Mapping.Columns[1].OneOf.ContactImportAttributeColumn.DateFormat.Null)
}

// A file that is not UTF-8 and one of more columns than an import maps are refused whole, each with
// its reason.
func TestSiteContactImportsCreateRefusesAFileNotUTF8OrTooWide(t *testing.T) {
	for name, tc := range map[string]struct{ file, says string }{
		"not UTF-8": {file: "email\nfran\xe7ois@example.com\n", says: "UTF-8"},
		"too wide":  {file: strings.Repeat("c,", 200) + "c\n", says: "200 columns"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader(tc.file)}

			_, err := john.SiteContactImportsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.says)
		})
	}
}

// A file over the Instance's import limit is refused with the limit, whatever the default body cap.
func TestSiteContactImportsCreateRefusesAFileOverTheLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.CSVImport = 64 }))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteContactImportsCreateReq{Data: strings.NewReader("email\n" + strings.Repeat("someone@example.com\n", 4))}

	_, err := john.SiteContactImportsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusRequestEntityTooLarge)
	assert.Contains(t, testhelper.SiteMessage(refused), "64 bytes")
}

// The preview shows the first rows as the import would write them: a birthday not in its column's
// format is dropped, a row without a key refused; over the file it counts the rows without a key
// and the distinct Tags.
func TestSiteContactImportsPreviewShowsDroppedValuesAndRefusedRows(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,first_name,birthday,tags\nann@example.com,Ann,31/02/1990,vip\n,Nobody,01/02/1990,\"vip,Newsletter\"\n",
		func(in *contactimports.MappingInput) {
			in.Mapping.Columns[2].DateFormat = csvimport.DateDMYSlash
			in.Mapping.Tag = "From the file"
		})
	params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	preview, err := john.SiteContactImportsPreview(t.Context(), params)

	require.NoError(t, err)
	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1, 2}, rowNumbers)
	assert.Equal(t, []string{"ann@example.com", "Ann", "31/02/1990", "vip"}, preview.Rows[0].Cells)
	assert.True(t, preview.Rows[0].Refusal.Null)
	dropped := issueReasons(preview.Rows[0].Dropped)
	require.Equal(t, []siteapi.ContactImportIssueReason{siteapi.ContactImportIssueReasonNotDate}, dropped)
	assert.Equal(t, int32(2), preview.Rows[0].Dropped[0].Column.Value)
	assert.Equal(t, siteapi.ContactImportIssueReasonNoKey, preview.Rows[1].Refusal.Value.Reason)
	assert.Equal(t, int32(2), preview.TotalRows)
	assert.Equal(t, int32(1), preview.RowsWithoutKey)
	assert.Equal(t, int32(2), preview.DistinctTags, "vip and the Tag for every row")
}

// Before the Member decides, a cell that holds a word an opt-out could be read from proposes none.
func TestSiteContactImportsPreviewProposesNoOptOutFromACell(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,Status,,first name\nann@example.com,unsubscribed,Boston,Ann\n")
	params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	preview, err := john.SiteContactImportsPreview(t.Context(), params)

	require.NoError(t, err)
	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1}, rowNumbers)
	assert.Equal(t, []string{"ann@example.com", "unsubscribed", "Boston", "Ann"}, preview.Rows[0].Cells)
	assert.Equal(t, int32(0), preview.OptOuts, "cell values do not propose a refusal")
}

// A previewed row whose address looks like a typo (ADR 0238) is previewed as a row to be written,
// warned with the likely address; gmial.com is on the disposable list, and that warning stands
// beside it. A row without a typo has no suggestion.
func TestSiteContactImportsPreviewWarnsOfALikelyTypo(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nann@gmial.com\nben@gmail.com\n")
	params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	preview, err := john.SiteContactImportsPreview(t.Context(), params)

	require.NoError(t, err)
	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1, 2}, rowNumbers)
	assert.True(t, preview.Rows[0].Refusal.Null)
	assert.Equal(t, []siteapi.ContactImportWarning{siteapi.ContactImportWarningDisposableEmail, siteapi.ContactImportWarningEmailTypo}, preview.Rows[0].Warnings)
	assert.Equal(t, siteapi.NewNilEmailAddress("ann@gmail.com"), preview.Rows[0].SuggestedEmail)
	assert.Empty(t, preview.Rows[1].Warnings)
	assert.True(t, preview.Rows[1].SuggestedEmail.Null)
}

// The run writes the rows as the Member who ran it: a new Contact is created via `import`, has its Tags
// and the Tag for every row; a blank cell leaves an existing Contact's value; the whole job is one
// contact.import Audit entry.
func TestSiteContactImportsRunWritesTheRows(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,first_name,last_name,tags\nnew@example.com,New,Person,\"vip, newsletter\"\n"+fixtures.ContactAliceEmail+",,Jones,\n",
		func(in *contactimports.MappingInput) { in.Mapping.Tag = "From Mailchimp" })
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	running, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactImportProgressStateRunning, running.ProgressState)
	done := endedImport(t, env, imp)
	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 1, done.Import.Created)
	assert.Equal(t, 1, done.Import.Updated)
	fresh := contactByEmail(t, env, "new@example.com")
	assert.Equal(t, createdvia.Import, fresh.CreatedVia)
	assert.ElementsMatch(t, []string{"vip", "newsletter", "From Mailchimp"}, tagNames(fresh))
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	assert.Equal(t, new("Alice"), alice.FirstName, "a blank cell changes nothing")
	assert.Equal(t, new("Jones"), alice.LastName)
	actors := lo.Map(importAudits(t, env), func(e *events.AuditEntry, _ int) events.Actor {
		return events.Actor{Kind: e.Actor.Kind, ID: e.Actor.ID}
	})
	assert.Equal(t, []events.Actor{{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID)}}, actors, "one entry, as the Member who ran it")
}

// A date is read in the format the Member chose for its column, month first here.
func TestSiteContactImportsRunReadsADateInTheFormatChosen(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,birthday\nann@example.com,03/04/1990\n",
		func(in *contactimports.MappingInput) { in.Mapping.Columns[1].DateFormat = csvimport.DateMDYSlash })
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	ann := contactByEmail(t, env, "ann@example.com")
	assert.Equal(t, new(time.Date(1990, 3, 4, 0, 0, 0, 0, time.UTC)), ann.Birthday)
}

// An import whose mapping was never saved does not run and queues nothing.
func TestSiteContactImportsRunIsRefusedBeforeTheMappingIsSaved(t *testing.T) {
	env := testhelper.Setup(t)
	ola := env.SiteActor(t, fixtures.ImportFieldsOwnerOlaEmail)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.ImportFieldsID), ImportID: eid(fixtures.ContactImportFieldsUploadedID)}

	_, err := ola.SiteContactImportsRun(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	queued := env.JobsOf(t, (contactimports.RunArgs{}).Kind())
	assert.Empty(t, queued)
}

// "Only add new Contacts" leaves an existing Contact as it was and creates the new ones.
func TestSiteContactImportsRunThatOnlyAddsNewLeavesAnExistingContactUnchanged(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,first_name,tags\n"+fixtures.ContactAliceEmail+",Alicia,from-the-file\nneo@example.com,Neo,from-the-file\n",
		func(in *contactimports.MappingInput) { in.OnlyAddNew = true })
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.Created)
	assert.Equal(t, 1, done.Import.Updated)
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	assert.Equal(t, new("Alice"), alice.FirstName)
	assert.NotContains(t, tagNames(alice), "from-the-file")
	neo := contactByEmail(t, env, "neo@example.com")
	assert.Equal(t, new("Neo"), neo.FirstName)
}

// The run writes a row with a likely typo as given and reports it with the likely address, so the
// Member can fix the Contact afterwards (ADR 0238). A row without a typo is not reported.
func TestSiteContactImportsReportNamesTheLikelyAddressOfAWrittenRow(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	imp := endedImport(t, env, runningImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nann@gmial.com\nben@gmail.com\n"))
	params := reportLinkOf(t, env, fixtures.AcmeID, imp.Import.ID, session)

	report, err := john.SiteContactImportsReport(t.Context(), params)

	require.NoError(t, err)
	records := readReport(t, report)
	assert.Equal(t, []string{"email", "ann@gmial.com"}, firstCells(records), "the header and the row with a likely typo")
	assert.Contains(t, records[1][1], "did you mean ann@gmail.com?")
	written := contactByEmail(t, env, "ann@gmial.com")
	assert.NotNil(t, written, "the address is not corrected")
}

// A row that leaves a Contact as it was, only new ones being added, is not written, so its likely
// typo is not reported (ADR 0238).
func TestSiteContactImportsRunReportsNoTypoOfARowNotWritten(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	imp := readyImport(t, env, fixtures.ContactRecordsOwnerMembershipID, "email\n"+fixtures.ContactRecordsTypoEmail+"\n",
		func(in *contactimports.MappingInput) { in.OnlyAddNew = true })
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.ContactRecordsID), ImportID: eid(imp.Import.ID)}

	_, err := rhea.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.Updated)
	assert.Equal(t, 0, done.ReportRows)
}

// "Treat them as new sign-ups" is kept on the import's contact.import Audit entry, and makes the run's
// Events live: they still name the job on their envelope, but are not history, so they reach the
// consumers that start what a sign-up starts. Left unticked, they are the import's history, stored but
// handed to no consumer.
func TestSiteContactImportsRunOfNewSignUpsPublishesLiveEvents(t *testing.T) {
	for name, tc := range map[string]struct {
		asNewSignUps bool
		// live is how many of the run's contact.created Events reach the consumers.
		live int
	}{
		"ticked":   {asNewSignUps: true, live: 1},
		"unticked": {asNewSignUps: false, live: 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nsigned-up@example.com\n",
				func(in *contactimports.MappingInput) { in.AsNewSignUps = tc.asNewSignUps })
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			_, err := john.SiteContactImportsRun(t.Context(), params)

			require.NoError(t, err)
			// Only the run: the jobs its live Events queue are their consumers' to test.
			env.PerformEnqueuedJobs(t, contactimports.RunArgs{})
			signedUp := contactByEmail(t, env, "signed-up@example.com")
			stored := env.Unscoped.Event.Query().Where(event.ContactID(signedUp.ID), event.Action(systemevent.ContactCreated)).OnlyX(t.Context())
			assert.Equal(t, !tc.asNewSignUps, events.WasHistory(stored))
			queued := lo.Map(env.QueuedEnvelopes(t, systemevent.ContactCreated), func(e events.Envelope, _ int) events.Cause { return e.Cause })
			assert.Equal(t, slices.Repeat([]events.Cause{events.ImportAsNew(imp.Import.ID)}, tc.live), queued, "a live Event still names the job")
			choices := lo.Map(importAudits(t, env), func(e *events.AuditEntry, _ int) any { return e.Diff["as_new_sign_ups"] })
			assert.Equal(t, []any{tc.asNewSignUps}, choices, "the Audit entry keeps the choice")
		})
	}
}

// readReport is the CSV a report download streams, its byte order mark dropped.
func readReport(t *testing.T, res *siteapi.SiteContactImportsReportOKHeaders) [][]string {
	t.Helper()
	raw, err := io.ReadAll(res.Response)
	require.NoError(t, err)
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\xEF\xBB\xBF"))).ReadAll()
	require.NoError(t, err)
	return records
}

// firstCells are the first cells of a file's records.
func firstCells(records [][]string) []string {
	return lo.Map(records, func(record []string, _ int) string { return record[0] })
}

// reportLinkOf is the address of the one-time link to an ended import's report. Only the session given
// follows it, so the test's actor holds that one token (SiteWithToken).
func reportLinkOf(t *testing.T, env *testhelper.TestEnv, workspaceID, importID int64, session string) siteapi.SiteContactImportsReportParams {
	t.Helper()
	// test writes: a state no row can hold: a one-time link is bound to the session the calling test minted
	link, err := testhelper.Module[*contactimports.Reports](env).ReportLink(t.Context(), scoped.New(env.DB, workspaceID), importID, session)
	require.NoError(t, err)
	return siteapi.SiteContactImportsReportParams{WorkspaceID: eid(workspaceID), ImportID: eid(importID), Token: link.Token}
}

func TestSiteContactImportsCreateReportLinkAnswersWithTheReportsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(fixtures.ContactImportAcmeDoneID)}

	link, err := john.SiteContactImportsCreateReportLink(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, applink.At(paths.Site, "workspaces", testhelper.ID(fixtures.AcmeID), "contact-imports", testhelper.ID(fixtures.ContactImportAcmeDoneID), "report").String(), path.Dir(link.URL))
}

// The refused rows' report downloads as CSV of the original cells with a column saying why, and is gone
// once downloaded.
func TestSiteContactImportsReportHoldsTheRefusedRowsWithTheirReasons(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.ContactRecordsOwnerRheaEmail, nil)
	rhea := env.SiteWithToken(t, session)
	params := reportLinkOf(t, env, fixtures.ContactRecordsID, fixtures.ContactImportContactRecordsDoneID, session)

	report, err := rhea.SiteContactImportsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Contains(t, report.ContentDisposition, "attachment")
	records := readReport(t, report)
	assert.Equal(t, [][]string{
		{"email", "first_name", "Issues"},
		{"", "'=Nobody", "the row names no subject ID, email or phone"}, // a cell a spreadsheet would run is neutralised
		{"not an address", "Bad", "must be a valid email address"},
	}, records)
	left := reportRowsOf(t, env, fixtures.ContactImportContactRecordsDoneID)
	assert.Empty(t, left, "downloaded, the report is gone")
}

// reportRowsOf are the rows of the file the import's report holds, in their order.
func reportRowsOf(t *testing.T, env *testhelper.TestEnv, importID int64) []int {
	t.Helper()
	rows, err := env.Unscoped.ContactImportReportRow.Query().Where(contactimportreportrow.ContactImportID(importID)).
		Order(contactimportreportrow.ByRow()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.ContactImportReportRow, _ int) int { return r.Row })
}

func TestSiteContactImportsReportIsRefusedToAnotherSession(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteWithToken(t, env.SiteToken(t, fixtures.ContactRecordsOwnerRheaEmail, func(c *apiauth.SessionClaims) {
		c.IssuedAt = jwt.NewNumericDate(c.IssuedAt.Add(-time.Minute))
	}))
	asked := env.SiteToken(t, fixtures.ContactRecordsOwnerRheaEmail, nil)
	params := reportLinkOf(t, env, fixtures.ContactRecordsID, fixtures.ContactImportContactRecordsDoneID, asked)

	_, err := rhea.SiteContactImportsReport(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := reportRowsOf(t, env, fixtures.ContactImportContactRecordsDoneID)
	assert.Equal(t, []int{2, 3}, kept, "the report is kept")
}

func TestSiteContactImportsReportIsRefusedASecondTime(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.ContactRecordsOwnerRheaEmail, nil)
	rhea := env.SiteWithToken(t, session)
	params := reportLinkOf(t, env, fixtures.ContactRecordsID, fixtures.ContactImportContactRecordsDoneID, session)
	// test writes: a sequence under test: the first use of the link is what the request is refused for
	report, err := testhelper.Module[*contactimports.Reports](env).Report(t.Context(), scoped.New(env.DB, fixtures.ContactRecordsID),
		contactimports.ReportInput{ImportID: fixtures.ContactImportContactRecordsDoneID, Token: params.Token, Session: session})
	require.NoError(t, err)
	require.NoError(t, report.Delivered(t.Context()))

	_, err = rhea.SiteContactImportsReport(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// An import without a report, downloaded or never written, gives no link to one.
func TestSiteContactImportsCreateReportLinkIsRefusedWithoutAReport(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: eid(fixtures.ContactRecordsID), ImportID: eid(fixtures.ContactImportContactRecordsCancelledID)}

	_, err := rhea.SiteContactImportsCreateReportLink(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// One import of a Workspace runs at a time, and one asked to stop still runs.
func TestSiteContactImportsRunIsRefusedWhileAnotherImportRuns(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.ContactRecordsBusyID), ImportID: eid(fixtures.ContactImportContactRecordsBusyReadyID)}

	_, err := rhea.SiteContactImportsRun(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// A cancelled import does not hold the next one back once it ended.
func TestSiteContactImportsRunFollowsAnImportThatEnded(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.ContactRecordsID), ImportID: eid(fixtures.ContactImportContactRecordsReadyID)}

	running, err := rhea.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactImportProgressStateRunning, running.ProgressState)
}

// A cancelled import is asked to stop, and stops before its next batch.
func TestSiteContactImportsCancelStopsTheRunBeforeItsNextBatch(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := runningImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nfirst@example.com\n")
	params := siteapi.SiteContactImportsCancelParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	asked, err := john.SiteContactImportsCancel(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, asked.CancelRequestedAt.Null, "the stop is asked")
	assert.Equal(t, siteapi.ContactImportProgressStateRunning, asked.ProgressState)
	ended := endedImport(t, env, imp)
	assert.Equal(t, csvimport.ProgressStateCancelled, ended.Import.ProgressState)
	unwritten := contactByEmail(t, env, "first@example.com")
	assert.Nil(t, unwritten)
}

func TestSiteContactImportsCancelIsRefusedToAnImportAlreadyAskedToStop(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactImportsCancelParams{WorkspaceID: eid(fixtures.ContactRecordsBusyID), ImportID: eid(fixtures.ContactImportContactRecordsBusyRunningID)}

	_, err := rhea.SiteContactImportsCancel(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteContactImportsCancelIsRefusedToAnImportThatDoesNotRun(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactImportsCancelParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(fixtures.ContactImportAcmeDoneID)}

	_, err := john.SiteContactImportsCancel(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// An import acts as the Member who ran it: an Owner deactivating that Member while it runs stops it
// at its next batch, as removal does, with no Contact written and the report kept (ADR 0318).
func TestSiteMembershipsDeactivateStopsTheMembersContactImport(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := runningImport(t, env, fixtures.AcmeAdminMembershipID, "email\ndeactivated-import@example.com\n")
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), MembershipID: eid(fixtures.AcmeAdminMembershipID)}

	_, err := john.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	ended := endedImport(t, env, imp)
	assert.Equal(t, csvimport.ProgressStateCancelled, ended.Import.ProgressState)
	assert.NotNil(t, ended.Import.EndedAt, "the run ended")
	unwritten := contactByEmail(t, env, "deactivated-import@example.com")
	assert.Nil(t, unwritten, "it stopped before its batch")
	noticed := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.NotContains(t, noticed, fixtures.AdminAliceEmail, "no Notice goes to the Deactivated member")
}
