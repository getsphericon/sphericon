package connections_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	entcontact "github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/eventlog"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// changingFeed is the adapter whose streams read changes, meeting a test after a page of an import
// was read and before it is committed.
type changingFeed struct {
	*integrationstest.ChangingFeed

	// beforeImportPage, when set, runs before a page is read: a caller that leaves then cuts the read.
	beforeImportPage func()
	// afterImportPage, when set, runs once, after the next page of an import is read.
	afterImportPage func()
	// unreturned ends every read to the end with these records, which the adapter cannot return.
	unreturned []*v1.ImportOperation
}

func (f *changingFeed) Provider() providerexec.Provider {
	provider := f.ChangingFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *changingFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if f.beforeImportPage != nil {
		f.beforeImportPage()
		return nil, ctx.Err()
	}
	page, err := f.ChangingFeed.ReadImportPage(ctx, req)
	if page.GetComplete() {
		page.Operations = append(page.Operations, f.unreturned...)
	}
	if hook := f.afterImportPage; hook != nil && req.GetWindow().GetUpdatedFrom() == "" {
		f.afterImportPage = nil
		hook()
	}
	return page, err
}

func unreturned(id string, reason v1.SkippedRecordReason) *v1.ImportOperation {
	return &v1.ImportOperation{Effect: &v1.ImportOperation_Skipped{Skipped: &v1.SkippedRecord{ExternalId: id, Reason: reason}}}
}

type feedImport struct {
	env        *testhelper.TestEnv
	feed       *changingFeed
	clock      *testhelper.Clock
	connection int64
}

const feedCustomer = "feed-customer@example.com"

// setupFeed connects an account of the changing feed, whose streams declare interval.
func setupFeed(t *testing.T, mode string, interval time.Duration) *feedImport {
	t.Helper()
	feed := &changingFeed{ChangingFeed: &integrationstest.ChangingFeed{Interval: interval}}
	execution := testhelper.WithEmbeddedProvider(feed.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, feed.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now))
	f := &feedImport{env: env, feed: feed, clock: clock}
	f.connect(t)
	return f
}

// connect authorizes the account the test imports from.
func (f *feedImport) connect(t *testing.T) {
	t.Helper()
	// test writes: authorize the account the test imports from.
	account, err := testhelper.Module[*connections.Module](f.env).Create(t.Context(), f.member(), connections.CreateInput{
		ProviderID: integrationstest.ChangingFeedID, Name: "Feed",
		Authorization: providercatalog.Fields{Values: map[string]string{"team": "example-team"}, Secrets: map[string]string{"apiKey": "fixture-key"}},
	})
	require.NoError(t, err)
	f.connection = account.Connection.ID
}

// member is the Workspace as its Owner acts on it.
func (f *feedImport) member() *scoped.Scoped {
	return scoped.New(f.env.DB, fixtures.AcmeID).As(scoped.Actor{Kind: scoped.ActorUser, ID: strconv.FormatInt(fixtures.OwnerJohnID, 10)}, nil)
}

func (f *feedImport) stream(id string) connections.ImportTarget {
	return connections.ImportTarget{ConnectionID: f.connection, StreamID: id}
}

// changed stores the customer as it was changed ago before now, which no webhook reports.
func (f *feedImport) changed(customer *v1.Customer, ago time.Duration) {
	f.feed.ChangeCustomer(customer, f.clock.Now().Add(-ago).Truncate(time.Second))
}

// save saves what the import of the stream reads.
func (f *feedImport) save(t *testing.T, streamID string, settings importstream.Settings) {
	t.Helper()
	if settings.Parameters == nil {
		settings.Parameters = map[string]string{}
	}
	// test writes: configure the import the test runs.
	_, err := testhelper.Module[*connections.Module](f.env).SaveStreamImport(t.Context(), f.member(), command(f.stream(streamID)), settings)
	require.NoError(t, err)
}

// run starts the import of the stream, works the queued imports and reads where the run stands.
func (f *feedImport) run(t *testing.T, streamID string) connections.StreamImport {
	t.Helper()
	module := testhelper.Module[*connections.Module](f.env)
	// test writes: start the run whose effects the test asserts.
	_, err := module.StartStreamImport(t.Context(), f.member(), command(f.stream(streamID)))
	require.NoError(t, err)
	f.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	done, err := module.ReadStreamImport(t.Context(), f.member(), command(f.stream(streamID)))
	require.NoError(t, err)
	return done
}

// importAll saves and runs the import of the stream to its end.
func (f *feedImport) importAll(t *testing.T, streamID string) {
	t.Helper()
	settings := importstream.Settings{SyncMode: "all"}
	if streamID == integrationstest.ChangingFeedPeople {
		settings.Mode = customerimportmode.All
	}
	f.save(t, streamID, settings)
	done := f.run(t, streamID)
	require.Equal(t, importstream.Complete, done.State)
}

// later is wait passing and the reconciliations then due.
func (f *feedImport) later(t *testing.T, wait time.Duration) {
	t.Helper()
	f.clock.Advance(wait)
	f.env.ReconcileStreams(t)
}

func (f *feedImport) contacts(t *testing.T, email string) []*ent.Contact {
	t.Helper()
	module := testhelper.Module[*contacts.Module](f.env)
	page, err := module.ListWithStates(t.Context(), f.member(), pagination.Params{Page: 1, PageSize: 10},
		contacts.ListInput{Filter: contacts.Filter{Search: email}})
	require.NoError(t, err)
	return lo.Map(page.Items, func(item contacts.Listed, _ int) *ent.Contact {
		contact, err := module.Get(t.Context(), f.member(), item.Contact.ID)
		require.NoError(t, err)
		return contact
	})
}

func emailOf(contact *ent.Contact) string {
	return string(lo.FromPtr(contact.Email))
}

func (f *feedImport) contact(t *testing.T, email string) *ent.Contact {
	t.Helper()
	found := f.contacts(t, email)
	emails := lo.Map(found, func(contact *ent.Contact, _ int) string { return emailOf(contact) })
	require.ElementsMatch(t, []string{email}, emails)
	return found[0]
}

// segmentSize is how many Contacts a Segment of the entry holds.
func (f *feedImport) segmentSize(t *testing.T, entry string) int {
	t.Helper()
	condition := testhelper.SegmentCondition(t, testhelper.GroupOf(t, conditiontree.And, entry))
	preview, err := testhelper.Module[*segmentpreview.UseCase](f.env).Run(t.Context(), f.member(), segmentpreview.Input{Condition: &condition})
	require.NoError(t, err)
	return preview.Count
}

func tierIs(t *testing.T, tier string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.CustomFieldLeafInput{
		Kind: siteapi.CustomFieldLeafInputKindCustomField, Key: "fixture-changing-feed.custom.tier",
		Test: siteapi.CustomFieldTestInput{OneOf: siteapi.NewTextTestInputCustomFieldTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: tier,
		})},
	})
}

// email is the state of the contact's consent on the email Channel.
func (f *feedImport) email(t *testing.T, contact *ent.Contact) eligibility.State {
	t.Helper()
	read, err := testhelper.Module[*contactconsent.Module](f.env).Read(t.Context(), f.member(), contact.ID)
	require.NoError(t, err)
	entry, ok := lo.Find(read.Channels, func(e contactconsent.Channel) bool { return e.Channel == channels.Email })
	require.True(t, ok, "an entry for %s", channels.Email)
	return entry.State
}

// subscribeHere is the feed's customer subscribing in the app by their own act.
func (f *feedImport) subscribeHere(t *testing.T) {
	t.Helper()
	customer := f.contact(t, feedCustomer)
	link, err := f.env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: feedCustomer, WorkspaceID: fixtures.AcmeID, ContactID: f.env.Unscoped.Contact.Query().Where(entcontact.EmailEQ(emailaddress.Address(feedCustomer))).OnlyIDX(t.Context()),
	})
	require.NoError(t, err)
	f.clock.Advance(time.Second)
	_, token, found := strings.Cut(link, "/e/confirm/")
	require.True(t, found, link)
	target, proof, err := f.env.Tracker.VerifyConfirmation(token)
	require.NoError(t, err)
	// test writes: the person's own act every caller weighs a store's refusal against
	err = testhelper.Module[*contacts.Module](f.env).ConfirmEmail(t.Context(),
		testhelper.Module[*workspaces.Module](f.env).LinkScope(target.WorkspaceID), target, proof)
	require.NoError(t, err)
	state := f.email(t, customer)
	require.Equal(t, eligibility.StateMayReceive, state)
}

// syncRuns are the runs of the stream, newest first.
func (f *feedImport) syncRuns(t *testing.T, streamID string) []connections.SyncRun {
	t.Helper()
	page, err := testhelper.Module[*connections.Module](f.env).ListSyncRuns(t.Context(), f.member(), command(f.stream(streamID)), pagination.Params{Page: 1, PageSize: 50})
	require.NoError(t, err)
	return page.Items
}

// ran is what of a run a test compares: everything but its identity and moments.
type ran struct {
	Kind     syncrun.Kind
	RunState syncrun.State
	Counts   importstream.Progress
	Error    connections.SyncRunError
}

func ranOf(runs []connections.SyncRun) []ran {
	return lo.Map(runs, func(run connections.SyncRun, _ int) ran {
		return ran{run.Kind, run.RunState, run.Counts, lo.FromPtr(run.Error)}
	})
}

func importRun(result syncrun.State, counts importstream.Progress) ran {
	return ran{Kind: syncrun.Import, RunState: result, Counts: counts}
}

func reconciliationRun(result syncrun.State, counts importstream.Progress) ran {
	return ran{Kind: syncrun.Reconciliation, RunState: result, Counts: counts}
}

func inBothFeedModes(t *testing.T, test func(t *testing.T, mode string)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, mode) })
	}
}

// withSubscription is customer with the email subscription the source records.
func withSubscription(customer *v1.Customer, state v1.EmailSubscriptionState, at time.Time) *v1.Customer {
	customer.EmailSubscription = &v1.EmailSubscription{State: state, RecordedAt: timestamppb.New(at)}
	return customer
}

func subscribed(customer *v1.Customer) *v1.Customer {
	return withSubscription(customer, v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED, time.Now().Add(-time.Hour))
}

func unsubscribed(customer *v1.Customer, at time.Time) *v1.Customer {
	return withSubscription(customer, v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED, at)
}

func TestAChangedCustomerArrivesByTheNextReconciliation(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		customer := func(first, last, email string) *v1.Customer {
			return &v1.Customer{
				ExternalId: "person-1", Email: email, FirstName: first, LastName: last, Locale: "fr",
				Properties: map[string]*structpb.Value{"custom.tier": structpb.NewStringValue(first)},
			}
		}
		f.changed(customer("Before", "Kept", feedCustomer), 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)
		count := f.segmentSize(t, tierIs(t, "Before"))
		require.Equal(t, 1, count)

		f.changed(customer("After", "", "moved@example.com"), 0)
		f.later(t, time.Hour)

		read := f.contact(t, feedCustomer)
		assert.Equal(t, "After", lo.FromPtr(read.FirstName), "a value the source gives replaces the stored one")
		assert.Equal(t, "Kept", lo.FromPtr(read.LastName), "a field the source leaves out keeps its value")
		moved := f.contacts(t, "moved@example.com")
		assert.Empty(t, moved, "an alias key is only filled")
		count = f.segmentSize(t, tierIs(t, "After"))
		assert.Equal(t, 1, count, "Segments follow")
		count = f.segmentSize(t, tierIs(t, "Before"))
		assert.Zero(t, count)
	})
}

func TestAReconciliationRecordsTheStoresSubscriptionAndLiftsNoRefusal(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)
		bounced, optedOut := f.contact(t, fixtures.ContactBouncedEmail), f.contact(t, fixtures.ContactUnsubscribedEverythingEmail)
		before := f.email(t, optedOut)

		f.changed(subscribed(&v1.Customer{ExternalId: "new", Email: feedCustomer, FirstName: "Newcomer"}), 0)
		f.changed(subscribed(&v1.Customer{ExternalId: "bounced", Email: fixtures.ContactBouncedEmail, FirstName: "Bounced"}), 0)
		f.changed(subscribed(&v1.Customer{ExternalId: "gone", Email: fixtures.ContactUnsubscribedEverythingEmail, FirstName: "Gone"}), 0)
		f.later(t, time.Hour)

		subscriber := f.email(t, f.contact(t, feedCustomer))
		assert.Equal(t, eligibility.StateNotVerified, subscriber, "the store's subscription is the customer's consent: only the address is left to verify")
		renamed, suppressed, after := f.contact(t, fixtures.ContactBouncedEmail), f.email(t, bounced), f.email(t, optedOut)
		assert.Equal(t, "Bounced", lo.FromPtr(renamed.FirstName))
		assert.Equal(t, eligibility.StateSuppressed, suppressed)
		assert.Equal(t, before, after)
	})
}

func TestACustomerUnsubscribedInTheStoreIsOptedOut(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		const atImport = "left-before@example.com"
		f.changed(unsubscribed(&v1.Customer{ExternalId: "left-before", Email: atImport}, f.clock.Now().Add(-48*time.Hour)), 24*time.Hour)
		f.changed(subscribed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}), 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)
		imported, customer := f.email(t, f.contact(t, atImport)), f.contact(t, feedCustomer)
		assert.Equal(t, eligibility.StateOptedOut, imported)
		reachable := f.email(t, customer)
		require.Equal(t, eligibility.StateNotVerified, reachable, "nothing but the address is left to verify")

		f.changed(unsubscribed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, f.clock.Now()), 0)
		f.later(t, time.Hour)
		left := f.email(t, customer)
		assert.Equal(t, eligibility.StateOptedOut, left)

		// Only the person lifts an Unsubscribe: a box ticked again in the store does not.
		f.changed(withSubscription(&v1.Customer{ExternalId: "person-1", Email: feedCustomer},
			v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED, f.clock.Now()), 0)
		f.later(t, time.Hour)
		still := f.email(t, customer)
		assert.Equal(t, eligibility.StateOptedOut, still)
	})
}

func TestAStoreRefusalWithoutItsTimeCountsOnceUntilTheStoreSaysOtherwise(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		store := func(name string, state v1.EmailSubscriptionState) {
			f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name,
				EmailSubscription: &v1.EmailSubscription{State: state}}, 0)
		}
		store("First", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.importAll(t, integrationstest.ChangingFeedPeople)
		customer := f.contact(t, feedCustomer)
		reported := f.email(t, customer)
		require.Equal(t, eligibility.StateOptedOut, reported)

		// The person subscribes here afterwards, by their own act.
		f.subscribeHere(t)

		store("Renamed", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		read := f.contact(t, feedCustomer)
		require.Equal(t, "Renamed", lo.FromPtr(read.FirstName))
		repeated := f.email(t, read)
		assert.Equal(t, eligibility.StateMayReceive, repeated, "the store repeats what it said before the return")

		store("Back", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED)
		f.later(t, time.Hour)
		store("Gone", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		anew := f.email(t, customer)
		assert.Equal(t, eligibility.StateOptedOut, anew, "a refusal after a subscription is a new one")

		f.subscribeHere(t)
		store("Silent", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSPECIFIED)
		f.later(t, time.Hour)
		store("Left", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		left := f.email(t, customer)
		assert.Equal(t, eligibility.StateOptedOut, left, "a refusal after the store said nothing is a new one")

		f.subscribeHere(t)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Ahead", EmailSubscription: &v1.EmailSubscription{
			State:      v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED,
			RecordedAt: timestamppb.New(f.clock.Now().Add(2 * time.Hour)),
		}}, 0)
		f.later(t, time.Hour)
		ahead := f.email(t, customer)
		assert.Equal(t, eligibility.StateOptedOut, ahead, "a refusal dated by a clock ahead of ours says its time")
	})
}

// The stamp row stays after the Erasure for the tracking refusal alone.
func TestAStoreRefusalWithoutItsTimeCountsAgainAfterAnErasure(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	refused := func(name string) {
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name, EmailSubscription: &v1.EmailSubscription{
			State: v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED,
		}}, 0)
	}
	refused("First")
	f.importAll(t, integrationstest.ChangingFeedPeople)
	f.subscribeHere(t)
	contactID := f.env.Unscoped.Contact.Query().Where(entcontact.EmailEQ(emailaddress.Address(feedCustomer))).OnlyIDX(t.Context())
	// test writes: the tracking refusal keeps the Contact's stamp row after the Erasure.
	_, err := testhelper.Module[*engagementtracking.Module](f.env).RecordByMember(t.Context(), f.member(), contactID, engagementtracking.MemberInput{
		Channel: channels.Email, Destination: feedCustomer, State: engagementtracking.Denied,
	})
	require.NoError(t, err)
	address := feedCustomer
	// test writes: the Erasure after which the store's refusal counts again.
	err = testhelper.Module[*contacterasure.UseCase](f.env).Erase(t.Context(), f.member(), contacterasure.Identifier{Address: &address},
		contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: fixtures.OwnerJohnID})
	require.NoError(t, err)

	refused("Again")
	f.later(t, time.Hour)

	again := f.contact(t, feedCustomer)
	state := f.email(t, again)
	assert.Equal(t, eligibility.StateOptedOut, state)
}

func TestACustomerTheAppRefusesIsSkippedAndNamed(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "broken", Email: "not an address"}, 48*time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)

		f.contact(t, feedCustomer)
		runs := f.syncRuns(t, integrationstest.ChangingFeedPeople)
		require.Equal(t, []ran{importRun(syncrun.Succeeded, importstream.Progress{Created: 1, Skipped: 1})}, ranOf(runs))
		assert.Equal(t, &syncedrecords.SkippedRecord{
			ID: "broken", Reason: syncrun.EmailInvalid,
		}, runs[0].LastSkipped)
	})
}

func TestACustomerTheAdapterCannotReturnIsSkippedByAnImportAndAReconciliation(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "broken", Email: "not an address"}, 48*time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, 24*time.Hour)
		f.feed.unreturned = []*v1.ImportOperation{unreturned("unread", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID)}
		f.importAll(t, integrationstest.ChangingFeedPeople)

		f.contact(t, feedCustomer)
		imported := f.syncRuns(t, integrationstest.ChangingFeedPeople)
		require.Equal(t, []ran{importRun(syncrun.Succeeded, importstream.Progress{Created: 1, Skipped: 2})}, ranOf(imported))
		assert.Equal(t, &syncedrecords.SkippedRecord{
			ID: "unread", Reason: syncrun.RecordUnreadable,
		}, imported[0].LastSkipped)

		f.feed.unreturned = []*v1.ImportOperation{unreturned("points", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE)}
		f.later(t, time.Hour)

		runs := f.syncRuns(t, integrationstest.ChangingFeedPeople)
		require.Equal(t, []ran{
			reconciliationRun(syncrun.Succeeded, importstream.Progress{Skipped: 1}),
			importRun(syncrun.Succeeded, importstream.Progress{Created: 1, Skipped: 2}),
		}, ranOf(runs))
		assert.Equal(t, &syncedrecords.SkippedRecord{
			ID: "points", Reason: syncrun.RecordUnsupported,
		}, runs[0].LastSkipped)
	})
}

func TestACustomerWithoutAnIDIsSkippedWithItsReason(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, 24*time.Hour)
		f.feed.unreturned = []*v1.ImportOperation{{Effect: &v1.ImportOperation_Customer{Customer: &v1.Customer{Email: "nobody@example.com"}}}}
		f.importAll(t, integrationstest.ChangingFeedPeople)

		runs := f.syncRuns(t, integrationstest.ChangingFeedPeople)
		require.Equal(t, []ran{importRun(syncrun.Succeeded, importstream.Progress{Created: 1, Skipped: 1})}, ranOf(runs))
		assert.Equal(t, &syncedrecords.SkippedRecord{
			Reason: syncrun.RecordUnreadable,
		}, runs[0].LastSkipped)
	})
}

func TestAStoresNamePastTheLimitIsLeftOutAndTheCustomerKept(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: strings.Repeat("n", 256), LastName: "Kept"}, 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)

		read := f.contact(t, feedCustomer)
		assert.Empty(t, lo.FromPtr(read.FirstName))
		assert.Equal(t, "Kept", lo.FromPtr(read.LastName))
	})
}

func TestNoChangeFallsBetweenAnImportAndItsFirstReconciliation(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Before"}, 24*time.Hour)
		// The source changes the customer once the import has read it, and the import takes long to
		// commit.
		f.feed.afterImportPage = func() {
			f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Meanwhile"}, 0)
			f.clock.Advance(3 * time.Hour)
		}
		f.importAll(t, integrationstest.ChangingFeedPeople)
		imported := f.contact(t, feedCustomer)
		require.Equal(t, "Before", lo.FromPtr(imported.FirstName))

		f.later(t, time.Hour)
		reconciled := f.contact(t, feedCustomer)
		assert.Equal(t, "Meanwhile", lo.FromPtr(reconciled.FirstName))
	})
}

func TestTheIntervalOfAStreamIsHeldAboveTheFloor(t *testing.T) {
	for _, tc := range []struct {
		name           string
		declared, want time.Duration
	}{
		{"the manifest's", 2 * time.Hour, 2 * time.Hour},
		{"below the floor", time.Second, 5 * time.Minute},
		{"none declared", 0, time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setupFeed(t, "embedded", tc.declared)
			f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Imported"}, 24*time.Hour)
			f.importAll(t, integrationstest.ChangingFeedPeople)
			for _, name := range []string{"First", "Second"} {
				before := lo.FromPtr(f.contact(t, feedCustomer).FirstName)
				f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name}, 0)
				f.later(t, tc.want-time.Second)
				early := f.contact(t, feedCustomer)
				require.Equal(t, before, lo.FromPtr(early.FirstName), "not due yet")
				f.later(t, time.Second)
				due := f.contact(t, feedCustomer)
				require.Equal(t, name, lo.FromPtr(due.FirstName))
			}
		})
	}
}

func TestOnlyAnImportedStreamIsReconciled(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	person := func(name string) *v1.Customer {
		return &v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name}
	}
	f.save(t, integrationstest.ChangingFeedPeople, importstream.Settings{SyncMode: "all", Mode: customerimportmode.All})
	f.changed(person("Configured"), 0)
	f.later(t, 2*time.Hour)
	unimported := f.contacts(t, feedCustomer)
	assert.Empty(t, unimported, "a stream no Member imported is not read")

	f.importAll(t, integrationstest.ChangingFeedPeople)
	f.save(t, integrationstest.ChangingFeedPeople, importstream.Settings{SyncMode: "all", Mode: customerimportmode.Disabled})
	f.changed(person("Disabled"), 0)
	f.later(t, 2*time.Hour)
	kept := f.contact(t, feedCustomer)
	assert.Equal(t, "Configured", lo.FromPtr(kept.FirstName), "a disabled import is not read")
}

func TestAReconciliationTakesTheFieldsTheImportSelects(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "First", LastName: "Last"}, 24*time.Hour)
	f.save(t, integrationstest.ChangingFeedPeople, importstream.Settings{
		SyncMode: "all", Mode: customerimportmode.Manual, Fields: []string{"email", "firstName"},
	})
	done := f.run(t, integrationstest.ChangingFeedPeople)
	require.Equal(t, importstream.Complete, done.State)
	f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Changed", LastName: "Changed"}, 0)
	f.later(t, time.Hour)
	read := f.contact(t, feedCustomer)
	assert.Equal(t, "Changed", lo.FromPtr(read.FirstName))
	assert.Empty(t, lo.FromPtr(read.LastName))
}

// What a service reports after its stream was connected is live: it creates the person it names. What
// happened before is history, and creates nobody (ADR 0399).
func TestAStreamOfEventsIsLiveFromItsImportOn(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.feed.RecordEvent("closed-0", "past-lead@example.com", "Ticket Closed", f.clock.Now().Add(-time.Hour).Truncate(time.Second))
		f.importAll(t, integrationstest.ChangingFeedHistory)
		f.clock.Advance(time.Minute)
		f.feed.RecordEvent("closed-1", feedCustomer, "Ticket Closed", f.clock.Now().Truncate(time.Second))
		recorded := func() int {
			t.Helper()
			events, err := testhelper.Module[*eventlog.UseCase](f.env).List(t.Context(), f.member(), eventlogpage.LogFilter{Action: "Ticket Closed"},
				pagination.Params{Page: 1, PageSize: 10})
			require.NoError(t, err)
			return len(events.Items)
		}
		f.later(t, time.Hour)
		require.Equal(t, 1, recorded())
		customer := f.contact(t, feedCustomer)
		state := f.email(t, customer)
		assert.NotEqual(t, eligibility.StateMayReceive, state, "an occurrence is no consent")
		past := f.contacts(t, "past-lead@example.com")
		assert.Empty(t, past)
		// The next window overlaps this one: the event is read again and recorded once.
		f.later(t, time.Hour)
		assert.Equal(t, 1, recorded())
	})
}

// An import started again while the service had news keeps it news: the moment the stream was
// connected does not move, and an import judges by it as a reconciliation does (ADR 0399).
func TestAnImportStartedAgainLosesNoOneNew(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.importAll(t, integrationstest.ChangingFeedHistory)
		f.clock.Advance(30 * time.Minute)
		f.feed.RecordEvent("closed-1", feedCustomer, "Ticket Closed", f.clock.Now().Truncate(time.Second))
		f.clock.Advance(20 * time.Minute)

		again := f.run(t, integrationstest.ChangingFeedHistory)
		require.Equal(t, importstream.Complete, again.State)

		imported := f.contact(t, feedCustomer)
		assert.Equal(t, feedCustomer, emailOf(imported))
		f.feed.RecordEvent("closed-2", "second@example.com", "Ticket Closed", f.clock.Now().Add(-10*time.Minute).Truncate(time.Second))
		third := f.run(t, integrationstest.ChangingFeedHistory)
		require.Equal(t, importstream.Complete, third.State)
		second := f.contact(t, "second@example.com")
		assert.Equal(t, "second@example.com", emailOf(second), "a third import still goes by the first")
	})
}

// groupedFeed is the changing feed whose customers stream takes the group to read, named in each
// customer's address.
type groupedFeed struct {
	*integrationstest.ChangingFeed

	// afterWindowPage, when set, runs once, after the next page of a window is read.
	afterWindowPage func()
}

func (f *groupedFeed) Provider() providerexec.Provider {
	provider := f.ChangingFeed.Provider()
	provider.Manifest = f.Manifest()
	provider.ImportStreams = f
	return provider
}

func (f *groupedFeed) Manifest() *v1.ProviderManifest {
	manifest := f.ChangingFeed.Manifest()
	manifest.DataSource.ImportStreams[0].ParametersSchemaJson = `{"type":"object","additionalProperties":false,"required":["group"],
		"properties":{"group":{"type":"string","title":"Group","enum":["members","guests"]}}}`
	return manifest
}

func (f *groupedFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	page, err := f.ChangingFeed.ReadImportPage(ctx, req)
	if err != nil {
		return nil, err
	}
	page.Operations = lo.Filter(page.GetOperations(), func(op *v1.ImportOperation, _ int) bool {
		return strings.HasPrefix(op.GetCustomer().GetEmail(), req.GetParameters()["group"])
	})
	if hook := f.afterWindowPage; hook != nil && req.GetWindow().GetUpdatedFrom() != "" {
		f.afterWindowPage = nil
		hook()
	}
	return page, nil
}

func TestReconciliationTakesTheSettingsSavedWhileItRead(t *testing.T) {
	feed := &groupedFeed{ChangingFeed: &integrationstest.ChangingFeed{Interval: time.Hour}}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(feed.Provider()), testhelper.WithClock(clock.Now))
	f := &feedImport{env: env, clock: clock}
	f.connect(t)
	save := func(group string) {
		f.save(t, integrationstest.ChangingFeedPeople, importstream.Settings{
			SyncMode: "all", Parameters: map[string]string{"group": group}, Mode: customerimportmode.All,
		})
	}
	save("members")
	done := f.run(t, integrationstest.ChangingFeedPeople)
	require.Equal(t, importstream.Complete, done.State)
	for _, email := range []string{"members-late@example.com", "guests-late@example.com"} {
		feed.ChangeCustomer(&v1.Customer{ExternalId: email, Email: email, FirstName: "Late"}, clock.Now())
	}

	feed.afterWindowPage = func() { save("guests") }
	f.later(t, time.Hour)
	f.later(t, time.Hour)

	members := f.contacts(t, "members-late@example.com")
	assert.Empty(t, members, "a page read with the old settings is not applied")
	f.contact(t, "guests-late@example.com")
}
