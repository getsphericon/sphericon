package contactimports_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	entgo "entgo.io/ent"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/contactimportchunk"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// A file of more than one chunk and more than one batch is read whole: a row that crosses a
// chunk's end is read as one, every row is written, the checkpoint ends at the file's end and the
// file is gone once the run is done.
func TestARunReadsAFileOfSeveralChunksInBatches(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	const rows = 1800
	var file strings.Builder
	file.WriteString("email,notes\n")
	notes := strings.Repeat("n", 600)
	for i := range rows {
		fmt.Fprintf(&file, "row%d@example.com,%s\n", i, notes)
	}

	uploaded, err := imports.Upload(ctx, acme, contactimports.UploadInput{File: strings.NewReader(file.String()), MembershipID: fixtures.AcmeOwnerMembershipID})
	require.NoError(t, err)
	_, err = imports.SaveMapping(ctx, acme, uploaded.Import.ID, contactimports.MappingInput{Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns:          []csvimport.Column{{Kind: csvimport.KindKey, Key: fieldname.Email}, {Kind: csvimport.KindIgnore}},
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	require.NoError(t, err)
	_, err = imports.Run(ctx, acme, uploaded.Import.ID, runner(t, env, fixtures.AcmeOwnerMembershipID))
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)
	done, err := imports.Get(ctx, acme, uploaded.Import.ID)
	require.NoError(t, err)
	chunks, err := acme.ContactImportChunk().Query().Where(contactimportchunk.ContactImportID(uploaded.Import.ID)).IDs(ctx)
	require.NoError(t, err)

	assert.Greater(t, uploaded.Import.Size, int64(contactimports.ChunkSize), "the file is more than one chunk")
	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, rows, done.Import.Processed)
	assert.Equal(t, rows, done.Import.Created)
	assert.Zero(t, done.ReportRows)
	assert.Equal(t, rows, done.Import.CheckpointRow)
	assert.Equal(t, uploaded.Import.Size, done.Import.CheckpointOffset)
	assert.Empty(t, chunks, "the file is deleted when the run ends")
}

// runningImport uploads file as Acme's import by the Membership, maps its one column to the email
// key and runs it, its job queued: the import's id.
func runningImport(t *testing.T, env *testhelper.TestEnv, file string, membershipID int64) int64 {
	t.Helper()
	return runningImportMapped(t, env, file, membershipID, []csvimport.Column{{Kind: csvimport.KindKey, Key: fieldname.Email}})
}

// runner is the Membership membershipID with its User, as the site hands the Member who runs an import.
func runner(t *testing.T, env *testhelper.TestEnv, membershipID int64) *ent.Membership {
	t.Helper()
	ms, err := env.Unscoped.Membership.Query().Where(membership.ID(membershipID)).WithUser().Only(t.Context())
	require.NoError(t, err)
	return ms
}

// runningImportMapped is runningImport with the columns of a file of several.
func runningImportMapped(t *testing.T, env *testhelper.TestEnv, file string, membershipID int64, columns []csvimport.Column) int64 {
	t.Helper()
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	ms := runner(t, env, membershipID)
	// test writes: Upload makes the file whose run the callers assert: the rows are generated per test, a fixture cannot hold them
	uploaded, err := imports.Upload(ctx, acme, contactimports.UploadInput{File: strings.NewReader(file), MembershipID: membershipID})
	require.NoError(t, err)
	// test writes: SaveMapping stores the mapping whose run the callers assert: the columns are per test
	_, err = imports.SaveMapping(ctx, acme, uploaded.Import.ID, contactimports.MappingInput{Role: ms.Role, Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns:          columns,
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	require.NoError(t, err)
	// test writes: Run is the operation under test: the callers assert its job, its pause and resumption, and its refusals
	_, err = imports.Run(ctx, acme, uploaded.Import.ID, ms)
	require.NoError(t, err)
	return uploaded.Import.ID
}

// emailFile is a file of one email column with an address per row: r<n>@example.com for row n.
func emailFile(rows int, cell func(row int) string) string {
	var file strings.Builder
	file.WriteString("email\n")
	for row := 1; row <= rows; row++ {
		file.WriteString(cell(row) + "\n")
	}
	return file.String()
}

// failContactWriteOnce fails the first write of the Contact of address, as a crash in the middle of
// a batch would leave it: the rows before it in the batch written, the batch's checkpoint not.
func failContactWriteOnce(env *testhelper.TestEnv, address string) {
	failed := false
	env.DB.Use(func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
			if cm, ok := m.(*ent.ContactMutation); ok && !failed {
				if email, set := cm.Email(); set && email.String() == address {
					failed = true
					return nil, errors.New("injected crash")
				}
			}
			return next.Mutate(ctx, m)
		})
	})
}

// resumedFile is a file of 2500 addresses and their status on the old platform: its row 1 is an
// address the Workspace has, row 1200 has none, row 1300 repeats row 1100's, rows 5 and 1050
// unsubscribed and row 1060 bounced.
func resumedFile() string {
	var file strings.Builder
	file.WriteString("email,status\n")
	for row := 1; row <= 2500; row++ {
		email, status := fmt.Sprintf("r%d@example.com", row), ""
		switch row {
		case 1:
			email = fixtures.ContactAliceEmail
		case 5, 1050:
			status = "unsubscribed"
		case 1060:
			status = "bounced"
		case 1200:
			email = ""
		case 1300:
			email = "r1100@example.com"
		}
		fmt.Fprintf(&file, "%s,%s\n", email, status)
	}
	return file.String()
}

// A run stopped in the middle of its second batch resumes from its checkpoint when its job runs
// again: the batch is run again, each Contact is written once, and the counts are those of an
// uninterrupted run (an existing Contact updated, a key repeated in the batch updated, a row
// without a key refused and reported once, the opt-outs and Suppressions of the batch run again
// counted once).
func TestARunStoppedMidFileResumesWithTheCountsOfAnUninterruptedRun(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := runningImportMapped(t, env, resumedFile(), fixtures.AcmeOwnerMembershipID, []csvimport.Column{
		{Kind: csvimport.KindKey, Key: fieldname.Email},
		{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: channels.Email, Refusals: []csvimport.RefusalValue{
			{Value: "unsubscribed", Refusal: csvimport.RefusalEverything},
			{Value: "bounced", Refusal: csvimport.RefusalSuppression},
		}}},
	})
	failContactWriteOnce(env, "r1500@example.com")

	// The first try stops in the second batch; river tries the job again.
	env.TryPerformEnqueuedJobs(t, contactimports.RunArgs{})
	done, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)
	made, err := acme.Contact().Query().Where(contact.CreatedViaEQ(createdvia.Import)).Select(contact.FieldEmail).Strings(ctx)
	require.NoError(t, err)
	slices.Sort(made)

	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 2500, done.Import.Processed)
	assert.Equal(t, 2497, done.Import.Created)
	assert.Equal(t, 2, done.Import.Updated)
	assert.Equal(t, 1, done.Import.Refused)
	assert.Equal(t, 2, done.Import.OptedOut)
	assert.Equal(t, 1, done.Import.Suppressed)
	assert.Equal(t, 1, done.ReportRows)
	// Every row but Alice's (she exists), the one without a key and the repeated key is a new Contact.
	created := lo.Map(lo.Without(lo.RangeFrom(2, 2499), 1200, 1300), func(row, _ int) string { return fmt.Sprintf("r%d@example.com", row) })
	slices.Sort(created)
	assert.Equal(t, created, made, "each Contact written once")
}

// firstTry is a try of an import's job with tries left after it, so that its failure alone does
// not fail the import.
var firstTry = jobrun.Attempt{Number: 1, Limit: contactimports.RunAttempts}

// A try past its time yields after the batch it wrote, the import still running with its
// checkpoint after that batch, and the next try ends it.
func TestATryPastItsTimeYieldsAfterABatchAndTheNextResumes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := runningImport(t, env, emailFile(1500, func(row int) string { return fmt.Sprintf("r%d@example.com", row) }), fixtures.AcmeOwnerMembershipID)

	first := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry, Until: env.FixturesNow().Add(-time.Hour)})
	require.NoError(t, first.Err)
	paused, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)
	second := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	require.NoError(t, second.Err)
	done, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)

	assert.Equal(t, jobrun.Outcome{Yield: true}, first, "the try yields")
	assert.Equal(t, csvimport.ProgressStateRunning, paused.Import.ProgressState)
	assert.Equal(t, 1000, paused.Import.CheckpointRow)
	assert.Equal(t, jobrun.Outcome{}, second, "the try is done")
	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 1500, done.Import.Created)
}

// pausedAfterABatch is an import of 2500 addresses by the Membership whose first try wrote its
// first batch and yielded; its row 10 has no key, so its report has a row.
func pausedAfterABatch(t *testing.T, env *testhelper.TestEnv, membershipID int64) int64 {
	t.Helper()
	file := emailFile(2500, func(row int) string {
		if row == 10 {
			return `""`
		}
		return fmt.Sprintf("r%d@example.com", row)
	})
	id := runningImport(t, env, file, membershipID)
	// test writes: Work is the operation under test: every caller asserts the pause after a batch, and the resumption, cancel or refusal that follows
	out := testhelper.Module[*contactimports.Module](env).Work(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		contactimports.WorkInput{ImportID: id, Attempt: firstTry, Until: env.FixturesNow().Add(-time.Hour)})
	require.NoError(t, out.Err)
	require.Equal(t, jobrun.Outcome{Yield: true}, out)
	return id
}

// A try a shutdown interrupts, on the last attempt too, fails nothing and does not yield: its error
// is the cancellation, and the next try goes on from the checkpoint.
func TestAnInterruptedTryGoesOnFromItsCheckpoint(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := pausedAfterABatch(t, env, fixtures.AcmeOwnerMembershipID)
	ctx, shutDown := context.WithCancel(t.Context())
	var interrupted bool
	env.Unscoped.ContactImportChunk.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			if interrupted {
				return next.Query(ctx, q)
			}
			interrupted = true
			return testhelper.Interrupting(shutDown).Intercept(next).Query(ctx, q)
		})
	}))

	// test writes: the interrupted try is the operation under test
	out := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: jobrun.Attempt{Number: contactimports.RunAttempts, Limit: contactimports.RunAttempts}})
	stopped, err := imports.Get(t.Context(), acme, id)
	require.NoError(t, err)
	next := imports.Work(t.Context(), acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	require.NoError(t, next.Err)
	done, err := imports.Get(t.Context(), acme, id)
	require.NoError(t, err)

	require.ErrorIs(t, out.Err, context.Canceled)
	assert.False(t, out.Yield, "the queue puts the job back itself")
	assert.Equal(t, csvimport.ProgressStateRunning, stopped.Import.ProgressState)
	assert.Equal(t, 1000, stopped.Import.CheckpointRow)
	assert.Equal(t, csvimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 2499, done.Import.Created)
}

// Cancel stops the run before its next batch: it ends cancelled, the Contacts it wrote stay, the
// file is gone and the report still downloads.
func TestACancelledRunStopsAfterItsBatchAndKeepsWhatItWrote(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := pausedAfterABatch(t, env, fixtures.AcmeOwnerMembershipID)

	asked, err := imports.Cancel(ctx, acme, id)
	require.NoError(t, err)
	_, again := imports.Cancel(ctx, acme, id)
	out := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	require.NoError(t, out.Err)
	ended, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)
	chunks, err := acme.ContactImportChunk().Query().Where(contactimportchunk.ContactImportID(id)).IDs(ctx)
	require.NoError(t, err)
	_, linkErr := testhelper.Module[*contactimports.Reports](env).ReportLink(ctx, acme, id, "a-session")

	assert.Equal(t, csvimport.ProgressStateRunning, asked.Import.ProgressState, "the job stops it")
	require.ErrorIs(t, again, contactimports.ErrNotRunning)
	assert.Equal(t, jobrun.Outcome{}, out, "the try is done")
	assert.Equal(t, csvimport.ProgressStateCancelled, ended.Import.ProgressState)
	assert.Equal(t, 1000, ended.Import.Processed)
	assert.Equal(t, 999, ended.Import.Created)
	assert.Equal(t, 1, ended.ReportRows)
	assert.Empty(t, chunks, "the file is deleted")
	require.NoError(t, linkErr, "the report downloads")
	written := contactEmails(t, env, "r1000@example.com")
	assert.Equal(t, []string{"r1000@example.com"}, written)
	unwritten := contactEmails(t, env, "r1001@example.com")
	assert.Empty(t, unwritten)
}

// A Member who loses contacts:import while the run goes on stops it at its next batch.
func TestARunWhoseMemberLostContactsImportEndsCancelled(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := pausedAfterABatch(t, env, fixtures.AcmeAdminMembershipID)
	// test writes: the role change while the run goes on is the operation under test: the run must end cancelled
	_, err := testhelper.Module[*teammembers.UseCase](env).ChangeRole(ctx, acme,
		memberships.Caller{Actor: events.Actor{Kind: events.ActorUser}, Membership: &ent.Membership{UserID: fixtures.OwnerJohnID, Role: memberrole.Owner}},
		memberships.ChangeRoleInput{ID: fixtures.AcmeAdminMembershipID, Role: memberrole.Member})
	require.NoError(t, err)

	out := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	require.NoError(t, out.Err)
	ended, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)

	assert.Equal(t, csvimport.ProgressStateCancelled, ended.Import.ProgressState)
	assert.Equal(t, 1000, ended.Import.Processed)
	unwritten := contactEmails(t, env, "r1001@example.com")
	assert.Empty(t, unwritten)
}

// A Member who leaves the Workspace while the run goes on stops it at its next batch, and the
// import still gets its one contact.import Audit entry: by the system, naming the Member who ran it.
func TestARunWhoseMemberLeftEndsCancelledWithItsAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	id := pausedAfterABatch(t, env, fixtures.AcmeAdminMembershipID)
	// test writes: the Member leaving while the run goes on is the operation under test: the run must end cancelled
	require.NoError(t, testhelper.Module[*teammembers.UseCase](env).Leave(ctx, acme, fixtures.AdminAliceID))

	out := imports.Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	require.NoError(t, out.Err)
	ended, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)
	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.ContactImport
	})

	assert.Equal(t, csvimport.ProgressStateCancelled, ended.Import.ProgressState)
	members := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["member"] })
	require.Equal(t, []any{fixtures.AdminAliceName}, members, "one entry, naming the Member who ran it")
	assert.Equal(t, events.ActorSystem, entries[0].Actor.Kind)
	assert.Equal(t, string(csvimport.ProgressStateCancelled), entries[0].Diff[contactimport.FieldProgressState])
}

// A second import of the Workspace is not run while one runs.
func TestASecondImportIsNotRunWhileOneRuns(t *testing.T) {
	env := testhelper.Setup(t)
	runningImport(t, env, emailFile(1, func(int) string { return "first@example.com" }), fixtures.AcmeOwnerMembershipID)
	imports := testhelper.Module[*contactimports.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	uploaded, err := imports.Upload(t.Context(), acme, contactimports.UploadInput{File: strings.NewReader("email\nsecond@example.com\n"), MembershipID: fixtures.AcmeOwnerMembershipID})
	require.NoError(t, err)
	_, err = imports.SaveMapping(t.Context(), acme, uploaded.Import.ID, contactimports.MappingInput{Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns:          []csvimport.Column{{Kind: csvimport.KindKey, Key: fieldname.Email}},
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	require.NoError(t, err)

	_, err = imports.Run(t.Context(), acme, uploaded.Import.ID, runner(t, env, fixtures.AcmeOwnerMembershipID))

	require.ErrorIs(t, err, contactimports.ErrAlreadyRunning)
}

// An import runs once its mapping is saved, and once only: before, its run is refused for the
// mapping it lacks; after it started, its mapping and its run are refused, whether it still runs
// or ended.
func TestAnImportRunsOnceAfterItsMappingIsSaved(t *testing.T) {
	env := testhelper.Setup(t)
	imports := testhelper.Module[*contactimports.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	mapping := contactimports.MappingInput{Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns:          []csvimport.Column{{Kind: csvimport.KindKey, Key: fieldname.Email}},
		DecimalSeparator: csvimport.DecimalPoint,
	}}
	uploaded, err := imports.Upload(t.Context(), acme, contactimports.UploadInput{File: strings.NewReader("email\nann@example.com\n"), MembershipID: fixtures.AcmeOwnerMembershipID})
	require.NoError(t, err)
	id := uploaded.Import.ID

	_, unmapped := imports.Run(t.Context(), acme, id, runner(t, env, fixtures.AcmeOwnerMembershipID))
	_, err = imports.SaveMapping(t.Context(), acme, id, mapping)
	require.NoError(t, err)
	_, err = imports.Run(t.Context(), acme, id, runner(t, env, fixtures.AcmeOwnerMembershipID))
	require.NoError(t, err)
	_, remapRunning := imports.SaveMapping(t.Context(), acme, id, mapping)
	_, rerunRunning := imports.Run(t.Context(), acme, id, runner(t, env, fixtures.AcmeOwnerMembershipID))
	env.PerformEnqueuedJobs(t)
	_, remapEnded := imports.SaveMapping(t.Context(), acme, id, mapping)
	_, rerunEnded := imports.Run(t.Context(), acme, id, runner(t, env, fixtures.AcmeOwnerMembershipID))

	require.ErrorIs(t, unmapped, contactimports.ErrNoMapping)
	for _, err := range []error{remapRunning, rerunRunning, remapEnded, rerunEnded} {
		require.ErrorIs(t, err, contactimports.ErrStarted)
	}
}

// contactEmails are the addresses of the Contacts of Acme that have address: one per Contact.
func contactEmails(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	emails, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.Email(emailaddress.Address(address))).
		Select(contact.FieldEmail).Strings(t.Context())
	require.NoError(t, err)
	return emails
}

// A batch that fails every try ends the import failed once its job's tries are spent: what it
// wrote before stays, its file is gone and its report downloads.
func TestARunWhoseBatchKeepsFailingEndsFailedAfterItsTries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	file := emailFile(1500, func(row int) string {
		if row == 10 {
			return `""`
		}
		return fmt.Sprintf("r%d@example.com", row)
	})
	id := runningImport(t, env, file, fixtures.AcmeOwnerMembershipID)
	env.DB.Use(func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
			if cm, ok := m.(*ent.ContactMutation); ok {
				if email, set := cm.Email(); set && email == "r1200@example.com" {
					return nil, errors.New("injected fault")
				}
			}
			return next.Mutate(ctx, m)
		})
	})

	// Each try fails; river tries the job again until its tries are spent.
	for range contactimports.RunAttempts {
		env.TryPerformEnqueuedJobs(t, contactimports.RunArgs{})
		env.RetryJobs(t, contactimports.RunArgs{})
	}
	ended, err := imports.Get(ctx, acme, id)
	require.NoError(t, err)
	chunks, err := acme.ContactImportChunk().Query().Where(contactimportchunk.ContactImportID(id)).IDs(ctx)
	require.NoError(t, err)
	_, linkErr := testhelper.Module[*contactimports.Reports](env).ReportLink(ctx, acme, id, "a-session")

	assert.Equal(t, csvimport.ProgressStateFailed, ended.Import.ProgressState)
	assert.Equal(t, 1000, ended.Import.Processed)
	assert.Equal(t, 999, ended.Import.Created)
	assert.Empty(t, chunks, "the file is deleted")
	require.NoError(t, linkErr, "the report downloads")
	written := contactEmails(t, env, "r1000@example.com")
	assert.Equal(t, []string{"r1000@example.com"}, written)
}

// A refusal is never retried (the job runner ends a refused job), so a try that a refusal stops
// fails the import at once instead of leaving it running.
func TestARunStoppedByARefusalEndsFailedAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	id := runningImport(t, env, emailFile(3, func(row int) string { return fmt.Sprintf("r%d@example.com", row) }), fixtures.AcmeOwnerMembershipID)
	refusal := validation.Conflict("injected refusal", i18n.ErrorsContactImportNotRunning)
	env.DB.Use(func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
			if cm, ok := m.(*ent.ContactImportMutation); ok {
				if _, set := cm.CheckpointRow(); set {
					return nil, refusal
				}
			}
			return next.Mutate(ctx, m)
		})
	})

	out := testhelper.Module[*contactimports.Module](env).Work(ctx, acme, contactimports.WorkInput{ImportID: id, Attempt: firstTry})
	ended, getErr := testhelper.Module[*contactimports.Module](env).Get(ctx, acme, id)
	require.NoError(t, getErr)

	require.ErrorIs(t, out.Err, refusal)
	assert.Equal(t, csvimport.ProgressStateFailed, ended.Import.ProgressState)
}

// The Member who runs an import is the one it acts as and names, whoever uploaded its file.
func TestAnImportIsItsRunnersWhoeverUploadedTheFile(t *testing.T) {
	env := testhelper.Setup(t)
	imports := testhelper.Module[*contactimports.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	uploaded, err := imports.Upload(t.Context(), acme, contactimports.UploadInput{File: strings.NewReader("email\nann@example.com\n"), MembershipID: fixtures.AcmeOwnerMembershipID})
	require.NoError(t, err)
	_, err = imports.SaveMapping(t.Context(), acme, uploaded.Import.ID, contactimports.MappingInput{Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns:          []csvimport.Column{{Kind: csvimport.KindKey, Key: fieldname.Email}},
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	require.NoError(t, err)
	admin := runner(t, env, fixtures.AcmeAdminMembershipID)

	ran, err := imports.Run(t.Context(), acme, uploaded.Import.ID, admin)

	require.NoError(t, err)
	assert.Equal(t, &admin.ID, ran.Import.MembershipID)
	assert.Equal(t, admin.Edges.User.Name, ran.Import.MemberName)
	assert.NotEqual(t, uploaded.Import.MemberName, ran.Import.MemberName)
}
