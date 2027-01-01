package site_test

import (
	"encoding/csv"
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

	"github.com/getsphericon/sphericon/ent/downloadlink"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// preparedCSVExport asks for a CSV export of the Workspace's Contacts and returns the address of its
// one-time link. Only the session in the input follows it, so the test's actor holds that one token
// (SiteWithToken): SiteActor mints a token per request.
func preparedCSVExport(t *testing.T, env *testhelper.TestEnv, workspaceID int64, in contactsexport.LinkInput) siteapi.SiteContactCsvExportsDownloadParams {
	t.Helper()
	// test writes: a state no row can hold: a one-time link is bound to the session the calling test minted
	link, err := testhelper.Module[*contactsexport.Module](env).Link(t.Context(), scoped.New(env.DB, workspaceID), in)
	require.NoError(t, err)
	return siteapi.SiteContactCsvExportsDownloadParams{WorkspaceID: eid(workspaceID), Token: link.Token}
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

// Asking for an export answers with its link, a path of /ui, and records nothing yet.
func TestSiteContactCsvExportsCreateAnswersWithTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}}

	link, err := john.SiteContactCsvExportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, applink.At(paths.Site, "workspaces", testhelper.ID(fixtures.AcmeID), "csv-exports").String(), path.Dir(link.URL))
	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactExport)
	assert.Empty(t, recorded)
}

// A Segment's export is a CSV file of its members with the chosen columns, in their order: the
// attributes under the contract's names, a column per Custom field, and the Tags as one record.
func TestSiteContactCsvExportsDownloadOfASegmentHasTheChosenColumns(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session:   session,
		SegmentID: new(int64(fixtures.SegmentProPlanID)),
		Columns: []contactsexport.Column{
			contactsexport.ColumnEmail, contactsexport.ColumnFirstName, contactsexport.ColumnBirthday,
			contactsexport.ColumnCustomFields, contactsexport.ColumnTags, contactsexport.ColumnEmail,
		},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	header := rows[0]
	assert.Equal(t, []string{"email", "emailVerified", "firstName", "birthday"}, header[:4], "the columns in the order chosen, a repeated one once")
	assert.Equal(t, "tags", header[len(header)-1])
	assert.Subset(t, header, []string{"customFields.plan", "customFields.courses_completed", "customFields.is_trial"})
	liam := byEmail(t, rows, fixtures.ContactLiamEmail)
	assert.Equal(t, "Liam", liam["firstName"])
	assert.Equal(t, "1994-03-14", liam["birthday"])
	assert.Equal(t, "pro", liam["customFields.plan"])
	assert.Equal(t, "3", liam["customFields.courses_completed"])
	assert.Equal(t, "false", liam["customFields.is_trial"])
	emails := exportedEmails(rows)
	assert.ElementsMatch(t, proPlanEmails, emails, "only the Segment's members")
}

func TestSiteContactCsvExportsDownloadNamesWhatEachContactWasCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnCreatedVia},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	alice := byEmail(t, rows, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"email", "emailVerified", "createdVia"}, rows[0], "the address brings whether it is verified")
	assert.Equal(t, "manual", alice["createdVia"])
}

// Without a Segment the export is every Contact of the Workspace; a Contact's Tags are one CSV
// record of their names.
func TestSiteContactCsvExportsDownloadOfAllContactsHasEachContact(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnSubjectID, contactsexport.ColumnTags},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	subject := byEmail(t, rows, fixtures.ContactExportSubjectEmail)
	assert.Equal(t, "user:export-subject", subject["subjectId"])
	assert.Equal(t, "newsletter,vip", subject["tags"])
	emails := exportedEmails(rows)
	assert.Contains(t, emails, fixtures.ContactBobEmail, "a Contact of no Segment in particular")
}

// The link works once.
func TestSiteContactCsvExportsDownloadRefusesAUsedLink(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})
	// test writes: a sequence under test: the first use of the link is what the request is refused for
	_, err := testhelper.Module[*contactsexport.Module](env).Open(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		contactsexport.OpenInput{Token: params.Token, Session: session})
	require.NoError(t, err)

	_, err = john.SiteContactCsvExportsDownload(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The link works only for the session that asked for it: the same User signed in elsewhere is
// refused, and the refusal does not spend the link.
func TestSiteContactCsvExportsDownloadIsForTheSessionThatAsked(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})
	elsewhere := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, func(c *apiauth.SessionClaims) {
		c.IssuedAt = jwt.NewNumericDate(c.IssuedAt.Add(-time.Hour))
	}))

	_, err := elsewhere.SiteContactCsvExportsDownload(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := env.Unscoped.DownloadLink.Query().Where(downloadlink.TokenHash(credentials.HashSecret(params.Token))).ExistX(t.Context())
	assert.True(t, kept, "the link is not spent")
}

// The link works for a minute after it is issued.
func TestSiteContactCsvExportsDownloadWithinTheMinute(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})
	clock.Advance(59 * time.Second)

	_, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
}

func TestSiteContactCsvExportsDownloadRefusesALinkAMinuteOld(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})
	clock.Advance(time.Minute)

	_, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The bulk export is the Permission contacts:export: a plain member can neither ask for it nor
// follow a link, and is told why.
func TestSiteContactCsvExportsCreateIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}}

	_, err := mary.SiteContactCsvExportsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refusal))
}

func TestSiteContactCsvExportsDownloadIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.MemberMaryEmail, nil)
	mary := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})

	_, err := mary.SiteContactCsvExportsDownload(t.Context(), params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refusal))
}

func TestSiteContactCsvExportsCreateFindsNoSegmentOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactCsvExportInput{
		SegmentID: siteapi.NewOptEntityID(eid(fixtures.SegmentTyrellTextableID)),
		Columns:   []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	}

	_, err := john.SiteContactCsvExportsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A choice of nobody is refused: it is never the export of everybody.
func TestSiteContactCsvExportsCreateRefusesAChoiceOfNobody(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactCsvExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactCsvExportInput{
		ContactIds: []siteapi.EntityID{}, Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	}

	_, err := john.SiteContactCsvExportsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Following the link records one contact.export entry naming the Segment, the columns and the
// rows, before the first row leaves.
func TestSiteContactCsvExportsDownloadIsAuditedAsItStarts(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, SegmentID: new(int64(fixtures.SegmentProPlanID)),
		Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnEmailChannel},
	})

	_, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactExport)
	targetIDs := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.SegmentProPlanID, 10)}, targetIDs)
	assert.Equal(t, "segment", entries[0].TargetType)
	assert.Equal(t, fixtures.SegmentProPlanName, entries[0].TargetName)
	assert.Equal(t, "John", entries[0].Actor.Name)
	assert.ElementsMatch(t, []any{"email", "emailChannel"}, entries[0].Diff["columns"])
	assert.InDelta(t, 13, entries[0].Diff["rows"], 0, "the rows of the file: the thirteen members")
}

// An export of Contacts chosen in the list holds those of them the Workspace has, and its Audit entry
// counts them.
func TestSiteContactCsvExportsDownloadOfChosenContactsHoldsThoseAlone(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session:   session,
		Selection: contacts.Selection{ContactIDs: []int64{fixtures.ContactAliceID, fixtures.ContactTexterID, fixtures.ContactGlobexID}},
		Columns:   []contactsexport.Column{contactsexport.ColumnEmail},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	assert.ElementsMatch(t, [][]string{{"email", "emailVerified"}, {fixtures.ContactAliceEmail, "true"}, {fixtures.ContactTexterEmail, "false"}}, rows)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactExport)
	counted := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["rows"] })
	assert.Equal(t, []any{float64(2)}, counted, "the rows of the file")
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

// exportedEmails are the addresses of the file's Contacts, in its order.
func exportedEmails(rows [][]string) []string {
	at := slices.Index(rows[0], "email")
	return lo.Map(rows[1:], func(row []string, _ int) string { return row[at] })
}

// The one-Contact export is audited too, naming the Contact.
func TestSiteContactDataExportsCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactExportSubjectID)}

	_, err := john.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactExport)
	targetIDs := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{strconv.FormatInt(fixtures.ContactExportSubjectID, 10)}, targetIDs)
	assert.Equal(t, "contact", entries[0].TargetType)
	assert.Equal(t, "John", entries[0].Actor.Name)
}

// The WhatsApp column of the export is the Channel's six, as every other Channel's.
func TestSiteContactCsvExportsDownloadHasTheWhatsAppColumn(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnWhatsAppChannel},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	texter := byEmail(t, rows, fixtures.ContactTexterEmail)
	assert.Equal(t, []string{"email", "emailVerified", "whatsapp.state", "whatsapp.optedOutScopes", "whatsapp.optedOutAt", "whatsapp.suppressionReason", "whatsapp.confirmation", "whatsapp.confirmedAt"}, rows[0])
	assert.Equal(t, "needs_confirmation", texter["whatsapp.state"])
}
