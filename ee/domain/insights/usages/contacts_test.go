package usages_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	entusage "github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// base is the number of identified Contacts InPeak holds as the fixtures leave them: Ana, Ben and Cy.
const base int64 = 3

// contactsEnv is a licensed instance on a moved clock.
func contactsEnv(t *testing.T, now time.Time) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	c := testhelper.NewClock(now)
	return testhelper.Setup(t, testhelper.WithClock(c.Now)), c
}

// addContact creates a Contact of InPeak: identified with the email, or an anonymous
// tracker Contact (no email Destination) when it is empty.
func addContact(t *testing.T, env *testhelper.TestEnv, email string) int64 {
	t.Helper()
	var id int64
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Contact create is the operation under test: its hook raises the peak by one for an identified Contact and not for an anonymous one, as the callers read from the Usage figure
		c := tx.Scoped(fixtures.InPeakID).Contact().Create().SetSource(contactsource.Manual)
		if email != "" {
			c.SetEmail(emailaddress.Address(email))
		} else {
			c.SetSubjectID("anonymous-" + t.Name())
		}
		created, err := c.Save(t.Context())
		if err != nil {
			return err
		}
		id = created.ID
		return nil
	})
	return id
}

func deleteContact(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the delete is the operation under test, which the contacts peak must survive
		return tx.Scoped(fixtures.InPeakID).Contact().DeleteOneID(id).Exec(t.Context())
	})
}

func refreshAt(t *testing.T, env *testhelper.TestEnv, now time.Time) {
	t.Helper()
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, now)
	require.NoError(t, err)
}

func TestContactsIsThePeakReachedAndSurvivesLaterDeletions(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	a := addContact(t, env, "peak-a@example.com")
	b := addContact(t, env, "peak-b@example.com")
	c := addContact(t, env, "peak-c@example.com")
	deleteContact(t, env, a)
	deleteContact(t, env, b)
	deleteContact(t, env, c)
	deleteContact(t, env, fixtures.ContactInPeakBenID)

	refreshAt(t, env, now.Add(time.Hour))

	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+3, f.Value, "the peak, not what is left")
	assert.False(t, f.Final)
}

func TestContactsDoesNotCountAnAnonymousContact(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	addContact(t, env, "")

	refreshAt(t, env, now)

	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base, f.Value)
}

func TestContactsDoesNotCountAnErasedContact(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	// test writes: the erase of a Contact is the operation under test, whose place the peak must keep taken
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), env.DB.Scoped(fixtures.InPeakID),
		contacterasure.Identifier{ContactID: fixtures.ContactInPeakAnaID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1}))
	addContact(t, env, "after-erasure@example.com")

	refreshAt(t, env, now)

	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base, f.Value,
		"the erased Contact's place was taken, so the peak did not grow")
}

func TestContactsPeakGrowsWhenAnAnonymousContactGetsAnEmail(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	id := int64(fixtures.ContactInPeakAnonymousID)
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: giving the anonymous Contact its email is the operation under test: the hook raises the peak by one for it
		return tx.Scoped(fixtures.InPeakID).Contact().UpdateOneID(id).
			SetEmail("identified-later@example.com").Exec(t.Context())
	})
	deleteContact(t, env, id)

	refreshAt(t, env, now)

	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+1, f.Value)
}

func TestContactsPeakIsFrozenAtTheCloseAndTheNextPeriodStartsFromWhatRemains(t *testing.T) {
	env, clk := contactsEnv(t, at(2027, time.January, 31, 22))
	id := addContact(t, env, "january-peak@example.com")
	deleteContact(t, env, id)

	clk.Set(feb.Add(time.Minute))
	refreshAt(t, env, feb.Add(time.Minute))
	addContact(t, env, "february@example.com")
	addContact(t, env, "february-2@example.com")
	refreshAt(t, env, feb.Add(time.Hour))

	january := figureFor(t, env, fixtures.InPeakID, jan, usages.Contacts)
	assert.Equal(t, base+1, january.Value)
	assert.True(t, january.Final)
	february := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+2, february.Value, "February starts from the Contacts left in January")
}

// The peak moves in the transaction of the Contact change, so a client outside a transaction
// refuses a change that could move it rather than leave the peak behind.
func TestAPlainClientRefusesAContactChangeThatCanMoveThePeak(t *testing.T) {
	env, _ := contactsEnv(t, at(2027, time.February, 10, 12))
	inPeak := env.DB.Scoped(fixtures.InPeakID)

	// test writes: the hook refuses this Contact create before it reaches the table
	require.ErrorIs(t, inPeak.Contact().Create().SetSource(contactsource.Manual).SetEmail("plain@example.com").Exec(t.Context()), usages.ErrNeedsTransaction)
	// test writes: the hook refuses this email change before it reaches the table
	require.ErrorIs(t, inPeak.Contact().UpdateOneID(fixtures.ContactInPeakAnaID).SetEmail("alice-new@example.com").Exec(t.Context()), usages.ErrNeedsTransaction)
	// test writes: the hook refuses this email clearing before it reaches the table
	require.ErrorIs(t, inPeak.Contact().UpdateOneID(fixtures.ContactInPeakAnaID).ClearEmail().Exec(t.Context()), usages.ErrNeedsTransaction)
	// test writes: the hook refuses this Contact delete before it reaches the table
	require.ErrorIs(t, inPeak.Contact().DeleteOneID(fixtures.ContactInPeakBenID).Exec(t.Context()), usages.ErrNeedsTransaction)
}

// The peak moves in whatever transaction the Contact change runs in, not only the bus's: once per
// Workspace, right before that transaction commits.
func TestContactsPeakIsRaisedInAPlainTransaction(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	tx, err := env.DB.Tx(t.Context())
	require.NoError(t, err)

	for _, email := range []string{"tx-a@example.com", "tx-b@example.com"} {
		// test writes: each Contact create in one plain transaction is the operation under test: the peak is raised once for the Workspace, right before the commit
		err = tx.Client().Scoped(fixtures.InPeakID).Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(email)).Exec(t.Context())
		require.NoError(t, err)
	}
	err = tx.Commit()
	require.NoError(t, err)

	refreshAt(t, env, now.Add(time.Hour))
	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+2, f.Value)
}

func TestAPlainClientLetsAContactChangeThatCannotMoveThePeakThrough(t *testing.T) {
	env, _ := contactsEnv(t, at(2027, time.February, 10, 12))
	inPeak := env.DB.Scoped(fixtures.InPeakID)

	// test writes: an anonymous Contact, which the hook lets through
	require.NoError(t, inPeak.Contact().Create().SetSource(contactsource.Manual).SetSubjectID("anonymous-"+t.Name()).Exec(t.Context()))
	// test writes: a name change, which the hook lets through
	require.NoError(t, inPeak.Contact().UpdateOneID(fixtures.ContactInPeakAnaID).SetFirstName("Alicia").Exec(t.Context()))
}

func TestAPlainClientRefusesNoContactChangeWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	// test writes: without the license there is no peak, so the hook lets the write through
	require.NoError(t, env.DB.Scoped(fixtures.InPeakID).Contact().Create().SetSource(contactsource.Manual).SetEmail("unlicensed@example.com").Exec(t.Context()))
}

func TestContactsIsNotMaintainedWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	addContact(t, env, "unlicensed@example.com")

	peaks, err := env.DB.Scoped(fixtures.InPeakID).Usage().Query().Where(entusage.Metric(string(usages.Contacts))).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, peaks)
}

func TestContactsPeakOfABulkImportIsTheNumberReachedEvenWhenSomeAreDeleted(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	const imported = 30
	ids := make([]int64, 0, imported)
	for i := range imported {
		ids = append(ids, addContact(t, env, fmt.Sprintf("bulk-%d@example.com", i)))
	}
	for _, id := range ids[:10] {
		deleteContact(t, env, id)
	}

	refreshAt(t, env, now.Add(time.Hour))

	f := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+imported, f.Value)
}

func TestContactsPeakIsNotKeptForAWorkspaceInItsDeletionWindow(t *testing.T) {
	now := time.Date(2027, time.March, 10, 12, 0, 0, 0, time.UTC)
	env, _ := contactsEnv(t, now)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Contact create in a Workspace in its deletion window is the operation under test: the hook keeps no peak for it
		return tx.Scoped(fixtures.BluthID).Contact().Create().SetSource(contactsource.Manual).SetEmail("late@bluth.test").Exec(t.Context())
	})

	peaks, err := env.DB.Scoped(fixtures.BluthID).Usage().Query().
		Where(entusage.PeriodStart(usages.PeriodOf(now)), entusage.Metric(string(usages.Contacts))).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, peaks)
}

// Two transactions that add a Contact at once both count in the peak: each counts and raises it in
// turn, behind the Workspace's contacts-peak lock, so the second counts the first's committed row.
func TestContactsPeakCountsContactsAddedAtOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.InPeakID)
	add := func(email string) testhelper.Writer {
		return testhelper.Writer{Name: email, Run: func() error {
			return env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped, _ events.Publisher) error {
				// test writes: a Contact create in each of two concurrent transactions is the operation under test: each counts and raises the peak behind the Workspace lock
				return ts.Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(email)).Exec(t.Context())
			})
		}}
	}

	errs := env.QueueBehindKey(t, postgres.WorkspaceKey(usages.PeakLock, fixtures.InPeakID),
		add("first@example.com"), add("second@example.com"))

	require.NoError(t, errs["first@example.com"])
	require.NoError(t, errs["second@example.com"])
	peak, err := s.Usage().Query().Where(entusage.Metric(string(usages.Contacts))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, base+2, peak.Value)
}

// A transaction that adds a Contact takes the contacts-peak lock only right before it commits,
// after its row locks. Here B holds Ben's row and adds a Contact while A, which added one first,
// waits for Ben's row: had A taken the lock at its write, B would wait for A and A for B.
func TestContactsPeakLockWaitsForNoRowLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.InPeakID)
	aAdded, bAdded := make(chan struct{}), make(chan struct{})

	a := goWrite(func() error {
		return env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped, _ events.Publisher) error {
			return addThenRename(t, ts, "a@example.com", aAdded, bAdded)
		})
	})
	b := goWrite(func() error {
		return env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped, _ events.Publisher) error {
			return renameThenAdd(t, ts, "b@example.com", aAdded, bAdded)
		})
	})

	errB := testhelper.Receive(t, b, "B commits")
	require.NoError(t, errB)
	errA := testhelper.Receive(t, a, "A commits once B let Ben go")
	require.NoError(t, errA)
	peak, err := s.Usage().Query().Where(entusage.Metric(string(usages.Contacts))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, base+2, peak.Value)
}

// addThenRename adds a Contact, lets the other side know, and once it added its own renames Ben,
// whose row the other side holds.
func addThenRename(t *testing.T, ts *ent.Scoped, email string, added chan<- struct{}, other <-chan struct{}) error {
	t.Helper()
	// test writes: the Contact create is the operation under test: its peak raise must not deadlock with the other side's rename of Ben, whose row it holds
	if err := ts.Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(email)).Exec(t.Context()); err != nil {
		return err
	}
	close(added)
	if err := await(other); err != nil {
		return err
	}
	// test writes: Ben's row, which the other side holds until it commits
	return ts.Contact().UpdateOneID(fixtures.ContactInPeakBenID).SetFirstName("A").Exec(t.Context())
}

// renameThenAdd renames Ben, holding his row, and adds a Contact once the other side added one.
func renameThenAdd(t *testing.T, ts *ent.Scoped, email string, other <-chan struct{}, added chan<- struct{}) error {
	t.Helper()
	// test writes: takes Ben's row before the other side asks for it
	if err := ts.Contact().UpdateOneID(fixtures.ContactInPeakBenID).SetFirstName("B").Exec(t.Context()); err != nil {
		return err
	}
	if err := await(other); err != nil {
		return err
	}
	// test writes: the Contact create is the operation under test: its peak raise must not deadlock with the other side, which waits for Ben's row this side took first
	if err := ts.Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(email)).Exec(t.Context()); err != nil {
		return err
	}
	close(added)
	return nil
}

// await waits for ch to close, or fails after a while: a side that waits for the other forever is
// the two waiting for each other.
func await(ch <-chan struct{}) error {
	select {
	case <-ch:
		return nil
	case <-time.After(10 * time.Second):
		return errors.New("the other side never got there")
	}
}

// goWrite runs write on a goroutine of its own and hands its error over.
func goWrite(write func() error) <-chan error {
	done := make(chan error, 1)
	go func() { done <- write() }()
	return done
}

// raiseBehindARefresh simulates a Contact write that raises the peak to v between the moment a
// refresh read its inputs and the moment it writes: on the first count of Contacts it makes.
func raiseBehindARefresh(t *testing.T, env *testhelper.TestEnv, now time.Time, v int64) {
	t.Helper()
	fired := false
	env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			res, err := next.Query(ctx, q)
			if !fired {
				fired = true
				s := env.DB.Scoped(fixtures.InPeakID)
				// test writes: the raise a concurrent Contact write makes while the refresh is between read and write
				n, uerr := s.Usage().Update().
					Where(entusage.PeriodStart(usages.PeriodOf(now)), entusage.Metric(string(usages.Contacts))).
					SetValue(v).Save(ctx)
				if uerr == nil && n == 0 {
					// test writes: the raise creates the row when the refresh has not yet
					uerr = s.Usage().Create().SetPeriodStart(usages.PeriodOf(now)).SetMetric(string(usages.Contacts)).
						SetValue(v).SetComputedAt(now).Exec(ctx)
				}
				if uerr != nil {
					return nil, uerr
				}
			}
			return res, err
		})
	}))
}

// refreshInPeak refreshes InPeak alone, so the first Contact count the interceptor sees is its own.
func refreshInPeak(t *testing.T, env *testhelper.TestEnv, now time.Time) {
	t.Helper()
	m := usages.New(env.DB, testhelper.License(t, licensekey.FeatureStaff), func() time.Time { return now })
	// test writes: Refresh is the operation under test: every caller asserts the usage figures it stored for the Workspace in its peak
	require.NoError(t, m.Refresh(t.Context(), fixtures.InPeakID))
}

func TestAStaleRefreshAfterAContactWriteRaisedThePeakKeepsTheRaisedValue(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	refreshAt(t, env, now) // stores the peak base
	raiseBehindARefresh(t, env, now, base+7)

	refreshInPeak(t, env, now.Add(time.Minute))

	got := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+7, got.Value)
}

func TestAnInsertConflictKeepsTheGreaterPeak(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	raiseBehindARefresh(t, env, now, base+7) // no row is stored yet: the refresh inserts and conflicts

	refreshInPeak(t, env, now)

	got := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+7, got.Value)
}

// A worker whose clock lags raises the peak of a period that already closed: the Contact write
// changes nothing of the closed figure, however the raise reaches it (the update, then the insert that
// meets the closed row).
func TestAContactWriteInAFinalizedPeriodChangesNothing(t *testing.T) {
	env, clk := contactsEnv(t, feb.Add(10*24*time.Hour))
	refreshAt(t, env, clk.Now())
	clk.Set(at(2027, time.March, 1, 0).Add(time.Minute))
	refreshAt(t, env, clk.Now())
	closed := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	require.True(t, closed.Final)
	clk.Set(feb.Add(20 * 24 * time.Hour))

	addContact(t, env, "lagging-clock@example.com")

	got := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, closed.Value, got.Value)
	assert.True(t, got.Final)
	assert.True(t, closed.ComputedAt.Equal(got.ComputedAt))
}

// A refresh that read no row for the period meets, at its insert, the row that closed meanwhile: the
// insert conflicts, and neither the value nor the close of the row it meets is written.
func TestARefreshWhoseInsertMeetsAFinalizedRowChangesNothing(t *testing.T) {
	now := at(2027, time.February, 10, 12)
	env, _ := contactsEnv(t, now)
	finalizeBehindARefresh(t, env, now, base+7)

	refreshInPeak(t, env, now)

	got := figureFor(t, env, fixtures.InPeakID, feb, usages.Contacts)
	assert.Equal(t, base+7, got.Value, "the closed row keeps the value it closed with")
	assert.True(t, got.Final)
}

// finalizeBehindARefresh simulates the close of the period that lands between the moment a refresh
// read its inputs and the moment it writes: on the first count of Contacts it makes, the row of the
// period appears closed at v.
func finalizeBehindARefresh(t *testing.T, env *testhelper.TestEnv, now time.Time, v int64) {
	t.Helper()
	fired := false
	env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			res, err := next.Query(ctx, q)
			if !fired {
				fired = true
				// test writes: the close that lands while the refresh is between read and write is the race under test
				uerr := env.DB.Scoped(fixtures.InPeakID).Usage().Create().
					SetPeriodStart(usages.PeriodOf(now)).SetMetric(string(usages.Contacts)).
					SetValue(v).SetComputedAt(now).SetFinalizedAt(now).Exec(ctx)
				if uerr != nil {
					return nil, uerr
				}
			}
			return res, err
		})
	}))
}
