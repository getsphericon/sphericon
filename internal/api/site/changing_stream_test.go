package site_test

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	entcontact "github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// changingFeed is the adapter whose streams read changes, meeting a test after a page of an import
// was read and before it is committed.
type changingFeed struct {
	*integrationstest.ChangingFeed

	// afterImportPage, when set, runs once, after the next page of an import is read.
	afterImportPage func()
	// outage, while set, fails every read of a window with a text only the Provider knows.
	outage atomic.Bool
	// unreturned ends every read to the end with these records, which the adapter cannot return.
	unreturned []*v1.ImportOperation
}

func (f *changingFeed) Provider() providerexec.Provider {
	provider := f.ChangingFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *changingFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if f.outage.Load() && req.GetWindow().GetUpdatedFrom() != "" {
		return nil, errors.New(providerText)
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

type feedImport struct {
	env        *testhelper.TestEnv
	feed       *changingFeed
	clock      *testhelper.Clock
	owner      *siteapi.Client
	workspace  siteapi.EntityID
	connection siteapi.EntityID
}

const feedCustomer = "feed-customer@example.com"

// setupFeed connects an account of the changing feed, whose streams declare interval.
func setupFeed(t *testing.T, mode string, interval time.Duration) *feedImport {
	t.Helper()
	feed := &changingFeed{ChangingFeed: &integrationstest.ChangingFeed{Interval: interval}}
	execution := testhelper.WithEmbeddedProvider(feed.Provider())
	if mode == "grpc" {
		execution = configuredProviderExecution(t, feed.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now))
	f := &feedImport{env: env, feed: feed, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	// test writes: authorize the account the test imports from.
	account, err := f.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.ChangingFeedID, Name: "Feed",
		Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	f.connection = account.ID
	return f
}

func (f *feedImport) stream(id string) streamImportAt {
	return streamImportAt{WorkspaceID: f.workspace, ConnectionID: f.connection, StreamID: id}
}

// changed stores the customer as it was changed ago before now, which no webhook reports.
func (f *feedImport) changed(customer *v1.Customer, ago time.Duration) {
	f.feed.ChangeCustomer(customer, f.clock.Now().Add(-ago).Truncate(time.Second))
}

// importAll saves and runs the import of the stream to its end.
func (f *feedImport) importAll(t *testing.T, streamID string) {
	t.Helper()
	input := &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}}
	if streamID == integrationstest.ChangingFeedPeople {
		input.Mode = siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll)
	}
	saveStreamImport(t, f.owner, f.stream(streamID), input)
	done := runStreamImport(t, f.env, f.owner, f.stream(streamID))
	require.Equal(t, siteapi.StreamImportStateComplete, done.State)
}

// later is wait passing and the reconciliations then due.
func (f *feedImport) later(t *testing.T, wait time.Duration) {
	t.Helper()
	f.clock.Advance(wait)
	reconcileStreams(t, f.env)
}

func (f *feedImport) contacts(t *testing.T, email string) []siteapi.SiteContactResource {
	t.Helper()
	list, err := f.owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: f.workspace, Search: siteapi.NewOptString(email)})
	require.NoError(t, err)
	return lo.Map(list.Items, func(item siteapi.SiteContactListItem, _ int) siteapi.SiteContactResource {
		contact, err := f.owner.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceID: f.workspace, ContactID: item.ID})
		require.NoError(t, err)
		return *contact
	})
}

func (f *feedImport) contact(t *testing.T, email string) siteapi.SiteContactResource {
	t.Helper()
	found := f.contacts(t, email)
	emails := lo.Map(found, func(contact siteapi.SiteContactResource, _ int) string { return contact.Email })
	require.ElementsMatch(t, []string{email}, emails)
	return found[0]
}

// audience is how many Contacts a Segment of the entry holds, and how many of them marketing email
// would reach.
func (f *feedImport) audience(t *testing.T, entry string) (count, recipients int64) {
	t.Helper()
	// test writes: a preview counts the Segment and stores nothing.
	preview, err := f.owner.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[`+entry+`]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	return int64(preview.Count), int64(preview.Recipients.Value)
}

func tierIs(tier string) string {
	return `{"kind":"customField","key":"fixture-changing-feed.custom.tier","test":{"kind":"text","operator":"eq","value":"` + tier + `"}}`
}

func emailIs(address string) string {
	return `{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"` + address + `"}}`
}

func (f *feedImport) email(t *testing.T, contact siteapi.SiteContactResource) siteapi.ChannelState {
	t.Helper()
	return siteChannelOf(t, f.owner, siteapi.SiteContactConsentsGetParams{WorkspaceID: f.workspace, ContactID: contact.ID}, siteapi.ChannelStateChannelEmail).State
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
	// test writes: the person's own act every caller weighs a store's refusal against
	err = f.env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(),
		siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, link, "/e/confirm/")})
	require.NoError(t, err)
	state := f.email(t, customer)
	require.Equal(t, siteapi.ChannelStateMayReceive, state)
}

func inBothFeedModes(t *testing.T, test func(t *testing.T, mode string)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, mode) })
	}
}

func subscribed(customer *v1.Customer) *v1.Customer {
	return withSubscription(customer, v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED, time.Now().Add(-time.Hour))
}

func unsubscribed(customer *v1.Customer, at time.Time) *v1.Customer {
	return withSubscription(customer, v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED, at)
}

func withSubscription(customer *v1.Customer, state v1.EmailSubscriptionState, at time.Time) *v1.Customer {
	customer.EmailSubscription = &v1.EmailSubscription{State: state, RecordedAt: timestamppb.New(at)}
	return customer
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
		count, _ := f.audience(t, tierIs("Before"))
		require.EqualValues(t, 1, count)

		f.changed(customer("After", "", "moved@example.com"), 0)
		f.later(t, time.Hour)

		read := f.contact(t, feedCustomer)
		assert.Equal(t, "After", read.FirstName, "a value the source gives replaces the stored one")
		assert.Equal(t, "Kept", read.LastName, "a field the source leaves out keeps its value")
		moved := f.contacts(t, "moved@example.com")
		assert.Empty(t, moved, "an alias key is only filled")
		count, _ = f.audience(t, tierIs("After"))
		assert.EqualValues(t, 1, count, "Segments follow")
		count, _ = f.audience(t, tierIs("Before"))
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

		count, recipients := f.audience(t, emailIs(feedCustomer))
		assert.EqualValues(t, 1, count)
		assert.EqualValues(t, 1, recipients, "the store's subscription is the customer's consent")
		renamed, suppressed, after := f.contact(t, fixtures.ContactBouncedEmail), f.email(t, bounced), f.email(t, optedOut)
		assert.Equal(t, "Bounced", renamed.FirstName)
		assert.Equal(t, siteapi.ChannelStateSuppressed, suppressed)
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
		assert.Equal(t, siteapi.ChannelStateOptedOut, imported)
		reachable := f.email(t, customer)
		require.Equal(t, siteapi.ChannelStateMayReceive, reachable)

		f.changed(unsubscribed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, f.clock.Now()), 0)
		f.later(t, time.Hour)
		left := f.email(t, customer)
		assert.Equal(t, siteapi.ChannelStateOptedOut, left)

		// Only the person lifts an Unsubscribe: a box ticked again in the store does not.
		f.changed(withSubscription(&v1.Customer{ExternalId: "person-1", Email: feedCustomer},
			v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED, f.clock.Now()), 0)
		f.later(t, time.Hour)
		still := f.email(t, customer)
		assert.Equal(t, siteapi.ChannelStateOptedOut, still)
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
		require.Equal(t, siteapi.ChannelStateOptedOut, reported)

		// The person subscribes here afterwards, by their own act.
		f.subscribeHere(t)

		store("Renamed", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		read := f.contact(t, feedCustomer)
		require.Equal(t, "Renamed", read.FirstName)
		repeated := f.email(t, read)
		assert.Equal(t, siteapi.ChannelStateMayReceive, repeated, "the store repeats what it said before the return")

		store("Back", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED)
		f.later(t, time.Hour)
		store("Gone", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		anew := f.email(t, customer)
		assert.Equal(t, siteapi.ChannelStateOptedOut, anew, "a refusal after a subscription is a new one")

		f.subscribeHere(t)
		store("Silent", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSPECIFIED)
		f.later(t, time.Hour)
		store("Left", v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED)
		f.later(t, time.Hour)
		left := f.email(t, customer)
		assert.Equal(t, siteapi.ChannelStateOptedOut, left, "a refusal after the store said nothing is a new one")

		f.subscribeHere(t)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Ahead", EmailSubscription: &v1.EmailSubscription{
			State:      v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED,
			RecordedAt: timestamppb.New(f.clock.Now().Add(2 * time.Hour)),
		}}, 0)
		f.later(t, time.Hour)
		ahead := f.email(t, customer)
		assert.Equal(t, siteapi.ChannelStateOptedOut, ahead, "a refusal dated by a clock ahead of ours says its time")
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
	_, err := recordTracking(t.Context(), f.owner, siteapi.EngagementTrackingStateDenied, trackingOfEmail(feedCustomer), contactID)
	require.NoError(t, err)
	err = eraseByEmail(t, f.owner, f.workspace, feedCustomer)
	require.NoError(t, err)

	refused("Again")
	f.later(t, time.Hour)

	again := f.contact(t, feedCustomer)
	state := f.email(t, again)
	assert.Equal(t, siteapi.ChannelStateOptedOut, state)
}

func TestACustomerTheAppRefusesIsSkippedAndNamed(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "broken", Email: "not an address"}, 48*time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)

		f.contact(t, feedCustomer)
		runs := syncRuns(t, f.owner, f.stream(integrationstest.ChangingFeedPeople))
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 1})}, ranOf(runs))
		assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
			ID: "broken", Reason: siteapi.SyncRunSkipReasonEmailInvalid,
		}), runs[0].LastSkipped)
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
		people := f.stream(integrationstest.ChangingFeedPeople)
		imported := syncRuns(t, f.owner, people)
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 2})}, ranOf(imported))
		assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
			ID: "unread", Reason: siteapi.SyncRunSkipReasonRecordUnreadable,
		}), imported[0].LastSkipped)

		f.feed.unreturned = []*v1.ImportOperation{unreturned("points", v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE)}
		f.later(t, time.Hour)

		runs := syncRuns(t, f.owner, people)
		require.Equal(t, []ran{
			reconciliationRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Skipped: 1}),
			importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 2}),
		}, ranOf(runs))
		assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
			ID: "points", Reason: siteapi.SyncRunSkipReasonRecordUnsupported,
		}), runs[0].LastSkipped)
	})
}

func TestACustomerWithoutAnIDIsSkippedWithItsReason(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, 24*time.Hour)
		f.feed.unreturned = []*v1.ImportOperation{{Effect: &v1.ImportOperation_Customer{Customer: &v1.Customer{Email: "nobody@example.com"}}}}
		f.importAll(t, integrationstest.ChangingFeedPeople)

		runs := syncRuns(t, f.owner, f.stream(integrationstest.ChangingFeedPeople))
		require.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1, Skipped: 1})}, ranOf(runs))
		assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
			Reason: siteapi.SyncRunSkipReasonRecordUnreadable,
		}), runs[0].LastSkipped)
	})
}

func TestAStoresNamePastTheLimitIsLeftOutAndTheCustomerKept(t *testing.T) {
	inBothFeedModes(t, func(t *testing.T, mode string) {
		t.Helper()
		f := setupFeed(t, mode, time.Hour)
		f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: strings.Repeat("n", 256), LastName: "Kept"}, 24*time.Hour)
		f.importAll(t, integrationstest.ChangingFeedPeople)

		read := f.contact(t, feedCustomer)
		assert.Empty(t, read.FirstName)
		assert.Equal(t, "Kept", read.LastName)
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
		require.Equal(t, "Before", imported.FirstName)

		f.later(t, time.Hour)
		reconciled := f.contact(t, feedCustomer)
		assert.Equal(t, "Meanwhile", reconciled.FirstName)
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
				before := f.contact(t, feedCustomer).FirstName
				f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name}, 0)
				f.later(t, tc.want-time.Second)
				early := f.contact(t, feedCustomer)
				require.Equal(t, before, early.FirstName, "not due yet")
				f.later(t, time.Second)
				due := f.contact(t, feedCustomer)
				require.Equal(t, name, due.FirstName)
			}
		})
	}
}

func TestOnlyAnImportedStreamIsReconciled(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	person := func(name string) *v1.Customer {
		return &v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: name}
	}
	saveStreamImport(t, f.owner, f.stream(integrationstest.ChangingFeedPeople), &siteapi.SetStreamImportInput{
		SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}, Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll),
	})
	f.changed(person("Configured"), 0)
	f.later(t, 2*time.Hour)
	unimported := f.contacts(t, feedCustomer)
	assert.Empty(t, unimported, "a stream no Member imported is not read")

	f.importAll(t, integrationstest.ChangingFeedPeople)
	saveStreamImport(t, f.owner, f.stream(integrationstest.ChangingFeedPeople), &siteapi.SetStreamImportInput{
		SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}, Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeDisabled),
	})
	f.changed(person("Disabled"), 0)
	f.later(t, 2*time.Hour)
	kept := f.contact(t, feedCustomer)
	assert.Equal(t, "Configured", kept.FirstName, "a disabled import is not read")
}

func TestAReconciliationTakesTheFieldsTheImportSelects(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "First", LastName: "Last"}, 24*time.Hour)
	at := f.stream(integrationstest.ChangingFeedPeople)
	saveStreamImport(t, f.owner, at, &siteapi.SetStreamImportInput{
		SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}, Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual),
		Fields: []string{"email", "firstName"},
	})
	done := runStreamImport(t, f.env, f.owner, at)
	require.Equal(t, siteapi.StreamImportStateComplete, done.State)
	f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer, FirstName: "Changed", LastName: "Changed"}, 0)
	f.later(t, time.Hour)
	read := f.contact(t, feedCustomer)
	assert.Equal(t, "Changed", read.FirstName)
	assert.Empty(t, read.LastName)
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
			events, err := f.owner.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceID: f.workspace, Action: siteapi.NewOptString("Ticket Closed")})
			require.NoError(t, err)
			return len(events.Items)
		}
		f.later(t, time.Hour)
		require.Equal(t, 1, recorded())
		customer := f.contact(t, feedCustomer)
		state := f.email(t, customer)
		assert.NotEqual(t, siteapi.ChannelStateMayReceive, state, "an occurrence is no consent")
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

		again := runStreamImport(t, f.env, f.owner, f.stream(integrationstest.ChangingFeedHistory))
		require.Equal(t, siteapi.StreamImportStateComplete, again.State)

		imported := f.contact(t, feedCustomer)
		assert.Equal(t, feedCustomer, imported.Email)
		f.feed.RecordEvent("closed-2", "second@example.com", "Ticket Closed", f.clock.Now().Add(-10*time.Minute).Truncate(time.Second))
		third := runStreamImport(t, f.env, f.owner, f.stream(integrationstest.ChangingFeedHistory))
		require.Equal(t, siteapi.StreamImportStateComplete, third.State)
		second := f.contact(t, "second@example.com")
		assert.Equal(t, "second@example.com", second.Email, "a third import still goes by the first")
	})
}

func TestTheCatalogSaysHowAStreamGetsLaterChanges(t *testing.T) {
	f := setupFeed(t, "embedded", time.Second)
	catalog, err := f.owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	streams := func(provider string) map[string]siteapi.OptSiteStreamReconciliation {
		entry, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == provider })
		require.True(t, found, provider)
		return lo.SliceToMap(entry.DataSource.Value.ImportStreams, func(stream siteapi.SiteImportStream) (string, siteapi.OptSiteStreamReconciliation) {
			return stream.ID, stream.Reconciliation
		})
	}
	every := func(minutes int32, whileSubscribed bool) siteapi.OptSiteStreamReconciliation {
		return siteapi.NewOptSiteStreamReconciliation(siteapi.SiteStreamReconciliation{EveryMinutes: minutes, WhileSubscribed: whileSubscribed})
	}
	assert.Equal(t, every(5, false), streams(integrationstest.ChangingFeedID)[integrationstest.ChangingFeedPeople], "the interval in force")
	shop := streams(shopify.ID)
	assert.Equal(t, every(60, false), shop["customers"])
	assert.Equal(t, every(5, true), shop["orders"])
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
	manifest.DataSource.ImportStreams[0].ParametersSchemaJson = `{"type":"object","additionalProperties":false,"required":["group"],` +
		`"properties":{"group":{"type":"string","title":"Group","enum":["members","guests"]}}}`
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
	f := &feedImport{env: env, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	// test writes: authorize the account the test imports from.
	account, err := f.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.ChangingFeedID, Name: "Feed",
		Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	f.connection = account.ID
	people := f.stream(integrationstest.ChangingFeedPeople)
	save := func(group string) {
		saveStreamImport(t, f.owner, people, &siteapi.SetStreamImportInput{
			SyncMode: "all", Parameters: siteapi.ImportStreamParameters{"group": group},
			Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll),
		})
	}
	save("members")
	done := runStreamImport(t, env, f.owner, people)
	require.Equal(t, siteapi.StreamImportStateComplete, done.State)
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
