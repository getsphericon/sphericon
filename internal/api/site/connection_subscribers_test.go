package site_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionsubscriber"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An Owner or Admin vouches for the subscribers of a Connection (ADR 0428): the addresses its service said
// are subscribed count as verified, of the people whose consent is recorded.

// letterboxFeed is the service of Letterbox's Connections, whose one page of customers the test sets.
type letterboxFeed struct {
	integrationstest.CustomerFeed

	customers []*v1.Customer
}

func (f *letterboxFeed) Provider() providerexec.Provider {
	provider := f.CustomerFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *letterboxFeed) ReadImportPage(_ context.Context, _ *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	return &v1.ReadImportPageResponse{Complete: true, Checkpoint: []byte("end"), Operations: lo.Map(f.customers,
		func(c *v1.Customer, _ int) *v1.ImportOperation {
			return &v1.ImportOperation{Effect: &v1.ImportOperation_Customer{Customer: c}}
		})}, nil
}

// subscriber is a customer the service says is subscribed; reader one of whom it says nothing.
func subscriber(email string) *v1.Customer {
	return &v1.Customer{ExternalId: email, Email: email, EmailSubscription: &v1.EmailSubscription{State: v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED}}
}

// clicked is a subscriber of whom the service recorded, at the time given, that they pressed a link in an email
// to the address. A zero time is one the service does not say.
func clicked(email string, at time.Time) *v1.Customer {
	c := subscriber(email)
	c.EmailProven = true
	if !at.IsZero() {
		c.EmailSubscription.RecordedAt = timestamppb.New(at)
	}
	return c
}

// unsubscriber is a customer the service says left its list.
func unsubscriber(email string) *v1.Customer {
	return &v1.Customer{ExternalId: email, Email: email, EmailSubscription: &v1.EmailSubscription{State: v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED}}
}

func reader(email string) *v1.Customer { return &v1.Customer{ExternalId: email, Email: email} }

// proven is the customer whose record says that they clicked, whatever it says of the list.
func proven(c *v1.Customer) *v1.Customer {
	c.EmailProven = true
	return c
}

// ofRecord is the customer under another record of the service.
func ofRecord(record string, c *v1.Customer) *v1.Customer {
	c.ExternalId = record
	return c
}

// letterbox is the app over the Workspace Letterbox, whose Contacts are named after the state their address is in.
type letterbox struct {
	*tideEnv

	feed *letterboxFeed
}

func newLetterbox(t *testing.T) *letterbox {
	t.Helper()
	feed := &letterboxFeed{}
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(feed.Provider()), testhelper.WithEmbeddedProvider(integrationstest.SupportDesk{}.Provider()))
	return &letterbox{tideEnv: env, feed: feed}
}

// read runs the import of the Connection's people once: customers is what its service holds.
func (l *letterbox) read(t *testing.T, connectionID int64, customers ...*v1.Customer) {
	t.Helper()
	l.feed.customers = customers
	outcome := l.workIn(t.Context(), fixtures.LetterboxID, connectionID, "people")
	require.NoError(t, outcome.Err)
}

// settle runs the job that brings the Contacts of the Connection in line with a setting turned on or off.
func (l *letterbox) settle(t *testing.T, connectionID int64, on bool) {
	t.Helper()
	l.EnqueueJob(t, connectionsubscribers.SettleArgs{WorkspaceID: fixtures.LetterboxID, ConnectionID: connectionID, On: on})
	l.PerformEnqueuedJobs(t, connectionsubscribers.SettleArgs{})
}

// queuedSettings are the settings whose jobs wait.
func (l *letterbox) queuedSettings(t *testing.T) []bool {
	t.Helper()
	return lo.Map(l.JobsOf(t, connectionsubscribers.SettleArgs{}.Kind()), func(args map[string]any, _ int) bool { return args["on"].(bool) })
}

// addressProof is how an address is verified, and through which Connection: of another proof the id left in the
// row says nothing.
type addressProof struct {
	via          emailverifiedvia.Via
	connectionID int64
}

var (
	byServer = addressProof{via: emailverifiedvia.Server}
	byClick  = addressProof{via: emailverifiedvia.Person}
	unproven = addressProof{}
)

func byWord(connectionID int64) addressProof {
	return addressProof{emailverifiedvia.Connection, connectionID}
}

// proofs are how the addresses of Letterbox are verified, a Captured proof counting for none.
func (l *letterbox) proofs(t *testing.T, emails ...string) map[string]addressProof {
	t.Helper()
	people, err := l.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.LetterboxID),
		contact.EmailIn(lo.Map(emails, func(email string, _ int) emailaddress.Address { return emailaddress.Address(email) })...)).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(people, func(person *ent.Contact) (string, addressProof) {
		proof := addressProof{via: lo.FromPtr(person.EmailVerifiedVia)}
		if person.EmailVerifiedAt == nil || person.EmailVerifiedCaptured {
			proof = unproven
		}
		if proof.via == emailverifiedvia.Connection {
			proof.connectionID = lo.FromPtr(person.EmailVerifiedConnectionID)
		}
		return string(lo.FromPtr(person.Email)), proof
	})
}

// verification is a stored Event of an address that became verified.
type verification struct {
	email   string
	history bool
}

func (l *letterbox) verifications(t *testing.T) []verification {
	t.Helper()
	rows, err := l.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.LetterboxID), event.Action("email.verified")).WithContact().All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(e *ent.Event, _ int) verification {
		return verification{string(lo.FromPtr(e.Edges.Contact.Email)), events.WasHistory(e)}
	})
}

// subscriberOf is the Connection's row of the address, nil when its service does not call it subscribed.
func (l *letterbox) subscriberOf(t *testing.T, connectionID int64, email string) *ent.ConnectionSubscriber {
	t.Helper()
	rows, err := l.Unscoped.ConnectionSubscriber.Query().
		Where(connectionsubscriber.ConnectionID(connectionID), connectionsubscriber.Email(emailaddress.Address(email))).All(t.Context())
	require.NoError(t, err)
	return lo.FirstOrEmpty(rows)
}

// vouchedSince is when somebody began to vouch for the subscribers of the Connection.
func (l *letterbox) vouchedSince(t *testing.T, connectionID int64) *time.Time {
	t.Helper()
	row, err := l.Unscoped.Connection.Get(t.Context(), connectionID)
	require.NoError(t, err)
	return row.SubscribersVouchedSince
}

func letterboxSetting(connectionID int64) siteapi.SiteConnectionsUpdateParams {
	return siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.LetterboxID), ConnectionID: eid(connectionID)}
}

func TestSiteConnectionsUpdateVouchesForTheSubscribers(t *testing.T) {
	l := newLetterbox(t)
	admin := l.SiteActor(t, fixtures.LetterboxAdminEmail)
	form := fakeConnectionForm(gofakeit.New(1))
	form.VouchForSubscribers = siteapi.NewOptBool(true)

	connection, err := admin.SiteConnectionsUpdate(t.Context(), form, letterboxSetting(fixtures.ConnectionLetterboxUnvouchedID))

	require.NoError(t, err)
	assert.False(t, connection.SubscribersVouchedSince.Null)
	since := l.vouchedSince(t, fixtures.ConnectionLetterboxUnvouchedID)
	require.NotNil(t, since)
	assert.WithinDuration(t, l.clock.Now(), *since, time.Second)
	queued := l.queuedSettings(t)
	assert.Equal(t, []bool{true}, queued)
	said := wordsInTheAuditLog(t, l.TestEnv)
	assert.Equal(t, []string{testhelper.ID(fixtures.LetterboxAdminID) + " on=true"}, said)
}

func TestSiteConnectionsUpdateTakesTheWordForTheSubscribersBack(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
	form := fakeConnectionForm(gofakeit.New(1))
	form.VouchForSubscribers = siteapi.NewOptBool(false)

	connection, err := owner.SiteConnectionsUpdate(t.Context(), form, letterboxSetting(fixtures.ConnectionLetterboxVouchedID))

	require.NoError(t, err)
	assert.True(t, connection.SubscribersVouchedSince.Null)
	since := l.vouchedSince(t, fixtures.ConnectionLetterboxVouchedID)
	assert.Nil(t, since)
	queued := l.queuedSettings(t)
	assert.Equal(t, []bool{false}, queued)
	said := wordsInTheAuditLog(t, l.TestEnv)
	assert.Equal(t, []string{testhelper.ID(fixtures.LetterboxOwnerID) + " on=false"}, said)
}

// An edit of something else keeps the setting, and since when it is on.
func TestSiteConnectionsUpdateOfAnotherFieldKeepsTheWordForTheSubscribers(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
	form := fakeConnectionForm(gofakeit.New(1))
	before := l.vouchedSince(t, fixtures.ConnectionLetterboxVouchedID)

	_, err := owner.SiteConnectionsUpdate(t.Context(), form, letterboxSetting(fixtures.ConnectionLetterboxVouchedID))

	require.NoError(t, err)
	after := l.vouchedSince(t, fixtures.ConnectionLetterboxVouchedID)
	assert.Equal(t, before, after)
	queued := l.queuedSettings(t)
	assert.Empty(t, queued)
}

// A Member is told whose word an address rests on, also once that Connection is deleted. The release before this
// one writes another proof and leaves the id, which says nothing then (ADR 0368).
func TestSiteContactConsentsGetNamesTheConnectionAnAddressRestsOn(t *testing.T) {
	for name, tt := range map[string]struct {
		contactID int64
		want      siteapi.NilConsentConnection
	}{
		"on the word for it": {fixtures.ContactLetterboxWordID,
			siteapi.NewNilConsentConnection(siteapi.ConsentConnection{ID: eid(fixtures.ConnectionLetterboxVouchedID), Name: "Vouched"})},
		"on the word for a deleted one": {fixtures.ContactLetterboxDeletedID,
			siteapi.NewNilConsentConnection(siteapi.ConsentConnection{ID: eid(fixtures.ConnectionLetterboxDeletedID), Name: "Deleted"})},
		"on the server's, with an id left behind": {fixtures.ContactLetterboxEndedServerID, siteapi.NilConsentConnection{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			member := l.SiteActor(t, fixtures.LetterboxMemberEmail)
			params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.LetterboxID), ContactID: eid(tt.contactID)}

			consents, err := member.SiteContactConsentsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tt.want, consents.EmailVerifiedThrough)
		})
	}
}

func TestSiteConnectionsUpdateRefusesTheWordForTheSubscribers(t *testing.T) {
	for name, tt := range map[string]struct {
		member       string
		connectionID int64
		status       int
	}{
		"to a Member": {fixtures.LetterboxMemberEmail, fixtures.ConnectionLetterboxUnvouchedID, http.StatusForbidden},
		"before the service named any subscriber": {fixtures.LetterboxOwnerEmail, fixtures.ConnectionLetterboxRereadingID, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			client := l.SiteActor(t, tt.member)
			form := fakeConnectionForm(gofakeit.New(1))
			form.VouchForSubscribers = siteapi.NewOptBool(true)

			_, err := client.SiteConnectionsUpdate(t.Context(), form, letterboxSetting(tt.connectionID))

			testhelper.SiteRefusal(t, err, tt.status)
			since := l.vouchedSince(t, tt.connectionID)
			assert.Nil(t, since)
			queued := l.queuedSettings(t)
			assert.Empty(t, queued)
		})
	}
}

// What is counted are the subscribers a word would verify: whose Contact holds the address, whose consent stands
// and who have no proof, one of a Captured message being none (ADR 0058).
func TestSiteConnectionsGetTellsOfTheSubscribers(t *testing.T) {
	for name, tt := range map[string]struct {
		connectionID int64
		want         siteapi.OptConnectionSubscribers
		vouched      bool
	}{
		"nobody vouches":     {fixtures.ConnectionLetterboxUnvouchedID, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{Unverified: 4}), false},
		"all are verified":   {fixtures.ConnectionLetterboxAlsoVouchedID, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{}), true},
		"none was named yet": {fixtures.ConnectionLetterboxRereadingID, siteapi.OptConnectionSubscribers{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.LetterboxID), ConnectionID: eid(tt.connectionID)}

			connection, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tt.want, connection.Subscribers)
			assert.Equal(t, !tt.vouched, connection.SubscribersVouchedSince.Null)
		})
	}
}

func TestSiteConnectionsGetTellsThatTheSubscribersAreBroughtInLine(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
	l.EnqueueJob(t, connectionsubscribers.SettleArgs{WorkspaceID: fixtures.LetterboxID, ConnectionID: fixtures.ConnectionLetterboxPromisedID, On: true})
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.LetterboxID), ConnectionID: eid(fixtures.ConnectionLetterboxPromisedID)}

	connection, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionSubscribers{Unverified: 2, Applying: true}, connection.Subscribers.Value)
}

// An import the release before this one ran brought consents and kept no subscriber: a new import brings them. One
// that has read nothing yet brought nobody.
func TestSiteConnectionsGetTellsThatANewImportBringsTheSubscribers(t *testing.T) {
	for name, tt := range map[string]struct {
		owner                     string
		workspaceID, connectionID int64
		unread                    bool
	}{
		"never imported":                    {fixtures.ReadersOwnerEmail, fixtures.ReadersID, fixtures.ConnectionReadersMembersID, false},
		"imported by a release before":      {fixtures.ReadersOwnerEmail, fixtures.ReadersID, fixtures.ConnectionReadersImportedID, true},
		"a new import has read nothing yet": {fixtures.LetterboxOwnerEmail, fixtures.LetterboxID, fixtures.ConnectionLetterboxRereadingID, true},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			owner := l.SiteActor(t, tt.owner)

			connection, err := owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: eid(tt.workspaceID), ConnectionID: eid(tt.connectionID)})

			require.NoError(t, err)
			assert.Equal(t, tt.unread, connection.SubscribersUnread)
			assert.False(t, connection.Subscribers.Set)
		})
	}
}

func TestANewImportBringsTheSubscribersAReleaseBeforeDidNotKeep(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.ReadersOwnerEmail)
	l.feed.customers = []*v1.Customer{subscriber(fixtures.ReadersImportedEmail)}
	params := siteapi.SiteStreamImportsStartParams{WorkspaceID: eid(fixtures.ReadersID), ConnectionID: eid(fixtures.ConnectionReadersImportedID), StreamID: "people"}

	// test writes: the import is the operation under test
	_, err := owner.SiteStreamImportsStart(t.Context(), params)
	l.PerformEnqueuedJobs(t, connections.StreamReadArgs{})

	require.NoError(t, err)
	module := testhelper.Module[*connectionsubscribers.Module](l.TestEnv)
	unread, err := module.Unread(t.Context(), scoped.New(l.DB, fixtures.ReadersID), fixtures.ConnectionReadersImportedID, "fixture-customer-feed")
	require.NoError(t, err)
	assert.False(t, unread)
	told, err := module.Read(t.Context(), scoped.New(l.DB, fixtures.ReadersID), fixtures.ConnectionReadersImportedID)
	require.NoError(t, err)
	assert.Equal(t, &connectionsubscribers.Told{Unverified: 1}, told)
}

func TestExternalConnectionsGetTellsSinceWhenTheSubscribersAreVouchedFor(t *testing.T) {
	l := newLetterbox(t)
	client := l.ExternalWithToken(t, l.ScopedBearerFor(t, fixtures.LetterboxID, apitokens.ScopeIntegrationsRead))
	since := l.vouchedSince(t, fixtures.ConnectionLetterboxVouchedID)

	connection, err := client.ConnectionsGet(t.Context(), externalapi.ConnectionsGetParams{ConnectionID: externalapi.EntityID(testhelper.ID(fixtures.ConnectionLetterboxVouchedID))})

	require.NoError(t, err)
	assert.Equal(t, since.UTC(), time.Time(connection.Response.SubscribersVouchedSince.Value).UTC())
}

// The word verifies who has no proof yet, a Captured click being none (ADR 0058), of those whose Contact holds
// the address the service named and whose consent stands. The person did nothing today: it is history.
func TestTheWordVerifiesTheSubscribersOfItsConnection(t *testing.T) {
	l := newLetterbox(t)

	l.settle(t, fixtures.ConnectionLetterboxPromisedID, true)
	// River runs a job again after a worker is lost.
	l.settle(t, fixtures.ConnectionLetterboxPromisedID, true)

	proofs := l.proofs(t, fixtures.ContactLetterboxPromisedEmail, fixtures.ContactLetterboxPromisedCapturedEmail, fixtures.ContactLetterboxPromisedServerEmail,
		fixtures.ContactLetterboxPromisedWithdrawnEmail, fixtures.ContactLetterboxPromisedMovedEmail, fixtures.ContactLetterboxPromisedElsewhereEmail)
	word := byWord(fixtures.ConnectionLetterboxPromisedID)
	assert.Equal(t, map[string]addressProof{
		fixtures.ContactLetterboxPromisedEmail:          word,
		fixtures.ContactLetterboxPromisedCapturedEmail:  word,
		fixtures.ContactLetterboxPromisedServerEmail:    byServer,
		fixtures.ContactLetterboxPromisedWithdrawnEmail: unproven,
		fixtures.ContactLetterboxPromisedMovedEmail:     unproven,
		fixtures.ContactLetterboxPromisedElsewhereEmail: unproven,
	}, proofs)
	verified := l.verifications(t)
	assert.ElementsMatch(t, []verification{
		{fixtures.ContactLetterboxPromisedEmail, true}, {fixtures.ContactLetterboxPromisedCapturedEmail, true},
	}, verified)
}

// ADR 0428: the customer's server took a verification back. The person who turns the setting on again undoes that.
func TestTheWordGivenAgainVerifiesWhomTheServerTookItFrom(t *testing.T) {
	l := newLetterbox(t)

	l.settle(t, fixtures.ConnectionLetterboxVouchedID, true)

	proofs := l.proofs(t, fixtures.ContactLetterboxWordTakenBackEmail)
	assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordTakenBackEmail: byWord(fixtures.ConnectionLetterboxVouchedID)}, proofs)
}

// The word taken back leaves every other proof. An address another vouched Connection named rests on that one,
// verified since when it was. The release before this one knows no Connection of a verification: it writes another
// proof, or none, and leaves the id (ADR 0368).
func TestTheWordTakenBackLeavesEveryOtherProof(t *testing.T) {
	l := newLetterbox(t)
	before, err := l.Unscoped.Contact.Get(t.Context(), fixtures.ContactLetterboxEndedSharedID)
	require.NoError(t, err)

	l.settle(t, fixtures.ConnectionLetterboxEndedID, false)

	proofs := l.proofs(t, fixtures.ContactLetterboxEndedEmail, fixtures.ContactLetterboxEndedServerEmail, fixtures.ContactLetterboxEndedClearedEmail,
		fixtures.ContactLetterboxEndedSharedEmail, fixtures.ContactLetterboxEndedLeftEmail, fixtures.ContactLetterboxEndedPersonEmail)
	assert.Equal(t, map[string]addressProof{
		fixtures.ContactLetterboxEndedEmail:        unproven,
		fixtures.ContactLetterboxEndedServerEmail:  byServer,
		fixtures.ContactLetterboxEndedClearedEmail: unproven,
		fixtures.ContactLetterboxEndedSharedEmail:  byWord(fixtures.ConnectionLetterboxAlsoVouchedID),
		fixtures.ContactLetterboxEndedLeftEmail:    unproven,
		fixtures.ContactLetterboxEndedPersonEmail:  byClick,
	}, proofs)
	after, err := l.Unscoped.Contact.Get(t.Context(), fixtures.ContactLetterboxEndedSharedID)
	require.NoError(t, err)
	assert.Equal(t, before.EmailVerifiedAt, after.EmailVerifiedAt)
	kept := l.subscriberOf(t, fixtures.ConnectionLetterboxEndedID, fixtures.ContactLetterboxEndedEmail)
	assert.NotNil(t, kept, "the service still calls them subscribed")
}

// A change of the setting queues a job of its own, so the job of the one before does nothing.
func TestAChangeOfTheSettingOvertakesTheJobOfTheOneBefore(t *testing.T) {
	for name, tt := range map[string]struct {
		connectionID int64
		on           bool
		email        string
		want         addressProof
	}{
		"turned off since": {fixtures.ConnectionLetterboxUnvouchedID, true, fixtures.ContactLetterboxPlainEmail, unproven},
		"turned on since":  {fixtures.ConnectionLetterboxVouchedID, false, fixtures.ContactLetterboxWordEmail, byWord(fixtures.ConnectionLetterboxVouchedID)},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)

			l.settle(t, tt.connectionID, tt.on)

			proofs := l.proofs(t, tt.email)
			assert.Equal(t, map[string]addressProof{tt.email: tt.want}, proofs)
		})
	}
}

func TestTheSettingReachesMoreSubscribersThanOneBatch(t *testing.T) {
	for name, tt := range map[string]struct {
		connectionID, first int64
		on                  bool
		want                addressProof
	}{
		"turned on":  {fixtures.ConnectionLetterboxManyID, 4600400, true, byWord(fixtures.ConnectionLetterboxManyID)},
		"turned off": {fixtures.ConnectionLetterboxManyEndedID, 4600600, false, unproven},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			emails := lo.Times(101, func(i int) string { return fmt.Sprintf("reader-%d@letterbox.test", tt.first+int64(i)) })

			l.settle(t, tt.connectionID, tt.on)

			proofs := l.proofs(t, emails...)
			assert.Equal(t, lo.SliceToMap(emails, func(email string) (string, addressProof) { return email, tt.want }), proofs)
		})
	}
}

func TestSiteConnectionsPauseKeepsTheWordForTheSubscribers(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)

	_, err := owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.LetterboxID), ConnectionID: eid(fixtures.ConnectionLetterboxVouchedID)})
	l.PerformEnqueuedJobs(t, connectionsubscribers.SettleArgs{})

	require.NoError(t, err)
	connection, err := l.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionLetterboxVouchedID)
	require.NoError(t, err)
	assert.True(t, connection.Paused)
	proofs := l.proofs(t, fixtures.ContactLetterboxWordEmail)
	assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordEmail: byWord(fixtures.ConnectionLetterboxVouchedID)}, proofs)
}

// A deleted Connection vouches for nobody and its subscribers go. A proof the release before wrote stays (ADR 0368).
func TestADeletedConnectionVouchesForNobody(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)

	err := owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.LetterboxID), ConnectionID: eid(fixtures.ConnectionLetterboxPartingID)})
	l.PerformEnqueuedJobs(t, connectionsubscribers.SettleArgs{})

	require.NoError(t, err)
	proofs := l.proofs(t, fixtures.ContactLetterboxPartingEmail, fixtures.ContactLetterboxPartingServerEmail)
	assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxPartingEmail: unproven, fixtures.ContactLetterboxPartingServerEmail: byServer}, proofs)
	left, err := l.Unscoped.ConnectionSubscriber.Query().Where(connectionsubscriber.ConnectionID(fixtures.ConnectionLetterboxPartingID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

// A consent withdrawn later says nothing of whose address it is.
func TestAnOptOutLeavesTheAddressVerifiedOnTheWord(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)

	err := owner.SiteContactOptOutsCreate(t.Context(), optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Everything()),
		optOutParams(fixtures.LetterboxID, fixtures.ContactLetterboxWordID))

	require.NoError(t, err)
	left := leftSources(t, l.TestEnv, fixtures.LetterboxID, fixtures.ContactLetterboxWordEmail)
	assert.Equal(t, []sendingsource.Kind{sendingsource.KindEverything}, left)
	proofs := l.proofs(t, fixtures.ContactLetterboxWordEmail)
	assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordEmail: byWord(fixtures.ConnectionLetterboxVouchedID)}, proofs)
}

// The word is for the address the service named, and not for the next one of its Contact.
func TestANewAddressIsNotVerifiedOnTheWordForTheOneBefore(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
	form := fakeContactForm(gofakeit.New(1))
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.LetterboxID), ContactID: eid(fixtures.ContactLetterboxWordID)}

	_, err := owner.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	proofs := l.proofs(t, form.Email)
	assert.Equal(t, map[string]addressProof{form.Email: unproven}, proofs)
}

// The word of the customer's server takes the place of a person's word for the Connection.
func TestExternalContactsUpdateReplacesTheWordForTheSubscriber(t *testing.T) {
	for name, tt := range map[string]struct {
		verified bool
		want     addressProof
	}{"verified": {true, byServer}, "not verified": {false, unproven}} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			client := l.ExternalWithToken(t, l.ScopedBearerFor(t, fixtures.LetterboxID, apitokens.ScopeContactsWrite))
			form := &externalapi.UpdateContactInput{
				Email:         externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(fixtures.ContactLetterboxWordEmail)),
				EmailVerified: externalapi.NewOptBool(tt.verified),
			}
			params := externalapi.ContactsUpdateParams{ContactID: externalapi.EntityID(testhelper.ID(fixtures.ContactLetterboxWordID)), IfMatch: testhelper.ETag(1)}

			// test writes: the write is the operation under test
			_, err := client.ContactsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			proofs := l.proofs(t, fixtures.ContactLetterboxWordEmail)
			assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordEmail: tt.want}, proofs)
		})
	}
}

// The person's own click in a delivered message is stronger than the word. One in a Captured message is no
// proof for the sends that are delivered (ADR 0058), so the word stays.
func TestAConfirmedAddressRestsOnThePersonUnlessTheMessageWasCaptured(t *testing.T) {
	for name, tt := range map[string]struct {
		captured bool
		want     addressProof
	}{"delivered": {false, byClick}, "captured": {true, byWord(fixtures.ConnectionLetterboxVouchedID)}} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			person := linkedContact{fixtures.LetterboxOwnerEmail, fixtures.LetterboxID, fixtures.ContactLetterboxWordID, fixtures.ContactLetterboxWordEmail}

			person.confirms(t, l.TestEnv, tt.captured)

			proofs := l.proofs(t, fixtures.ContactLetterboxWordEmail)
			assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordEmail: tt.want}, proofs)
		})
	}
}

// The survivor of a merge that takes the address takes its proof and is the subscriber from then on, so the word
// taken back reaches them.
func TestTheWordFollowsAnAddressThroughAMerge(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)
	form := &siteapi.SiteContactMergeInput{
		Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactLetterboxWordID), TakeEmail: true},
		Token: mergeToken(t, l.TestEnv, fixtures.LetterboxID, fixtures.ContactLetterboxSilentID,
			contactmerge.Choice{OtherID: fixtures.ContactLetterboxWordID, TakeEmail: true}),
	}
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.LetterboxID), ContactID: eid(fixtures.ContactLetterboxSilentID)}

	err := owner.SiteContactMergesCreate(t.Context(), form, params)

	require.NoError(t, err)
	proofs := l.proofs(t, fixtures.ContactLetterboxWordEmail)
	assert.Equal(t, map[string]addressProof{fixtures.ContactLetterboxWordEmail: byWord(fixtures.ConnectionLetterboxVouchedID)}, proofs)
	row := l.subscriberOf(t, fixtures.ConnectionLetterboxVouchedID, fixtures.ContactLetterboxWordEmail)
	require.NotNil(t, row)
	assert.Equal(t, int64(fixtures.ContactLetterboxSilentID), row.ContactID)
}

// The address passed to another person, whom the service did not name with it: their Erasure forgets it too.
func TestAnErasureForgetsWhatAServiceSaidOfTheAddress(t *testing.T) {
	l := newLetterbox(t)
	owner := l.SiteActor(t, fixtures.LetterboxOwnerEmail)

	err := owner.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.LetterboxID), ContactID: eid(fixtures.ContactLetterboxPassedID)})

	require.NoError(t, err)
	row := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, fixtures.ContactLetterboxPassedEmail)
	assert.Nil(t, row)
}

// The answer to a consent question of a service's own form is a consent through its Connection too, and
// one the person gives now, so what it verifies can start an Automation.
func TestAVouchedConnectionVerifiesWhoTicksTheConsentOfItsForm(t *testing.T) {
	const email = "ticked@letterbox.test"
	for name, tt := range map[string]struct {
		key          string
		connectionID int64
		ticked       bool
		want         addressProof
		subscriber   bool
		live         []string
	}{
		"ticked":                 {"letterbox-form", fixtures.ConnectionLetterboxFormID, true, byWord(fixtures.ConnectionLetterboxFormID), true, []string{email}},
		"not ticked":             {"letterbox-form", fixtures.ConnectionLetterboxFormID, false, unproven, false, []string{}},
		"ticked, nobody vouches": {"letterbox-unvouchedform", fixtures.ConnectionLetterboxUnvouchedFormID, true, unproven, true, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			submission := integrationstest.SupportDeskConsentSubmission(tideFormsSecret, "first", "first", email, "news", tt.ticked)

			// test writes: the submission is the operation under test
			reply := l.Serve(topicDeskRequest(t.Context(), topicDeskAddress+tt.key, submission))
			l.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

			require.Equal(t, http.StatusNoContent, reply.Code)
			proofs := l.proofs(t, email)
			assert.Equal(t, map[string]addressProof{email: tt.want}, proofs)
			row := l.subscriberOf(t, tt.connectionID, email)
			assert.Equal(t, tt.subscriber, row != nil)
			queued := l.QueuedMessages(t, "email.verified")
			live := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["email"]) })
			assert.Equal(t, tt.live, live)
		})
	}
}

// An import verifies on two grounds: a click the service recorded, which is the person's own proof, and the word
// for the Connection, of those it made subscribers. A consent alone, which is what a single opt-in is, verifies
// nothing. Nothing an import verifies starts anything.
func TestAnImportVerifiesOnAClickAndOnTheWord(t *testing.T) {
	const newcomer = "newcomer@letterbox.test"
	unvouched, vouched := int64(fixtures.ConnectionLetterboxUnvouchedID), int64(fixtures.ConnectionLetterboxVouchedID)
	for name, tt := range map[string]struct {
		connectionID int64
		// customers is the page, by the moment of the click that the service told of before.
		customers func(read time.Time) []*v1.Customer
		email     string
		want      addressProof
	}{
		"a click of a newcomer": {unvouched, func(read time.Time) []*v1.Customer { return []*v1.Customer{clicked(newcomer, read)} }, newcomer, byClick},
		"a click of a known subscriber": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxPlainEmail, read)}
		}, fixtures.ContactLetterboxPlainEmail, byClick},
		"a single opt-in":              {unvouched, func(time.Time) []*v1.Customer { return []*v1.Customer{subscriber(newcomer)} }, newcomer, unproven},
		"a click without an answer":    {unvouched, func(time.Time) []*v1.Customer { return []*v1.Customer{proven(reader(newcomer))} }, newcomer, unproven},
		"a click of who left the list": {unvouched, func(time.Time) []*v1.Customer { return []*v1.Customer{proven(unsubscriber(newcomer))} }, newcomer, unproven},
		"a click before the consent was withdrawn": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxWithdrawnEmail, read.Add(-48*time.Hour))}
		}, fixtures.ContactLetterboxWithdrawnEmail, unproven},
		"a click after the consent was withdrawn": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxWithdrawnEmail, read)}
		}, fixtures.ContactLetterboxWithdrawnEmail, byClick},
		// The customer's server may take the verification back, and the same click read again does not undo that.
		"the click read before, which the server took back": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxClickTakenBackEmail, read)}
		}, fixtures.ContactLetterboxClickTakenBackEmail, unproven},
		"the click read before, told without a time": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxClickTakenBackEmail, time.Time{})}
		}, fixtures.ContactLetterboxClickTakenBackEmail, unproven},
		"a click after the one the server took back": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxClickTakenBackEmail, read.Add(time.Hour))}
		}, fixtures.ContactLetterboxClickTakenBackEmail, byClick},
		// Whoever clicked has shown whose address it is, whatever the service says of the list later.
		"a later record of who clicked, without the click": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{subscriber(fixtures.ContactLetterboxClickedEmail)}
		}, fixtures.ContactLetterboxClickedEmail, byClick},
		"a later record that who clicked left the list": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{unsubscriber(fixtures.ContactLetterboxClickedEmail)}
		}, fixtures.ContactLetterboxClickedEmail, byClick},
		"a later record of who clicked, without an answer": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{reader(fixtures.ContactLetterboxClickedEmail)}
		}, fixtures.ContactLetterboxClickedEmail, byClick},
		"a click of whom the server verified": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxServerEmail, read)}
		}, fixtures.ContactLetterboxServerEmail, byServer},
		"a click in an address the Contact does not hold": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord(fixtures.ContactLetterboxPlainEmail, clicked(newcomer, read))}
		}, fixtures.ContactLetterboxPlainEmail, unproven},
		"a click in the address the Contact has left": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("42", clicked("before-next@letterbox.test", read.Add(time.Hour)))}
		}, fixtures.ContactLetterboxNextEmail, unproven},
		// A store that keeps the record of the click when the customer's address changes says that they clicked in
		// the new one, where nobody did. The address may change here first or at the store.
		"the click in the address before, changed here first": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("42", clicked(fixtures.ContactLetterboxNextEmail, read))}
		}, fixtures.ContactLetterboxNextEmail, unproven},
		"the click in the address before, changed here first and told without a time": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("42", clicked(fixtures.ContactLetterboxNextEmail, time.Time{}))}
		}, fixtures.ContactLetterboxNextEmail, unproven},
		"the click in the address before, changed at the store first": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("43", clicked(fixtures.ContactLetterboxNextAtTheStoreEmail, read))}
		}, fixtures.ContactLetterboxNextAtTheStoreEmail, unproven},
		"the click in the address before, changed at the store first and told without a time": {unvouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("43", clicked(fixtures.ContactLetterboxNextAtTheStoreEmail, time.Time{}))}
		}, fixtures.ContactLetterboxNextAtTheStoreEmail, unproven},
		"a click in the new address": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("42", clicked(fixtures.ContactLetterboxNextEmail, read.Add(time.Hour)))}
		}, fixtures.ContactLetterboxNextEmail, byClick},
		// The click read of an address was its holder's: the service's record of the next holder is news.
		"a click of the person the address passed to": {unvouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{ofRecord("next-holder", clicked(fixtures.ContactLetterboxPassedEmail, read))}
		}, fixtures.ContactLetterboxPassedEmail, byClick},
		"a newcomer on the word":            {vouched, func(time.Time) []*v1.Customer { return []*v1.Customer{subscriber(newcomer)} }, newcomer, byWord(vouched)},
		"a newcomer without an answer":      {vouched, func(time.Time) []*v1.Customer { return []*v1.Customer{reader(newcomer)} }, newcomer, unproven},
		"a click of a newcomer on the word": {vouched, func(read time.Time) []*v1.Customer { return []*v1.Customer{clicked(newcomer, read)} }, newcomer, byClick},
		"a click of who rests on the word": {vouched, func(read time.Time) []*v1.Customer {
			return []*v1.Customer{clicked(fixtures.ContactLetterboxWordEmail, read)}
		}, fixtures.ContactLetterboxWordEmail, byClick},
		// A service that says again what it said does not undo what the customer's server took back.
		"a subscriber read again, whom the server took the word from": {vouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{subscriber(fixtures.ContactLetterboxWordTakenBackEmail)}
		}, fixtures.ContactLetterboxWordTakenBackEmail, unproven},
		"a subscriber who consents again": {vouched, func(read time.Time) []*v1.Customer {
			again := subscriber(fixtures.ContactLetterboxWordWithdrawnEmail)
			again.EmailSubscription.RecordedAt = timestamppb.New(read)
			return []*v1.Customer{again}
		}, fixtures.ContactLetterboxWordWithdrawnEmail, byWord(vouched)},
		// Whose address it is does not change when they leave the list, as when they take their consent back.
		"who rests on the word and left the list": {vouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{unsubscriber(fixtures.ContactLetterboxWordEmail)}
		}, fixtures.ContactLetterboxWordEmail, byWord(vouched)},
		"who rests on the word and is not called subscribed any more": {vouched, func(time.Time) []*v1.Customer {
			return []*v1.Customer{reader(fixtures.ContactLetterboxWordEmail)}
		}, fixtures.ContactLetterboxWordEmail, byWord(vouched)},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)
			known := l.subscriberOf(t, unvouched, fixtures.ContactLetterboxClickTakenBackEmail)

			l.read(t, tt.connectionID, tt.customers(*known.EmailProvenAt)...)

			proofs := l.proofs(t, tt.email)
			assert.Equal(t, map[string]addressProof{tt.email: tt.want}, proofs)
			live := l.QueuedMessages(t, "email.verified")
			assert.Empty(t, live, "an import starts nothing")
		})
	}
}

// What an import verifies is told as history, on either ground, and once.
func TestAnImportRecordsWhatItVerifiesAsHistory(t *testing.T) {
	const newcomer = "newcomer@letterbox.test"
	at := time.Now().Add(-time.Hour)
	for name, tt := range map[string]struct {
		connectionID int64
		customer     *v1.Customer
		want         []verification
	}{
		"a click of a newcomer":         {fixtures.ConnectionLetterboxUnvouchedID, clicked(newcomer, at), []verification{{newcomer, true}}},
		"a click of a known subscriber": {fixtures.ConnectionLetterboxUnvouchedID, clicked(fixtures.ContactLetterboxPlainEmail, at), []verification{{fixtures.ContactLetterboxPlainEmail, true}}},
		"a newcomer on the word":        {fixtures.ConnectionLetterboxVouchedID, subscriber(newcomer), []verification{{newcomer, true}}},
		"a single opt-in":               {fixtures.ConnectionLetterboxUnvouchedID, subscriber(newcomer), []verification{}},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)

			l.read(t, tt.connectionID, tt.customer)

			verified := l.verifications(t)
			assert.Equal(t, tt.want, verified)
		})
	}
}

// A record that calls the person subscribed and tells of no click keeps the one that was read, also when it is
// another record: the same click told again is then no news.
func TestAnImportKeepsTheClickOfWhomItCallsSubscribedAgain(t *testing.T) {
	l := newLetterbox(t)
	before := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, fixtures.ContactLetterboxClickTakenBackEmail)

	l.read(t, fixtures.ConnectionLetterboxUnvouchedID, ofRecord("customer-1", subscriber(fixtures.ContactLetterboxClickTakenBackEmail)))

	after := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, fixtures.ContactLetterboxClickTakenBackEmail)
	assert.Equal(t, "customer-1", after.Record)
	assert.Equal(t, before.EmailProvenAt, after.EmailProvenAt)
}

// The click is read, so the same one is no news once the server takes its own proof back. One that verified nobody,
// since the consent was withdrawn, is not read: it counts once a consent is recorded again. Of two in a page the
// newest is the one read.
func TestAnImportKeepsTheClickItRead(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Add(-5 * time.Hour)
	older := ofRecord("customer-1", clicked(fixtures.ContactLetterboxPlainEmail, at.Add(-time.Hour)))
	for name, tt := range map[string]struct {
		customers []*v1.Customer
		email     string
		read      *time.Time
	}{
		"where the server's proof stands": {[]*v1.Customer{clicked(fixtures.ContactLetterboxServerEmail, at)}, fixtures.ContactLetterboxServerEmail, &at},
		"where no consent stands": {
			[]*v1.Customer{clicked(fixtures.ContactLetterboxWithdrawnEmail, at.Add(-48*time.Hour))}, fixtures.ContactLetterboxWithdrawnEmail, nil,
		},
		"the newest first": {[]*v1.Customer{clicked(fixtures.ContactLetterboxPlainEmail, at), older}, fixtures.ContactLetterboxPlainEmail, &at},
		"the newest last":  {[]*v1.Customer{older, clicked(fixtures.ContactLetterboxPlainEmail, at)}, fixtures.ContactLetterboxPlainEmail, &at},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)

			l.read(t, fixtures.ConnectionLetterboxUnvouchedID, tt.customers...)

			row := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, tt.email)
			require.NotNil(t, row)
			read := lo.TernaryF(row.EmailProvenAt == nil, func() *time.Time { return nil }, func() *time.Time { return new(row.EmailProvenAt.UTC()) })
			assert.Equal(t, tt.read, read)
		})
	}
}

// A subscriber is whom the service calls one: a refusal counts whatever record says it, and silence only of the
// record that said so. A shop keeps its customers and its mailing list apart, and the customer's record says
// nothing of the list.
func TestAnImportForgetsWhomTheServiceNoLongerCallsSubscribed(t *testing.T) {
	const email = fixtures.ContactLetterboxPlainEmail
	for name, tt := range map[string]struct {
		customer *v1.Customer
		kept     bool
	}{
		"called subscribed again":              {subscriber(email), true},
		"unsubscribed":                         {unsubscriber(email), false},
		"without an answer":                    {reader(email), false},
		"another record without an answer":     {ofRecord("customer-1", reader(email)), true},
		"another record that says they left":   {ofRecord("customer-1", unsubscriber(email)), false},
		"the record names another address":     {ofRecord(email, subscriber("another@letterbox.test")), false},
		"the record names no address any more": {ofRecord(email, subscriber("")), false},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLetterbox(t)

			l.read(t, fixtures.ConnectionLetterboxUnvouchedID, tt.customer)

			row := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, email)
			assert.Equal(t, tt.kept, row != nil)
			neighbor := l.subscriberOf(t, fixtures.ConnectionLetterboxUnvouchedID, fixtures.ContactLetterboxServerEmail)
			assert.NotNil(t, neighbor, "who is not in the page is left alone")
		})
	}
}

// wordsInTheAuditLog are who turned the setting on or off, as the Audit entries of the Connections say it.
func wordsInTheAuditLog(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.FilterMap(env.AuditEntries(t, fixtures.LetterboxID, "connection.update"), func(entry *events.AuditEntry, _ int) (string, bool) {
		change, _ := entry.Diff[entconnection.FieldSubscribersVouchedSince].(map[string]any)
		vouched := lo.PickBy(change, func(_ string, since any) bool { return since != nil })
		for _, since := range vouched {
			_, err := time.Parse(time.RFC3339Nano, since.(string))
			require.NoError(t, err)
		}
		return fmt.Sprintf("%s on=%t", entry.Actor.ID, lo.HasKey(vouched, events.DiffTo)), len(vouched) > 0
	})
}
