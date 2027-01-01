package site_test

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// csvExportLink asks for a CSV export of Contacts and returns the token of its link. The link is
// bound to the session token that asked for it, so a test that follows it holds one token
// (SiteWithToken): SiteActor mints a token per request, and two requests either side of a second
// carry different ones.
func csvExportLink(t *testing.T, c *siteapi.Client, in siteapi.SiteContactCsvExportInput) string {
	t.Helper()
	return csvExportLinkIn(t, c, fixtures.AcmeID, in)
}

// csvExportLinkIn is csvExportLink in the Workspace of workspaceID.
func csvExportLinkIn(t *testing.T, c *siteapi.Client, workspaceID int64, in siteapi.SiteContactCsvExportInput) string {
	t.Helper()
	// test writes: starting the CSV export is the operation under test: every caller asserts the link, its use, its lapse, its audit entry or the file it serves
	link, err := c.SiteContactCsvExportsCreate(t.Context(), &in, siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
	assert.Equal(t, "/ui/workspaces/"+testhelper.ID(workspaceID)+"/csv-exports", path.Dir(link.URL), "the link is a path of /ui")
	return path.Base(link.URL)
}

// followCSVExport follows the link of a CSV export.
func followCSVExport(t *testing.T, c *siteapi.Client, token string) (*siteapi.SiteContactCsvExportsDownloadOKHeaders, error) {
	t.Helper()
	return followCSVExportIn(t, c, fixtures.AcmeID, token)
}

// followCSVExportIn is followCSVExport in the Workspace of workspaceID.
func followCSVExportIn(t *testing.T, c *siteapi.Client, workspaceID int64, token string) (*siteapi.SiteContactCsvExportsDownloadOKHeaders, error) {
	t.Helper()
	return c.SiteContactCsvExportsDownload(t.Context(), siteapi.SiteContactCsvExportsDownloadParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), Token: token})
}

// csvExportRows reads the streamed file: one BOM, then the records.
func csvExportRows(t *testing.T, res *siteapi.SiteContactCsvExportsDownloadOKHeaders) [][]string {
	t.Helper()
	assert.Contains(t, res.ContentDisposition, "attachment")
	assert.Contains(t, res.ContentDisposition, ".csv")
	body, err := io.ReadAll(res.Response.Data)
	require.NoError(t, err)
	file, found := strings.CutPrefix(string(body), "\xEF\xBB\xBF")
	require.True(t, found, "the file begins with a UTF-8 BOM")
	rows, err := csv.NewReader(strings.NewReader(file)).ReadAll()
	require.NoError(t, err)
	return rows
}

// byEmail is the row of the file whose email column holds the address.
func byEmail(t *testing.T, rows [][]string, email string) map[string]string {
	t.Helper()
	header := rows[0]
	at := slices.Index(header, "email")
	require.GreaterOrEqual(t, at, 0, "the file has an email column")
	row, found := lo.Find(rows[1:], func(r []string) bool { return r[at] == email })
	require.True(t, found, "a row of %s", email)
	return lo.SliceToMap(lo.Range(len(header)), func(i int) (string, string) { return header[i], row[i] })
}

// A Segment's export is a CSV file of its members with the chosen columns, in their order: the
// attributes under the contract's names, a column per Custom field, and the Tags as one record.
func TestContactCsvExportOfASegmentHasTheChosenColumns(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID)),
		Columns: []siteapi.ContactCsvColumn{
			siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnFirstName, siteapi.ContactCsvColumnBirthday,
			siteapi.ContactCsvColumnCustomFields, siteapi.ContactCsvColumnTags, siteapi.ContactCsvColumnEmail,
		},
	})
	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)

	header := rows[0]
	assert.Equal(t, []string{"email", "emailVerified", "firstName", "birthday"}, header[:4], "the columns in the order chosen, a repeated one once")
	assert.Equal(t, "tags", header[len(header)-1])
	assert.Subset(t, header, []string{"customFields.plan", "customFields.courses_completed", "customFields.is_trial"})
	liam := byEmail(t, rows, "liam.python@codebasics.dev")
	assert.Equal(t, "Liam", liam["firstName"])
	assert.Equal(t, "1994-03-14", liam["birthday"])
	assert.Equal(t, "pro", liam["customFields.plan"])
	assert.Equal(t, "3", liam["customFields.courses_completed"])
	assert.Equal(t, "false", liam["customFields.is_trial"])
	plans := lo.Map(rows[1:], func(r []string, _ int) string { return r[slices.Index(header, "customFields.plan")] })
	assert.NotEmpty(t, plans)
	assert.Equal(t, []string{"pro"}, lo.Uniq(plans), "only the Segment's members")
}

func TestContactCsvExportNamesWhatEachContactWasCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnCreatedVia},
	})
	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)

	alice := byEmail(t, rows, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"email", "emailVerified", "createdVia"}, rows[0], "the address brings whether it is verified")
	assert.Equal(t, "manual", alice["createdVia"])
}

// Without a Segment the export is every Contact of the Workspace; a Contact's Tags are one CSV
// record of their names.
func TestContactCsvExportOfAllContactsHasEachContact(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnSubjectID, siteapi.ContactCsvColumnTags},
	})
	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)

	subject := byEmail(t, rows, fixtures.ContactExportSubjectEmail)
	assert.Equal(t, "user:export-subject", subject["subjectId"])
	assert.Equal(t, "newsletter,vip", subject["tags"])
	liam := byEmail(t, rows, "liam.python@codebasics.dev")
	assert.NotEmpty(t, liam, "a Contact of no Segment in particular")
}

// The link works once.
func TestContactCsvExportLinkWorksOnce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})
	_, err := followCSVExport(t, owner, token)
	require.NoError(t, err)

	_, err = followCSVExport(t, owner, token)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The link works only for the session that asked for it: the same User signed in elsewhere is
// refused.
func TestContactCsvExportLinkIsForItsSession(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})
	elsewhere := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, func(c *apiauth.SessionClaims) {
		c.IssuedAt = jwt.NewNumericDate(clock.Now().Add(-time.Hour))
	}))

	_, err := followCSVExport(t, elsewhere, token)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = followCSVExport(t, owner, token)
	require.NoError(t, err, "the refusal did not spend the link")
}

// The link lapses a minute after it is issued.
func TestContactCsvExportLinkLapsesAfterAMinute(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	early := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})
	late := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})

	clock.Advance(59 * time.Second)
	_, err := followCSVExport(t, owner, early)
	require.NoError(t, err, "within the minute")

	clock.Advance(time.Second)
	_, err = followCSVExport(t, owner, late)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The bulk export is the Permission contacts:export: a plain member can neither ask for it nor
// follow a link.
func TestContactCsvExportIsForOwnersAndAdmins(t *testing.T) {
	env := testhelper.Setup(t)
	token := csvExportLink(t, env.SiteActor(t, fixtures.AdminAliceEmail), siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}},
		siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))

	_, err = followCSVExport(t, member, token)
	refused = testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
}

// An export of a Segment the Workspace does not have is not found; one of no column is refused at
// its columns, which the frontend's export form shows under them. The contract's minItems refuses
// the empty list before the module does, as a 400 naming the field.
func TestContactCsvExportRefusesAnUnknownSegmentAndNoColumn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	_, err := owner.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentTyrellTextableID)),
		Columns:   []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	}, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "another Workspace's Segment")

	// The typed client refuses an empty list itself, so the body is sent as it is.
	raw := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RawBody(`{"columns":[]}`)))
	_, err = raw.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}}, params)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "columns")
}

// Following the link records one contact.export entry naming the Segment, the columns and the
// rows, before the first row leaves; asking for the link records nothing.
func TestContactCsvExportIsAuditedAsItStarts(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID)),
		Columns:   []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnEmailChannel},
	})
	asked := exportEntries(t, env)
	require.Empty(t, asked)

	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	entries := exportEntries(t, env)
	rows := csvExportRows(t, res)

	targetIDs := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.SegmentProPlanID, 10)}, targetIDs)
	e := entries[0]
	assert.Equal(t, "segment", e.TargetType)
	assert.Equal(t, "Pro & team members", e.TargetName)
	assert.Equal(t, "John", e.Actor.Name)
	assert.ElementsMatch(t, []any{"email", "emailChannel"}, e.Diff["columns"])
	at := slices.Index(rows[0], "email")
	exported := lo.Map(lo.Drop(rows, 1), func(row []string, _ int) string { return row[at] })
	assert.ElementsMatch(t, proPlanEmails, exported, "the Segment's members")
	assert.EqualValues(t, 13, e.Diff["rows"], "the rows of the file: the thirteen members")
}

// An export of Contacts chosen in the list holds those of them the Workspace has, and its Audit entry
// counts them.
func TestContactCsvExportOfChosenContactsHoldsThoseAlone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		ContactIds: contactIDs(fixtures.ContactAliceID, fixtures.ContactTexterID, fixtures.ContactGlobexID),
		Columns:    []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	})

	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)
	entries := exportEntries(t, env)
	counted := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return fmt.Sprint(e.Diff["rows"]) })

	assert.ElementsMatch(t, [][]string{{"email", "emailVerified"}, {fixtures.ContactAliceEmail, "true"}, {fixtures.ContactTexterEmail, "false"}}, rows)
	assert.Equal(t, []string{"2"}, counted, "the rows of the file")
}

// A choice of nobody is refused: it is never the export of everybody.
func TestContactCsvExportRefusesAnEmptyChoice(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: starting the CSV export is the operation under test: its refusal is asserted
	_, err := owner.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{
		ContactIds: []siteapi.EntityID{}, Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	}, siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// proPlanEmails are the addresses of the members of the Segment Pro & team members: Acme's
// Contacts whose plan is pro (contacts.yml).
var proPlanEmails = []string{
	"liam.python@codebasics.dev", "ava.devops@codebasics.dev", "sophia.python@codebasics.dev",
	"lucas.devops@codebasics.dev", "logan.python@codebasics.dev", "harper.devops@codebasics.dev",
	"evelyn.python@codebasics.dev", "matthew.devops@codebasics.dev", "henry.python@codebasics.dev",
	"grace.devops@codebasics.dev", "chloe.python@codebasics.dev", "leo.devops@codebasics.dev",
	fixtures.ContactExportSubjectEmail,
}

// exportEntries are the contact.export Audit entries the test queued.
func exportEntries(t *testing.T, env *testhelper.TestEnv) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.ContactExport
	})
}

// The one-Contact export is audited too, naming the Contact.
func TestSiteContactsExportIsAudited(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteContactDataExportsCreate(t.Context(), siteapi.SiteContactDataExportsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)})
	require.NoError(t, err)
	entries := exportEntries(t, env)

	targetIDs := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.ContactExportSubjectID, 10)}, targetIDs)
	assert.Equal(t, "contact", entries[0].TargetType)
	assert.Equal(t, "John", entries[0].Actor.Name)
}

// The WhatsApp column of the export is the Channel's six, as every other Channel's.
func TestContactCsvExportHasTheWhatsAppColumn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnWhatsappChannel},
	})
	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)
	texter := byEmail(t, rows, fixtures.ContactTexterEmail)

	assert.Equal(t, []string{"email", "emailVerified", "whatsapp.state", "whatsapp.optedOutScopes", "whatsapp.optedOutAt", "whatsapp.suppressionReason", "whatsapp.confirmation", "whatsapp.confirmedAt"}, rows[0])
	assert.Equal(t, "needs_confirmation", texter["whatsapp.state"])
}

// The email column of the export writes an unverified address as its own state (ADR 0428).
func TestContactCsvExportWritesAnUnverifiedAddressAsItsOwnState(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.VantageOwnerVeraEmail, nil))

	token := csvExportLinkIn(t, owner, fixtures.VantageID, siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnEmailChannel},
	})
	res, err := followCSVExportIn(t, owner, fixtures.VantageID, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)
	unverified, reachable := byEmail(t, rows, fixtures.VantageUnconfirmedEmail), byEmail(t, rows, fixtures.VantageReachableEmail)

	assert.Equal(t, "not_verified", unverified["email.state"])
	assert.Equal(t, "may_receive", reachable["email.state"])
}
