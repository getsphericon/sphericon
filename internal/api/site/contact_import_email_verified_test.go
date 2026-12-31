package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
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

// answered is in with the Member's answer for the file.
func answered(in *siteapi.ContactImportMappingInput, verified bool) *siteapi.ContactImportMappingInput {
	in.EmailVerified = siteapi.NewNilBool(verified)
	return in
}

// answerer is the Membership kept as the one that answered for the file of Acme's import.
func answerer(t *testing.T, env *testhelper.TestEnv, imp *siteapi.SiteContactImport) int64 {
	t.Helper()
	view, err := testhelper.Module[*contactimports.Module](env).Get(t.Context(), env.DB.Scoped(fixtures.AcmeID), testhelper.Key(imp.ID))
	require.NoError(t, err)
	require.NotNil(t, view.Mapping.EmailVerified)
	return view.Mapping.EmailVerified.MembershipID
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

func TestAColumnSaysWhichAddressesOfAnImportAreVerified(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,checked\n"+
		"yes@column.example.com, YES \n"+
		"one@column.example.com,1\n"+
		"no@column.example.com,no\n"+
		"blank@column.example.com,\n")
	in := mappingInput(t, imp)
	in.Columns[1] = verifiedColumn("yes", "1")

	done := runImport(t, env, owner, imp, in)

	yes, one := verifiedVia(t, env, "yes@column.example.com"), verifiedVia(t, env, "one@column.example.com")
	no, blank := verifiedVia(t, env, "no@column.example.com"), verifiedVia(t, env, "blank@column.example.com")

	assert.Zero(t, done.Counts.Dropped)
	assert.Equal(t, emailverifiedvia.Import, yes)
	assert.Equal(t, emailverifiedvia.Import, one)
	assert.Empty(t, no)
	assert.Empty(t, blank)
}

func TestOneAnswerSaysWhetherAFilesAddressesAreVerified(t *testing.T) {
	for name, tc := range map[string]struct {
		answer bool
		via    emailverifiedvia.Via
	}{
		"yes": {answer: true, via: emailverifiedvia.Import},
		"no":  {answer: false, via: ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploaded(t, owner, "email\nwhole@answer.example.com\n")

			done := runImport(t, env, owner, imp, answered(mappingInput(t, imp), tc.answer))

			via := verifiedVia(t, env, "whole@answer.example.com")

			assert.Equal(t, tc.via, via)
			assert.Equal(t, siteapi.NewNilBool(tc.answer), done.Mapping.EmailVerified, "the import keeps what was answered")
			assert.Equal(t, siteapi.NewNilString(fixtures.OwnerJohnName), done.EmailVerifiedAnsweredBy, "and who answered")
		})
	}
}

// The answer stays the Member's who gave it when another saves the mapping with it unchanged, and
// becomes the other's when they change it.
func TestAnImportKeepsWhoGaveItsAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	imp := uploaded(t, john, "email\nkept@answer.example.com\n")
	saved, err := saveMapping(t, john, imp, answered(mappingInput(t, imp), true))
	require.NoError(t, err)

	same, err := saveMapping(t, alice, imp, mappingInput(t, saved))
	require.NoError(t, err)
	kept := answerer(t, env, imp)
	changed, err := saveMapping(t, alice, imp, answered(mappingInput(t, saved), false))
	require.NoError(t, err)

	replaced := answerer(t, env, imp)

	assert.Equal(t, siteapi.NewNilString(fixtures.OwnerJohnName), same.EmailVerifiedAnsweredBy)
	assert.Equal(t, int64(fixtures.AcmeOwnerMembershipID), kept)
	assert.Equal(t, siteapi.NewNilString(fixtures.AdminAliceName), changed.EmailVerifiedAnsweredBy)
	assert.Equal(t, int64(fixtures.AcmeAdminMembershipID), replaced)
}

func TestAnImportWithAddressesDoesNotStartWithoutAnAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email\nunanswered@answer.example.com\n")

	in := mappingInput(t, imp)
	in.EmailVerified = siteapi.NilBool{Null: true}

	_, unsaved := saveMapping(t, owner, imp, in)
	_, unrun := owner.SiteContactImportsRun(t.Context(), siteapi.SiteContactImportsRunParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})

	assert.True(t, imp.Mapping.EmailVerified.Null, "no answer is preselected")
	refused := testhelper.SiteRefusal(t, unsaved, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "emailVerified")
	testhelper.SiteRefusal(t, unrun, http.StatusConflict)
}

func TestAFileWithoutAddressesAsksNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "phone\n+14155550188\n")

	done := runImport(t, env, owner, imp, answered(mappingInput(t, imp), true))

	assert.True(t, done.Mapping.EmailVerified.Null)
	assert.True(t, done.EmailVerifiedAnsweredBy.Null)
}

func TestAColumnWinsOverTheAnswerForTheFile(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,checked\nunchecked@column.example.com,no\n")
	in := answered(mappingInput(t, imp), true)
	in.Columns[1] = verifiedColumn("yes")

	done := runImport(t, env, owner, imp, in)

	via := verifiedVia(t, env, "unchecked@column.example.com")

	assert.Empty(t, via)
	assert.True(t, done.Mapping.EmailVerified.Null, "the answer a column wins over is not kept")
}

// A row that says no, by the column or the answer, takes no verified address back.
func TestAnImportNeverTakesAVerifiedAddressBack(t *testing.T) {
	const email = "stays@known.example.com"
	for name, say := range map[string]func(t *testing.T, imp *siteapi.SiteContactImport) *siteapi.ContactImportMappingInput{
		"a column": func(t *testing.T, imp *siteapi.SiteContactImport) *siteapi.ContactImportMappingInput {
			t.Helper()
			in := mappingInput(t, imp)
			in.Columns[1] = verifiedColumn("yes")
			return in
		},
		"the answer": func(t *testing.T, imp *siteapi.SiteContactImport) *siteapi.ContactImportMappingInput {
			t.Helper()
			in := answered(mappingInput(t, imp), false)
			in.Columns[1] = skipImportColumn()
			return in
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			first := uploaded(t, owner, "email\n"+email+"\n")
			runImport(t, env, owner, first, answered(mappingInput(t, first), true))
			again := uploaded(t, owner, "email,checked\n"+email+",no\n")

			runImport(t, env, owner, again, say(t, again))

			via := verifiedVia(t, env, email)

			assert.Equal(t, emailverifiedvia.Import, via)
		})
	}
}

// A yes on a row with no address is a value the import cannot use: it is dropped and reported, the
// preview saying so as the run does.
func TestAVerifiedRowWithNoAddressDropsTheValue(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,phone,checked\n,+14155550189,yes\nnot-an-address,+14155550190,yes\n,+14155550191,no\n")
	in := mappingInput(t, imp)
	in.Columns[2] = verifiedColumn("yes")
	_, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)

	preview, err := owner.SiteContactImportsPreview(t.Context(), siteapi.SiteContactImportsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ImportID: imp.ID})
	require.NoError(t, err)
	done := runImport(t, env, owner, imp, in)

	dropped := lo.Map(preview.Rows, func(r siteapi.ContactImportPreviewRow, _ int) []siteapi.ContactImportIssueReason {
		assert.True(t, r.Refusal.Null)
		return issueReasons(r.Dropped)
	})
	assert.Equal(t, [][]siteapi.ContactImportIssueReason{
		{siteapi.ContactImportIssueReasonNoDestination},
		{siteapi.ContactImportIssueReasonNotEmail, siteapi.ContactImportIssueReasonNoDestination},
		{},
	}, dropped)
	assert.Equal(t, int32(3), done.Counts.Created)
	assert.Equal(t, int32(3), done.Counts.Dropped)
}

// A file imported as history records email.verified and starts no Automation; the same file taken
// as new sign-ups starts what a sign-up starts.
func TestAnImportedVerifiedAddressStartsAnAutomationOnlyAsANewSignUp(t *testing.T) {
	for name, asNewSignUps := range map[string]bool{"history": false, "new sign-ups": true} {
		t.Run(name, func(t *testing.T) {
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
			t.Cleanup(receiver.Close)
			env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploaded(t, owner, "email\nmoved@history.example.com\n")
			in := answered(mappingInput(t, imp), true)
			in.AsNewSignUps = asNewSignUps

			runImport(t, env, owner, imp, in)

			stored := env.StoredEvents(t, "email.verified")
			assert.Equal(t, []bool{!asNewSignUps}, lo.Map(stored, func(e *ent.Event, _ int) bool { return events.WasHistory(e) }))
			evaluated := lo.Map(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(e *ent.Event, _ int) string { return e.Action })
			assert.Equal(t, asNewSignUps, lo.Contains(evaluated, "email.verified"))
		})
	}
}

// The export says which addresses are verified, and the import of it proposes the column, so that
// the fact is kept with no answer to give.
func TestAnExportImportedAgainKeepsWhichAddressesAreVerified(t *testing.T) {
	env := testhelper.Setup(t)
	source := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := uploaded(t, source, "email,checked\nkeeps@export.example.com,yes\nlacks@export.example.com,no\n")
	in := mappingInput(t, first)
	in.Columns[1] = verifiedColumn("yes")
	runImport(t, env, source, first, in)

	done := importIntoGlobex(t, env, acmeExport(t, env))

	globex, _ := globexStates(t, env)
	require.Equal(t, siteapi.ContactImportProgressStateDone, done.ProgressState)
	require.NotNil(t, globex["keeps@export.example.com"])
	require.NotNil(t, globex["lacks@export.example.com"])
	assert.NotNil(t, contacts.VerificationOf(globex["keeps@export.example.com"]))
	assert.Nil(t, contacts.VerificationOf(globex["lacks@export.example.com"]))
}

// A column that says which addresses are verified lists what means yes.
func TestAVerifiedColumnNamesItsValuesAndComesOnce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,a,b\nann@once.example.com,1,1\n")
	blank := mappingInput(t, imp)
	blank.Columns[1], blank.Columns[2] = verifiedColumn(strings.Repeat(" ", 3)), skipImportColumn()
	twice := mappingInput(t, imp)
	twice.Columns[1], twice.Columns[2] = verifiedColumn("1"), verifiedColumn("1")

	_, noValue := saveMapping(t, owner, imp, blank)
	_, repeated := saveMapping(t, owner, imp, twice)

	unnamed := testhelper.SiteRefusal(t, noValue, http.StatusBadRequest)
	second := testhelper.SiteRefusal(t, repeated, http.StatusBadRequest)

	assert.Contains(t, map[string]string(unnamed.Fields), "columns[1].values")
	assert.Contains(t, map[string]string(second.Fields), "columns[2]")
}

// An answer belongs to the column of addresses it was given for: saved again for another column,
// it is the saver's, though it says the same.
func TestAnAnswerDoesNotOutliveTheColumnItWasGivenFor(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	imp := uploaded(t, john, "email,work\nhome@moved.example.com,work@moved.example.com\n")
	first := answered(mappingInput(t, imp), true)
	first.Columns[1] = skipImportColumn()
	saved, err := saveMapping(t, john, imp, first)
	require.NoError(t, err)
	moved := mappingInput(t, saved)
	moved.Columns[0], moved.Columns[1] = moved.Columns[1], moved.Columns[0]

	remapped, err := saveMapping(t, alice, imp, moved)
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewNilString(fixtures.AdminAliceName), remapped.EmailVerifiedAnsweredBy)
}

// The import's Audit entry keeps the answer for the file and who gave it.
func TestAContactImportAuditKeepsTheAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email\naudited@answer.example.com\n")

	runImport(t, env, owner, imp, answered(mappingInput(t, imp), true))

	entry := lo.Must(lo.Find(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry) bool {
		return e.Action == auditaction.ContactImport
	}))
	assert.Equal(t, true, entry.Diff["emailVerified"])
	assert.Equal(t, fixtures.OwnerJohnName, entry.Diff["emailVerifiedAnsweredBy"])
}

// A yes to an import that only adds new Contacts verifies the new ones and leaves a known one as it was.
func TestAnAddNewOnlyImportVerifiesNewContactsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := uploaded(t, owner, "email\nknown@addnew.example.com\n")
	runImport(t, env, owner, first, answered(mappingInput(t, first), false))
	again := uploaded(t, owner, "email\nknown@addnew.example.com\nfresh@addnew.example.com\n")
	in := answered(mappingInput(t, again), true)
	in.OnlyAddNew = true

	runImport(t, env, owner, again, in)

	known := verifiedVia(t, env, "known@addnew.example.com")
	fresh := verifiedVia(t, env, "fresh@addnew.example.com")
	assert.Empty(t, known)
	assert.Equal(t, emailverifiedvia.Import, fresh)
}

// A row that finds its Contact by the subject ID verifies the address it names.
func TestARowMatchedByAnotherKeyVerifiesItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := uploaded(t, owner, "subjectId\nmatched-by-subject\n")
	runImport(t, env, owner, first, mappingInput(t, first))
	again := uploaded(t, owner, "subjectId,email\nmatched-by-subject,given@subject.example.com\n")

	done := runImport(t, env, owner, again, answered(mappingInput(t, again), true))

	via := verifiedVia(t, env, "given@subject.example.com")
	assert.Equal(t, siteapi.ContactImportCounts{Processed: 1, Updated: 1}, done.Counts)
	assert.Equal(t, emailverifiedvia.Import, via)
}

// clickedInCaptured is an Acme Contact of address whose press of Confirm was in a Captured message.
func clickedInCaptured(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, address string) {
	t.Helper()
	first := uploaded(t, owner, "email\n"+address+"\n")
	runImport(t, env, owner, first, answered(mappingInput(t, first), false))
	clicked := linkedContact{fixtures.OwnerJohnEmail, fixtures.AcmeID, contactByEmail(t, env, address).ID, address}
	clicked.confirms(t, env, true)
}

// An address only a Captured message's click verified is not a Verified address outside captured
// sends, so the export says false.
func TestAnExportSaysAnAddressClickedInACapturedMessageIsNotVerified(t *testing.T) {
	const address = "clicked@captured.example.com"
	env := testhelper.Setup(t)
	clickedInCaptured(t, env, env.SiteActor(t, fixtures.OwnerJohnEmail), address)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}})

	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)

	row := byEmail(t, csvExportRows(t, res), address)
	assert.Equal(t, "false", row["emailVerified"])
}

func TestAnImportsYesReplacesTheMarkOfACapturedClick(t *testing.T) {
	const address = "replaced@captured.example.com"
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	clickedInCaptured(t, env, owner, address)
	again := uploaded(t, owner, "email\n"+address+"\n")

	runImport(t, env, owner, again, answered(mappingInput(t, again), true))

	verification := contacts.VerificationOf(contactByEmail(t, env, address))
	require.NotNil(t, verification)
	assert.Equal(t, emailverifiedvia.Import, verification.Via)
	assert.False(t, verification.Captured)
}
