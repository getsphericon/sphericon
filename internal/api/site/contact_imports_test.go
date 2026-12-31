package site_test

import (
	"encoding/csv"
	"io"
	"net/http"
	"net/url"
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
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// uploadCSV uploads file as an import of Acme.
func uploadCSV(t *testing.T, client *siteapi.Client, file string) (*siteapi.SiteContactImport, error) {
	t.Helper()
	// test writes: the CSV upload is the operation under test: every caller asserts what the upload reads or the refusal of its file
	return client.SiteContactImportsCreate(t.Context(),
		siteapi.SiteContactImportsCreateReq{Data: strings.NewReader(file)},
		siteapi.SiteContactImportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

// uploaded is the import of file, uploaded by the owner.
func uploaded(t *testing.T, client *siteapi.Client, file string) *siteapi.SiteContactImport {
	t.Helper()
	imp, err := uploadCSV(t, client, file)
	require.NoError(t, err)
	return imp
}

// mappingInput is the mapping the import's answer shows, as a request saves it, with "no" to the
// question whether the file's addresses are verified (ADR 0428) while none is given.
func mappingInput(t *testing.T, imp *siteapi.SiteContactImport) *siteapi.ContactImportMappingInput {
	t.Helper()
	in := testhelper.Resend[siteapi.ContactImportMappingInput](t, &imp.Mapping)
	if in.EmailVerified.Null {
		in.EmailVerified = siteapi.NewNilBool(false)
	}
	return &in
}

// skipImportColumn is an explicit decision to skip a position.
func skipImportColumn() siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportIgnoreColumnInputContactImportColumnInputSum(siteapi.ContactImportIgnoreColumnInput{
		Kind: siteapi.ContactImportIgnoreColumnInputKindIgnore,
	})}
}

// saveMapping saves in on the import.
func saveMapping(t *testing.T, client *siteapi.Client, imp *siteapi.SiteContactImport, in *siteapi.ContactImportMappingInput) (*siteapi.SiteContactImport, error) {
	t.Helper()
	// test writes: saving the mapping is the operation under test: every caller asserts what it saves, previews or the refusal naming the field
	return client.SiteContactImportsSaveMapping(t.Context(), in, siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
}

// runImport saves in, runs the import and works its job: the import as it ended.
func runImport(t *testing.T, env *testhelper.TestEnv, client *siteapi.Client, imp *siteapi.SiteContactImport, in *siteapi.ContactImportMappingInput) *siteapi.SiteContactImport {
	t.Helper()
	_, err := saveMapping(t, client, imp, in)
	require.NoError(t, err)
	// test writes: running the import is the operation under test: every caller asserts the Contacts it writes, the refusals it records or its report
	_, err = client.SiteContactImportsRun(t.Context(), siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)
	done, err := client.SiteContactImportsGet(t.Context(), siteapi.SiteContactImportsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	return done
}

// contactByEmail is Acme's Contact of address with its Tags, nil when it has none.
// previewRowNumbers are the numbers of a preview's rows, in their order.
func previewRowNumbers(rows []siteapi.ContactImportPreviewRow) []int32 {
	return lo.Map(rows, func(row siteapi.ContactImportPreviewRow, _ int) int32 { return row.Row })
}

// issueReasons are the reasons of an import row's issues, in their order.
func issueReasons(issues []siteapi.ContactImportIssue) []siteapi.ContactImportIssueReason {
	return lo.Map(issues, func(issue siteapi.ContactImportIssue, _ int) siteapi.ContactImportIssueReason { return issue.Reason })
}

func contactByEmail(t *testing.T, env *testhelper.TestEnv, address string) *ent.Contact {
	t.Helper()
	c, err := env.DB.Scoped(fixtures.AcmeID).Contact().Query().Where(contact.Email(emailaddress.Address(address))).WithTags().Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return c
}

// Every operation of an import needs contacts:import (ADR 0138): a member is refused each one.
func TestAContactImportIsForMembersHoldingContactsImport(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](999999)

	_, upload := uploadCSV(t, member, "email\na@example.com\n")
	_, get := member.SiteContactImportsGet(ctx, siteapi.SiteContactImportsGetParams{WorkspaceID: ws, ImportID: id})
	_, save := member.SiteContactImportsSaveMapping(ctx, &siteapi.ContactImportMappingInput{Columns: []siteapi.ContactImportColumnInput{}, DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint, DefaultCountry: siteapi.NilCountryCode{Null: true}, Tag: ""}, siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: ws, ImportID: id})
	_, preview := member.SiteContactImportsPreview(ctx, siteapi.SiteContactImportsPreviewParams{WorkspaceID: ws, ImportID: id})
	_, run := member.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{WorkspaceID: ws, ImportID: id})
	_, link := member.SiteContactImportsCreateReportLink(ctx, siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: ws, ImportID: id})
	_, report := member.SiteContactImportsReport(ctx, siteapi.SiteContactImportsReportParams{WorkspaceID: ws, ImportID: id, Token: "x"})

	for _, err := range []error{upload, get, save, preview, run, link, report} {
		refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
		assert.NotEmpty(t, testhelper.SiteMessage(refused))
	}
}

// A file saved with a byte order mark and semicolons uploads; its mapping is proposed from its
// header, the date column with the one format its sample reads in, numbers with a comma.
func TestAContactImportUploadsAFileWithABOMAndSemicolons(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	imp := uploaded(t, owner, "\xEF\xBB\xBFEmail;First name;birthday;Notes;email\nann@example.com;Ann;1990-02-03;;dup@example.com\nbob@example.com;Bob\n")

	assert.Equal(t, siteapi.ContactImportProgressStateUploaded, imp.ProgressState)
	assert.Equal(t, siteapi.ContactImportDelimiterSemicolon, imp.Delimiter)
	assert.Equal(t, []string{"Email", "First name", "birthday", "Notes", "email"}, imp.Header)
	assert.Equal(t, int32(2), imp.Rows)
	assert.Equal(t, int32(1), imp.MalformedRows)
	assert.Equal(t, siteapi.ContactImportDecimalSeparatorComma, imp.Mapping.DecimalSeparator)
	kinds := lo.Map(imp.Mapping.Columns, func(c siteapi.ContactImportColumn, _ int) string { return string(c.OneOf.Type) })
	require.Equal(t, []string{"undecided", "attribute", "attribute", "undecided", "undecided"}, kinds)
	assert.Equal(t, siteapi.ContactImportAttributeFirstName, imp.Mapping.Columns[1].OneOf.ContactImportAttributeColumn.Attribute)
	assert.Equal(t, siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, imp.Mapping.Columns[2].OneOf.ContactImportAttributeColumn.DateFormat.Value)
	assert.True(t, strings.HasPrefix(imp.Mapping.Tag, "Imported "))
}

// An unknown or ambiguous column needs an explicit decision by position, even when a cell
// contains a word that can be mapped to an opt-out.
func TestAContactImportRequiresEveryColumnDecision(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = "csv-decisions@example.com"
	imp := uploaded(t, owner, "email,Status,,first name,First Name,\n"+address+",unsubscribed,Boston,Ignored,Ann,Unused\n")
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	run := siteapi.SiteContactImportsRunParams{WorkspaceID: workspaceID, ImportID: imp.ID}

	preview, err := owner.SiteContactImportsPreview(ctx, siteapi.SiteContactImportsPreviewParams{WorkspaceID: workspaceID, ImportID: imp.ID})
	require.NoError(t, err)
	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1}, rowNumbers)
	assert.Equal(t, []string{address, "unsubscribed", "Boston", "Ignored", "Ann", "Unused"}, preview.Rows[0].Cells)
	assert.Zero(t, preview.OptOuts, "cell values do not propose a refusal")

	in := mappingInput(t, imp)
	in.Columns[2] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportAttributeColumnInputContactImportColumnInputSum(siteapi.ContactImportAttributeColumnInput{
		Kind: siteapi.ContactImportAttributeColumnInputKindAttribute, Attribute: siteapi.ContactImportAttributeCity, DateFormat: siteapi.NilContactImportDateFormat{Null: true},
	})}
	in.Columns[3] = skipImportColumn()
	in.Columns[4] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportAttributeColumnInputContactImportColumnInputSum(siteapi.ContactImportAttributeColumnInput{
		Kind: siteapi.ContactImportAttributeColumnInputKindAttribute, Attribute: siteapi.ContactImportAttributeFirstName, DateFormat: siteapi.NilContactImportDateFormat{Null: true},
	})}
	in.Columns[5] = skipImportColumn()
	_, unresolved := saveMapping(t, owner, imp, in)
	refused := testhelper.SiteRefusal(t, unresolved, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "columns[1]")

	in.Columns[1] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed")
	full := in.Columns
	in.Columns = full[:len(full)-1]
	_, missing := saveMapping(t, owner, imp, in)
	testhelper.SiteRefusal(t, missing, http.StatusBadRequest)
	_, notReady := owner.SiteContactImportsRun(ctx, run)
	testhelper.SiteRefusal(t, notReady, http.StatusConflict)
	queued := env.JobsOf(t, (contactimports.RunArgs{}).Kind())
	before := contactByEmail(t, env, address)
	assert.Empty(t, queued)
	assert.Nil(t, before)

	in.Columns = full
	done := runImport(t, env, owner, imp, in)
	assert.Equal(t, int32(1), done.Counts.OptedOut)
	ann := contactByEmail(t, env, address)
	require.NotNil(t, ann)
	assert.Equal(t, "Ann", lo.FromPtr(ann.FirstName))
	assert.Equal(t, "Boston", lo.FromPtr(ann.City))
}

// A file that is not UTF-8 and one of more columns than an import maps are refused whole, each with
// its reason.
func TestAContactImportRefusesAFileNotUTF8OrTooWide(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, latin1 := uploadCSV(t, owner, "email\nfran\xe7ois@example.com\n")
	_, wide := uploadCSV(t, owner, strings.Repeat("c,", 200)+"c\n")

	notUTF8 := testhelper.SiteRefusal(t, latin1, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(notUTF8), "UTF-8")
	tooWide := testhelper.SiteRefusal(t, wide, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(tooWide), "200 columns")
}

// A file over the Instance's import limit is refused with the limit, whatever the default body cap.
func TestAContactImportRefusesAFileOverTheLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.CSVImport = 64 }))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, small := uploadCSV(t, owner, "email\na@example.com\n")
	_, large := uploadCSV(t, owner, "email\n"+strings.Repeat("someone@example.com\n", 4))

	require.NoError(t, small)
	tooLarge := testhelper.SiteRefusal(t, large, http.StatusRequestEntityTooLarge)
	assert.Contains(t, testhelper.SiteMessage(tooLarge), "64 bytes")
}

// The preview shows the first rows as the import would write them: a birthday not in its column's
// format is dropped, a row without a key refused; over the file it counts the rows without a key
// and the distinct Tags.
func TestAContactImportPreviewShowsDroppedValuesAndRefusedRows(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,first_name,birthday,tags\nann@example.com,Ann,31/02/1990,vip\n,Nobody,01/02/1990,\"vip,Newsletter\"\n")
	in := mappingInput(t, imp)
	in.Columns[2] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportAttributeColumnInputContactImportColumnInputSum(siteapi.ContactImportAttributeColumnInput{
		Kind: siteapi.ContactImportAttributeColumnInputKindAttribute, Attribute: siteapi.ContactImportAttributeBirthday,
		DateFormat: siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatDdSlashMmSlashYyyy),
	})}
	in.Tag = "From the file"
	_, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)

	preview, err := owner.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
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

// A previewed row whose address looks like a typo (ADR 0238) is previewed as a row to be written,
// warned with the likely address; gmial.com is on the disposable list, and that warning stands
// beside it. A row without a typo has no suggestion.
func TestAContactImportPreviewWarnsOfALikelyTypo(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email\nann@gmial.com\nben@gmail.com\n")
	_, err := saveMapping(t, owner, imp, mappingInput(t, imp))
	require.NoError(t, err)

	preview, err := owner.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)

	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1, 2}, rowNumbers)
	assert.True(t, preview.Rows[0].Refusal.Null)
	assert.Equal(t, []siteapi.ContactImportWarning{siteapi.ContactImportWarningDisposableEmail, siteapi.ContactImportWarningEmailTypo}, preview.Rows[0].Warnings)
	assert.Equal(t, siteapi.NewNilEmailAddress("ann@gmail.com"), preview.Rows[0].SuggestedEmail)
	assert.Empty(t, preview.Rows[1].Warnings)
	assert.True(t, preview.Rows[1].SuggestedEmail.Null)
}

// The run writes a row with a likely typo as given and reports it with the likely address, so the
// Member can fix the Contact afterwards (ADR 0238). A row without a typo is not reported.
func TestAContactImportReportNamesTheLikelyAddressOfAWrittenRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The report's link is bound to the session token that asked for it (csvExportLink).
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	imp := uploaded(t, owner, "email\nann@gmial.com\nben@gmail.com\n")
	done := runImport(t, env, owner, imp, mappingInput(t, imp))
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	link, err := owner.SiteContactImportsCreateReportLink(ctx, siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: ws, ImportID: imp.ID})
	require.NoError(t, err)
	u, err := url.Parse(link.URL)
	require.NoError(t, err)
	res, err := owner.SiteContactImportsReport(ctx, siteapi.SiteContactImportsReportParams{WorkspaceID: ws, ImportID: imp.ID, Token: path.Base(u.Path)})
	require.NoError(t, err)
	records := readReport(t, res)
	written := contactByEmail(t, env, "ann@gmial.com")

	assert.Equal(t, int32(2), done.Counts.Created)
	assert.Equal(t, int32(1), done.ReportRows)
	firstCells := lo.Map(records, func(record []string, _ int) string { return record[0] })
	require.Equal(t, []string{"email", "ann@gmial.com"}, firstCells, "the header and the row with a likely typo")
	assert.Contains(t, records[1][1], "did you mean ann@gmail.com?")
	assert.NotNil(t, written, "the address is not corrected")
}

// A row that leaves a Contact as it was, only new ones being added, is not written, so its likely
// typo is not reported (ADR 0238).
func TestAContactImportReportLeavesOutTheTypoOfARowNotWritten(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const file = "email\nann@gmial.com\n"
	first := uploaded(t, owner, file)
	runImport(t, env, owner, first, mappingInput(t, first))
	again := uploaded(t, owner, file)
	in := mappingInput(t, again)
	in.OnlyAddNew = true

	done := runImport(t, env, owner, again, in)

	assert.Equal(t, int32(1), done.Counts.Updated)
	assert.Zero(t, done.ReportRows)
}

// A date column whose sample reads in two formats gets none: its mapping cannot be saved, so the
// import cannot run, until the Member chooses one.
func TestAnAmbiguousDateColumnBlocksTheRunUntilAFormatIsChosen(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,birthday\nann@example.com,03/04/1990\n")
	in := mappingInput(t, imp)

	_, unsaved := saveMapping(t, owner, imp, in)
	_, notReady := owner.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	in.Columns[1].OneOf.ContactImportAttributeColumnInput.DateFormat = siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatMmSlashDdSlashYyyy)
	done := runImport(t, env, owner, imp, in)
	ann := contactByEmail(t, env, "ann@example.com")

	assert.True(t, imp.Mapping.Columns[1].OneOf.ContactImportAttributeColumn.DateFormat.Null, "no format is proposed")
	testhelper.SiteRefusal(t, unsaved, http.StatusBadRequest)
	testhelper.SiteRefusal(t, notReady, http.StatusConflict)
	assert.Equal(t, siteapi.ContactImportProgressStateDone, done.ProgressState)
	require.NotNil(t, ann)
	assert.Equal(t, time.Date(1990, 3, 4, 0, 0, 0, 0, time.UTC), lo.FromPtr(ann.Birthday))
}

// The run writes the rows as the Member who ran it: a new Contact is created via `import`, has its Tags
// and the Tag for every row; a blank cell leaves an existing Contact's value; the whole job is one
// contact.import Audit entry.
func TestAContactImportWritesItsRows(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,first_name,last_name,tags\nnew@example.com,New,Person,\"vip, newsletter\"\n"+fixtures.ContactAliceEmail+",,Jones,\n")
	in := mappingInput(t, imp)
	in.Tag = "From Mailchimp"

	done := runImport(t, env, owner, imp, in)
	fresh := contactByEmail(t, env, "new@example.com")
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	imports := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.ContactImport
	})

	assert.Equal(t, siteapi.ContactImportProgressStateDone, done.ProgressState)
	assert.Equal(t, siteapi.ContactImportCounts{Processed: 2, Created: 1, Updated: 1}, done.Counts)
	require.NotNil(t, fresh)
	assert.Equal(t, createdvia.Import, fresh.CreatedVia)
	assert.ElementsMatch(t, []string{"vip", "newsletter", "From Mailchimp"}, lo.Map(fresh.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name }))
	assert.Equal(t, "Alice", lo.FromPtr(alice.FirstName), "a blank cell changes nothing")
	assert.Equal(t, "Jones", lo.FromPtr(alice.LastName))
	importActors := lo.Map(imports, func(e *events.AuditEntry, _ int) string { return e.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, importActors, "one entry, as the Member who ran it")
	assert.Equal(t, events.ActorUser, imports[0].Actor.Kind)
}

// "Only add new Contacts" leaves an existing Contact as it was and creates the new ones.
func TestAContactImportThatOnlyAddsNewLeavesAnExistingContactUnchanged(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,first_name,tags\n"+fixtures.ContactAliceEmail+",Alicia,from-the-file\nneo@example.com,Neo,from-the-file\n")
	in := mappingInput(t, imp)
	in.OnlyAddNew = true

	done := runImport(t, env, owner, imp, in)
	alice := contactByEmail(t, env, fixtures.ContactAliceEmail)
	neo := contactByEmail(t, env, "neo@example.com")

	assert.Equal(t, siteapi.ContactImportCounts{Processed: 2, Created: 1, Updated: 1}, done.Counts)
	assert.Equal(t, "Alice", lo.FromPtr(alice.FirstName))
	assert.NotContains(t, lo.Map(alice.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name }), "from-the-file")
	require.NotNil(t, neo)
	assert.Equal(t, "Neo", lo.FromPtr(neo.FirstName))
}

// "Treat them as new sign-ups" is kept on the import and on its contact.import Audit entry, and
// makes the run's Events live: they still name the job on their envelope, but are not history, so
// they reach the consumers that start what a sign-up starts. Left unticked, they are the import's
// history, stored but handed to no consumer.
func TestAContactImportOfNewSignUpsPublishesLiveEvents(t *testing.T) {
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
			ctx := t.Context()
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploaded(t, owner, "email\nsigned-up@example.com\n")
			in := mappingInput(t, imp)
			in.AsNewSignUps = tc.asNewSignUps
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID}

			saved, err := saveMapping(t, owner, imp, in)
			require.NoError(t, err)
			_, err = owner.SiteContactImportsRun(ctx, params)
			require.NoError(t, err)
			// Only the run: the jobs its live Events queue are their consumers' to test.
			env.PerformEnqueuedJobs(t, contactimports.RunArgs{})
			signedUp := contactByEmail(t, env, "signed-up@example.com")
			stored, err := env.Unscoped.Event.Query().Where(event.ContactID(signedUp.ID), event.Action(systemevent.ContactCreated)).Only(ctx)
			require.NoError(t, err, "one contact.created of the signed-up Contact")
			queued := lo.Map(env.QueuedEnvelopes(t, systemevent.ContactCreated), func(e events.Envelope, _ int) events.Cause { return e.Cause })
			imports := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
				return e.Action == auditaction.ContactImport
			})

			assert.Equal(t, tc.asNewSignUps, saved.Mapping.AsNewSignUps, "the import keeps the choice")
			assert.Equal(t, !tc.asNewSignUps, events.WasHistory(stored))
			assert.Equal(t, slices.Repeat([]events.Cause{events.ImportAsNew(testhelper.Key(imp.ID))}, tc.live), queued, "a live Event still names the job")
			importActors := lo.Map(imports, func(e *events.AuditEntry, _ int) string { return e.Actor.ID })
			require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, importActors)
			assert.Equal(t, tc.asNewSignUps, imports[0].Diff["as_new_sign_ups"], "the Audit entry keeps the choice")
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

// The refused rows' report downloads once, in the session that asked for its link, as CSV of the
// original cells with a column saying why; the link fails for another session and a second time,
// and the report is gone once downloaded.
func TestAContactImportReportDownloadsOnceInItsSession(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	session := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	other := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, func(c *apiauth.SessionClaims) {
		c.IssuedAt = jwt.NewNumericDate(c.IssuedAt.Add(-time.Minute))
	}))
	imp := uploaded(t, session, "email,first_name\nann@example.com,Ann\n,=Nobody\nnot an address,Bad\n")
	done := runImport(t, env, session, imp, mappingInput(t, imp))
	linkParams := siteapi.SiteContactImportsCreateReportLinkParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID}

	link, err := session.SiteContactImportsCreateReportLink(ctx, linkParams)
	require.NoError(t, err)
	u, err := url.Parse(link.URL)
	require.NoError(t, err)
	params := siteapi.SiteContactImportsReportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID, Token: path.Base(u.Path)}
	_, elsewhere := other.SiteContactImportsReport(ctx, params)
	res, err := session.SiteContactImportsReport(ctx, params)
	require.NoError(t, err)
	records := readReport(t, res)
	_, again := session.SiteContactImportsReport(ctx, params)
	_, gone := session.SiteContactImportsCreateReportLink(ctx, linkParams)

	assert.Equal(t, int32(2), done.ReportRows)
	assert.Contains(t, res.ContentDisposition, "attachment")
	testhelper.SiteRefusal(t, elsewhere, http.StatusBadRequest)
	firstCells := lo.Map(records, func(record []string, _ int) string { return record[0] })
	require.Equal(t, []string{"email", "", "not an address"}, firstCells, "the header and the two rows with issues")
	assert.Equal(t, []string{"email", "first_name", "Issues"}, records[0])
	assert.Equal(t, []string{"", "'=Nobody"}, records[1][:2], "a cell a spreadsheet would run is neutralised")
	assert.Contains(t, records[1][2], "no subject ID, email or phone")
	assert.Equal(t, "not an address", records[2][0])
	assert.NotEmpty(t, records[2][2])
	testhelper.SiteRefusal(t, again, http.StatusBadRequest)
	testhelper.SiteRefusal(t, gone, http.StatusNotFound)
}

// One import of a Workspace runs at a time, and a running one is cancelled once: it is asked to
// stop, then stops at its next batch, cancelled.
func TestAContactImportRunsAloneAndIsCancelledOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := uploaded(t, owner, "email\nfirst@example.com\n")
	second := uploaded(t, owner, "email\nsecond@example.com\n")
	_, err := saveMapping(t, owner, first, mappingInput(t, first))
	require.NoError(t, err)
	_, err = saveMapping(t, owner, second, mappingInput(t, second))
	require.NoError(t, err)
	run := func(imp *siteapi.SiteContactImport) error {
		_, err := owner.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
		return err
	}
	cancel := func(imp *siteapi.SiteContactImport) (*siteapi.SiteContactImport, error) {
		return owner.SiteContactImportsCancel(ctx, siteapi.SiteContactImportsCancelParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	}

	require.NoError(t, run(first))
	alongside := run(second)
	asked, err := cancel(first)
	require.NoError(t, err)
	_, twice := cancel(first)
	_, notRunning := cancel(second)
	env.PerformEnqueuedJobs(t)
	ended, err := owner.SiteContactImportsGet(ctx, siteapi.SiteContactImportsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: first.ID})
	require.NoError(t, err)

	testhelper.SiteRefusal(t, alongside, http.StatusConflict)
	assert.False(t, asked.CancelRequestedAt.Null, "the stop is asked")
	assert.Equal(t, siteapi.ContactImportProgressStateRunning, asked.ProgressState)
	testhelper.SiteRefusal(t, twice, http.StatusConflict)
	testhelper.SiteRefusal(t, notRunning, http.StatusConflict)
	assert.Equal(t, siteapi.ContactImportProgressStateCancelled, ended.ProgressState)
	stopped := contactByEmail(t, env, "first@example.com")
	assert.Nil(t, stopped, "it stopped before its batch")
	require.NoError(t, run(second), "the next import runs once the first ended")
}

// An import acts as the Member who ran it: an Owner deactivating that Member while it runs stops it
// at its next batch, as removal does, with no Contact written and the report kept (ADR 0318).
func TestADeactivatedMembersContactImportEndsCancelledWritingNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, admin, "email\ndeactivated-import@example.com\n")
	_, err := saveMapping(t, admin, imp, mappingInput(t, imp))
	require.NoError(t, err)
	// test writes: running the import is the state under test: the Member is deactivated while it runs
	_, err = admin.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	// test writes: the Deactivation while the import runs is the operation under test
	_, err = owner.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t)
	ended, err := owner.SiteContactImportsGet(ctx, siteapi.SiteContactImportsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	written := contactByEmail(t, env, "deactivated-import@example.com")
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())

	assert.Equal(t, siteapi.ContactImportProgressStateCancelled, ended.ProgressState)
	assert.False(t, ended.EndedAt.Null, "the run ended")
	assert.Nil(t, written, "it stopped before its batch")
	assert.NotContains(t, recipients, fixtures.AdminAliceEmail, "no Notice goes to the Deactivated member")
}
