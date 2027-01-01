package site_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// An import says which addresses are verified (ADR 0428): by a column, or else by the Member's one
// answer for the file.

// verifiedColumn is the column saying whether a row's address is verified, yes meaning one of values.
func verifiedColumn(values ...string) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportEmailVerifiedColumnInputContactImportColumnInputSum(siteapi.ContactImportEmailVerifiedColumnInput{
		Kind: siteapi.ContactImportEmailVerifiedColumnInputKindEmailVerified, Values: values,
	})}
}

// savedVerified is the column saying whether a row's address is verified as an import keeps it, yes
// meaning one of values.
func savedVerified(values ...string) csvimport.Column {
	return csvimport.Column{Kind: csvimport.KindEmailVerified, Fact: &csvimport.Fact{Values: values}}
}

// answered gives the Member's answer for the file.
func answered(verified bool) func(in *contactimports.MappingInput) {
	return func(in *contactimports.MappingInput) {
		in.Mapping.EmailVerified = &csvimport.VerifiedAnswer{Verified: verified}
	}
}

// verifiedVia is how the address of Acme's Contact of email was verified, "" when it is not.
func verifiedVia(t *testing.T, env *testhelper.TestEnv, email string) emailverifiedvia.Via {
	t.Helper()
	c := contactByEmail(t, env, email)
	require.NotNil(t, c, email)
	if v := contacts.VerificationOf(c); v != nil {
		return v.Via
	}
	return ""
}

func TestSiteContactImportsRunVerifiesTheAddressesAColumnSaysAre(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,checked\n"+
		"yes@column.example.com, YES \n"+
		"one@column.example.com,1\n"+
		"no@column.example.com,no\n"+
		"blank@column.example.com,\n", mappedColumns(savedEmail, savedVerified("yes", "1")))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 0, done.Import.Dropped)
	yes, one := verifiedVia(t, env, "yes@column.example.com"), verifiedVia(t, env, "one@column.example.com")
	no, blank := verifiedVia(t, env, "no@column.example.com"), verifiedVia(t, env, "blank@column.example.com")
	assert.Equal(t, emailverifiedvia.Import, yes)
	assert.Equal(t, emailverifiedvia.Import, one)
	assert.Empty(t, no)
	assert.Empty(t, blank)
}

func TestSiteContactImportsRunVerifiesTheAddressesTheAnswerSaysAre(t *testing.T) {
	for name, tc := range map[string]struct {
		answer bool
		via    emailverifiedvia.Via
	}{
		"yes": {answer: true, via: emailverifiedvia.Import},
		"no":  {answer: false, via: ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nwhole@answer.example.com\n", answered(tc.answer))
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			_, err := john.SiteContactImportsRun(t.Context(), params)

			require.NoError(t, err)
			endedImport(t, env, imp)
			via := verifiedVia(t, env, "whole@answer.example.com")
			assert.Equal(t, tc.via, via)
		})
	}
}

// The import keeps what was answered and who answered.
func TestSiteContactImportsSaveMappingKeepsTheAnswerAndWhoGaveIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nkept@answer.example.com\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn())
	form.EmailVerified = siteapi.NewNilBool(true)

	saved, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilBool(true), saved.Mapping.EmailVerified)
	assert.Equal(t, siteapi.NewNilString(fixtures.OwnerJohnName), saved.EmailVerifiedAnsweredBy)
}

// The answer stays the Member's who gave it when another saves the mapping with it unchanged, and
// becomes the other's when they change it. It belongs to the column of addresses it was given for: saved
// again for another column, it is the saver's, though it says the same.
func TestSiteContactImportsSaveMappingByAnotherMemberKeepsWhoGaveTheAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		answer       bool
		columns      []siteapi.ContactImportColumnInput
		answeredBy   string
		membershipID int64
	}{
		"unchanged": {
			answer: true, columns: []siteapi.ContactImportColumnInput{emailColumn(), skipImportColumn()},
			answeredBy: fixtures.OwnerJohnName, membershipID: fixtures.AcmeOwnerMembershipID,
		},
		"changed": {
			answer: false, columns: []siteapi.ContactImportColumnInput{emailColumn(), skipImportColumn()},
			answeredBy: fixtures.AdminAliceName, membershipID: fixtures.AcmeAdminMembershipID,
		},
		"of another column": {
			answer: true, columns: []siteapi.ContactImportColumnInput{skipImportColumn(), emailColumn()},
			answeredBy: fixtures.AdminAliceName, membershipID: fixtures.AcmeAdminMembershipID,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			alice := env.SiteActor(t, fixtures.AdminAliceEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,work\nhome@moved.example.com,work@moved.example.com\n",
				answered(true), mappedColumns(savedEmail, csvimport.Column{Kind: csvimport.KindIgnore}))
			params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
			form := fakeImportMappingForm(gofakeit.New(1), tc.columns...)
			form.EmailVerified = siteapi.NewNilBool(tc.answer)

			saved, err := alice.SiteContactImportsSaveMapping(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewNilString(tc.answeredBy), saved.EmailVerifiedAnsweredBy)
			kept := readImport(t, env, imp)
			assert.Equal(t, tc.membershipID, kept.Mapping.EmailVerified.MembershipID)
		})
	}
}

// A file of addresses is not mapped until the Member answers whether they are verified; the run of a
// mapping with no answer is refused too (contactimports TestAReadyImportWithNoAnswerDoesNotRun).
func TestSiteContactImportsSaveMappingNeedsAnAnswerForAFileOfAddresses(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nunanswered@answer.example.com\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn())
	form.EmailVerified = siteapi.NilBool{Null: true}

	_, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "emailVerified")
}

// The answer is not kept where nothing asks for it: in a file without addresses, and where a column,
// which wins over it, says which are verified.
func TestSiteContactImportsSaveMappingDropsAnAnswerNothingAsksFor(t *testing.T) {
	phone := siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportKeyColumnInputContactImportColumnInputSum(siteapi.ContactImportKeyColumnInput{
		Kind: siteapi.ContactImportKeyColumnInputKindKey, Key: siteapi.ContactImportKeyPhone,
	})}
	for name, columns := range map[string][]siteapi.ContactImportColumnInput{
		"no addresses":      {phone, skipImportColumn()},
		"a verified column": {emailColumn(), verifiedColumn("yes")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "a,b\nunasked@answer.example.com,no\n")
			params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
			form := fakeImportMappingForm(gofakeit.New(1), columns...)
			form.EmailVerified = siteapi.NewNilBool(true)

			saved, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

			require.NoError(t, err)
			assert.True(t, saved.Mapping.EmailVerified.Null)
			assert.True(t, saved.EmailVerifiedAnsweredBy.Null)
		})
	}
}

// The column that says which addresses are verified comes once.
func TestSiteContactImportsSaveMappingRefusesASecondVerifiedColumn(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,a,b\nann@once.example.com,1,1\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn(), verifiedColumn("1"), verifiedColumn("1"))

	_, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "columns[2]")
}

// A row that says no, by the column or the answer, takes no verified address back; a column's no wins
// over a yes for the file.
func TestSiteContactImportsRunLeavesAnAddressARowSaysIsNotVerified(t *testing.T) {
	for name, tc := range map[string]struct {
		email  string
		column csvimport.Column
		answer bool
		via    emailverifiedvia.Via
	}{
		"a verified address, by a column":    {email: fixtures.ContactExportSubjectEmail, column: savedVerified("yes"), via: emailverifiedvia.Server},
		"a verified address, by the answer":  {email: fixtures.ContactExportSubjectEmail, column: csvimport.Column{Kind: csvimport.KindIgnore}, via: emailverifiedvia.Server},
		"a new address, whatever the answer": {email: "unchecked@column.example.com", column: savedVerified("yes"), answer: true, via: ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,checked\n"+tc.email+",no\n",
				answered(tc.answer), mappedColumns(savedEmail, tc.column))
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			_, err := john.SiteContactImportsRun(t.Context(), params)

			require.NoError(t, err)
			done := endedImport(t, env, imp)
			assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
			via := verifiedVia(t, env, tc.email)
			assert.Equal(t, tc.via, via)
		})
	}
}

// verifiedWithoutAddressFile is a file whose rows say their address is verified and have none.
const verifiedWithoutAddressFile = "email,phone,checked\n,+14155550189,yes\nnot-an-address,+14155550190,yes\n,+14155550191,no\n"

// A yes on a row with no address is a value the import cannot use: it is dropped and reported, the
// preview saying so as the run does.
func TestSiteContactImportsPreviewDropsTheYesOfARowWithNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, verifiedWithoutAddressFile, mappedColumns(savedEmail, savedPhone, savedVerified("yes")))
	params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	preview, err := john.SiteContactImportsPreview(t.Context(), params)

	require.NoError(t, err)
	refused := lo.Map(preview.Rows, func(r siteapi.ContactImportPreviewRow, _ int) bool { return !r.Refusal.Null })
	assert.Equal(t, []bool{false, false, false}, refused)
	dropped := lo.Map(preview.Rows, func(r siteapi.ContactImportPreviewRow, _ int) []siteapi.ContactImportIssueReason {
		return issueReasons(r.Dropped)
	})
	assert.Equal(t, [][]siteapi.ContactImportIssueReason{
		{siteapi.ContactImportIssueReasonNoDestination},
		{siteapi.ContactImportIssueReasonNotEmail, siteapi.ContactImportIssueReasonNoDestination},
		{},
	}, dropped)
}

func TestSiteContactImportsRunDropsTheYesOfARowWithNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, verifiedWithoutAddressFile, mappedColumns(savedEmail, savedPhone, savedVerified("yes")))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 3, done.Import.Created)
	assert.Equal(t, 3, done.Import.Dropped)
}

// A file imported as history records email.verified and starts no Automation; the same file taken
// as new sign-ups starts what a sign-up starts.
func TestSiteContactImportsRunStartsAnAutomationOfAVerifiedAddressOnlyAsANewSignUp(t *testing.T) {
	for name, tc := range map[string]struct {
		asNewSignUps bool
		evaluated    []string
	}{
		"history":      {asNewSignUps: false, evaluated: []string{}},
		"new sign-ups": {asNewSignUps: true, evaluated: []string{"email.verified"}},
	} {
		t.Run(name, func(t *testing.T) {
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
			t.Cleanup(receiver.Close)
			env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\nmoved@history.example.com\n",
				answered(true), func(in *contactimports.MappingInput) { in.AsNewSignUps = tc.asNewSignUps })
			params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

			_, err := john.SiteContactImportsRun(t.Context(), params)

			require.NoError(t, err)
			endedImport(t, env, imp)
			verified := lo.Filter(env.StoredEvents(t, "email.verified"), func(e *ent.Event, _ int) bool { return e.WorkspaceID == fixtures.AcmeID })
			history := lo.Map(verified, func(e *ent.Event, _ int) bool { return events.WasHistory(e) })
			assert.Equal(t, []bool{!tc.asNewSignUps}, history)
			evaluated := lo.Uniq(lo.FilterMap(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(e *ent.Event, _ int) (string, bool) {
				return e.Action, e.Action == "email.verified"
			}))
			assert.Equal(t, tc.evaluated, evaluated)
		})
	}
}

// The export says which addresses are verified, and the import of it proposes the column, so that
// the fact is kept with no answer to give.
func TestSiteContactImportsRunOfAnExportKeepsWhichAddressesAreVerified(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	imp := readyImport(t, env, fixtures.GlobexOwnerMembershipID, acmeExport(t, env), withConsentEvidence)
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.GlobexID), ImportID: eid(imp.Import.ID)}

	_, err := jane.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	require.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	globex, _ := globexStates(t, env)
	subject := contacts.VerificationOf(globex[fixtures.ContactExportSubjectEmail])
	texter := contacts.VerificationOf(globex[fixtures.ContactTexterEmail])
	assert.NotNil(t, subject, "verified in Acme")
	assert.Nil(t, texter, "not verified in Acme")
}

// The import's Audit entry keeps the answer for the file and who gave it.
func TestSiteContactImportsRunAuditKeepsTheAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\naudited@answer.example.com\n", answered(true))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	answers := lo.Map(importAudits(t, env), func(e *events.AuditEntry, _ int) []any {
		return []any{e.Diff["emailVerified"], e.Diff["emailVerifiedAnsweredBy"]}
	})
	assert.Equal(t, [][]any{{true, fixtures.OwnerJohnName}}, answers)
}

// A yes to an import that only adds new Contacts verifies the new ones and leaves a known one as it was.
func TestSiteContactImportsRunThatOnlyAddsNewVerifiesNewContactsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\n"+fixtures.ContactTexterEmail+"\nfresh@addnew.example.com\n",
		answered(true), func(in *contactimports.MappingInput) { in.OnlyAddNew = true })
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	known := verifiedVia(t, env, fixtures.ContactTexterEmail)
	fresh := verifiedVia(t, env, "fresh@addnew.example.com")
	assert.Empty(t, known)
	assert.Equal(t, emailverifiedvia.Import, fresh)
}

// A row that finds its Contact by the subject ID verifies the address it names.
func TestSiteContactImportsRunVerifiesTheAddressOfARowMatchedByAnotherKey(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "subjectId,email\njob-anon,given@subject.example.com\n", answered(true))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 1, done.Import.Updated)
	via := verifiedVia(t, env, "given@subject.example.com")
	assert.Equal(t, emailverifiedvia.Import, via)
}

// An address only a Captured message's click verified is not a Verified address outside captured
// sends, so the export says false.
func TestSiteContactCsvExportsDownloadSaysAnAddressClickedInACapturedMessageIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail}})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	owen := byEmail(t, csvExportRows(t, file), fixtures.ContactOptedOutOfBroadcastsEmail)
	assert.Equal(t, "false", owen["emailVerified"])
}

func TestSiteContactImportsRunReplacesTheMarkOfACapturedClick(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email\n"+fixtures.ContactOptedOutOfBroadcastsEmail+"\n", answered(true))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	endedImport(t, env, imp)
	verification := contacts.VerificationOf(contactByEmail(t, env, fixtures.ContactOptedOutOfBroadcastsEmail))
	require.NotNil(t, verification)
	assert.Equal(t, emailverifiedvia.Import, verification.Via)
	assert.False(t, verification.Captured)
}
