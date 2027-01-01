package contactsexport_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// session stands for the session token of the request that asks for an export and follows it.
const session = "a session token"

// export asks for the export of the Workspace's Contacts, or a Segment's, follows its link and reads
// the file.
func export(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, segmentID *int64, cols ...contactsexport.Column) [][]string {
	t.Helper()
	m := testhelper.Module[*contactsexport.Module](env)
	// test writes: Link is the operation under test: every caller asserts the file the link opens, its columns and its rows
	link, err := m.Link(t.Context(), s, contactsexport.LinkInput{SegmentID: segmentID, Columns: cols, Session: session})
	require.NoError(t, err)
	// test writes: Open is the operation under test: every caller asserts the file it streams
	d, err := m.Open(t.Context(), s, contactsexport.OpenInput{Token: link.Token, Session: session})
	require.NoError(t, err)
	var file bytes.Buffer
	for chunk, err := range d.Chunks {
		require.NoError(t, err)
		file.Write(chunk)
	}
	body, found := strings.CutPrefix(file.String(), "\xEF\xBB\xBF")
	require.True(t, found, "the file begins with a UTF-8 BOM")
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	require.NoError(t, err)
	return rows
}

// rowOf is the row whose email column holds the address, by header.
func rowOf(t *testing.T, rows [][]string, email string) map[string]string {
	t.Helper()
	header := rows[0]
	at := slices.Index(header, string(contactsexport.ColumnEmail))
	row, found := lo.Find(rows[1:], func(r []string) bool { return r[at] == email })
	require.True(t, found, "a row of %s", email)
	return lo.SliceToMap(lo.Range(len(header)), func(i int) (string, string) { return header[i], row[i] })
}

// A Channel is six columns, each headed by the Channel and its part.
func TestAChannelIsSixColumnsOfItsState(t *testing.T) {
	env := testhelper.Setup(t)

	rows := export(t, env, scoped.New(env.DB, fixtures.TyrellID), nil, contactsexport.ColumnEmail, contactsexport.ColumnSMSChannel)

	assert.Equal(t, []string{
		"email", "emailVerified", "sms.state", "sms.optedOutScopes", "sms.optedOutAt", "sms.suppressionReason", "sms.confirmation", "sms.confirmedAt",
	}, rows[0])
	emails := lo.Map(rows[1:], func(r []string, _ int) string { return r[0] })
	assert.ElementsMatch(t, []string{
		fixtures.TyrellMatrixCleanEmail, fixtures.TyrellMatrixSuppressedEmail, fixtures.TyrellMatrixUnsubEverythingEmail,
		fixtures.TyrellMatrixUnsubBroadcastsEmail, fixtures.TyrellMatrixUnsubAutomationEmail, fixtures.TyrellMatrixConfirmedEmail,
		fixtures.TyrellMatrixConfirmedSuppressedEmail,
	}, emails, "the header and each Contact of the matrix")
}

// A Destination opted out of Broadcasts and suppressed shows both: its state is the Suppression,
// and its scope and the time it stopped stand beside it.
func TestADestinationOptedOutAndSuppressedShowsBoth(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomOverlapID)

	rows := export(t, env, s, nil, contactsexport.ColumnEmail, contactsexport.ColumnEmailChannel)

	suppressed := rowOf(t, rows, fixtures.OverlapSuppressedEmail)
	assert.Equal(t, map[string]string{
		"email":                   fixtures.OverlapSuppressedEmail,
		"emailVerified":           "false",
		"email.state":             "suppressed",
		"email.optedOutScopes":    "broadcasts",
		"email.optedOutAt":        "2026-01-01T00:00:00Z",
		"email.suppressionReason": "bounce",
		"email.confirmation":      "",
		"email.confirmedAt":       "",
	}, suppressed)
	clean := rowOf(t, rows, fixtures.OverlapCleanEmail)
	assert.Equal(t, "may_receive", clean["email.state"])
	confirmed := rowOf(t, rows, fixtures.OverlapConfirmedSuppressedEmail)
	assert.Equal(t, "double_opt_in", confirmed["email.confirmation"])
	assert.Equal(t, "2026-01-01T00:00:00Z", confirmed["email.confirmedAt"])
}

// A Contact without a Destination on a Channel, whose Channel state is none, has empty cells there.
func TestAContactWithoutADestinationHasEmptyChannelCells(t *testing.T) {
	env := testhelper.Setup(t)

	rows := export(t, env, scoped.New(env.DB, fixtures.TyrellID), nil, contactsexport.ColumnEmail, contactsexport.ColumnSMSChannel)

	phoneless := rowOf(t, rows, fixtures.TyrellMatrixSuppressedEmail)
	assert.Equal(t, map[string]string{
		"email":                 fixtures.TyrellMatrixSuppressedEmail,
		"emailVerified":         "false",
		"sms.state":             "",
		"sms.optedOutScopes":    "",
		"sms.optedOutAt":        "",
		"sms.suppressionReason": "",
		"sms.confirmation":      "",
		"sms.confirmedAt":       "",
	}, phoneless)
}

// A Segment's export holds its members only.
func TestASegmentsExportHoldsItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	segment := int64(fixtures.SegmentTyrellTextableID)

	rows := export(t, env, scoped.New(env.DB, fixtures.TyrellID), &segment, contactsexport.ColumnEmail)

	assert.Equal(t, [][]string{{"email", "emailVerified"}, {fixtures.TyrellMatrixConfirmedEmail, "false"}}, rows)
}

// A cell a spreadsheet would run is written with a leading apostrophe.
func TestACellASpreadsheetWouldRunIsNeutralised(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomFormulasID)

	rows := export(t, env, s, nil, contactsexport.ColumnEmail, contactsexport.ColumnFirstName)

	formula := rowOf(t, rows, fixtures.FormulasHyperlinkEmail)
	assert.Equal(t, `'=HYPERLINK("http://evil.test")`, formula["firstName"])
}

func TestExportShowsEveryDigitOfANumericField(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	// test writes: the exported values must survive the write and the CSV read unchanged.
	_, err := testhelper.Module[*contacts.Module](env).Upsert(t.Context(), s, createdvia.API, contacts.UpsertInput{
		Email: new(fixtures.ContactBobEmail), CustomFields: map[string]any{"crm_id": json.Number("9007199254740993"), "balance": json.Number("1234567890.123456789")},
	})
	require.NoError(t, err)
	rows := export(t, env, s, nil, contactsexport.ColumnEmail, contactsexport.ColumnCustomFields)
	bob := rowOf(t, rows, fixtures.ContactBobEmail)
	assert.Equal(t, "9007199254740993", bob["customFields.crm_id"])
	assert.Equal(t, "1234567890.123456789", bob["customFields.balance"])
}
