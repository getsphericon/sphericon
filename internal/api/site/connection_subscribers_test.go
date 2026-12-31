package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsubscriber"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An Owner or Admin vouches for the subscribers of a Connection (ADR 0428): the addresses its service said
// are subscribed count as verified, of the people whose consent is recorded.

const (
	subscribedReader = "subscribed@reader.example.com"
	otherReader      = "other@reader.example.com"
	lateReader       = "late@reader.example.com"
	silentReader     = "silent@reader.example.com"
)

// subscriberFeed is a service whose one page of customers the test sets, by the group a Connection reads.
type subscriberFeed struct {
	integrationstest.CustomerFeed

	customers map[string][]*v1.Customer
}

func (f *subscriberFeed) Provider() providerexec.Provider {
	provider := f.CustomerFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *subscriberFeed) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	return &v1.ReadImportPageResponse{Complete: true, Checkpoint: []byte("end"), Operations: lo.Map(f.customers[req.GetParameters()["group"]],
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

// newsletter is a Workspace connected to the service, by its Owner.
type newsletter struct {
	env       *testhelper.TestEnv
	feed      *subscriberFeed
	owner     *siteapi.Client
	workspace siteapi.EntityID
}

func setupNewsletter(t *testing.T) *newsletter {
	t.Helper()
	feed := &subscriberFeed{customers: map[string][]*v1.Customer{}}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(feed.Provider()))
	return &newsletter{env: env, feed: feed, owner: env.SiteActor(t, fixtures.ReadersOwnerEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.ReadersID)}
}

func readersMembers() siteapi.EntityID {
	return testhelper.EID[siteapi.EntityID](fixtures.ConnectionReadersMembersID)
}

func readersGuests() siteapi.EntityID {
	return testhelper.EID[siteapi.EntityID](fixtures.ConnectionReadersGuestsID)
}

func (n *newsletter) stream(connection siteapi.EntityID) streamImportAt {
	return streamImportAt{WorkspaceID: n.workspace, ConnectionID: connection, StreamID: "people"}
}

// read imports what the service holds now.
func (n *newsletter) read(t *testing.T, connection siteapi.EntityID) {
	t.Helper()
	run := runStreamImport(t, n.env, n.owner, n.stream(connection))
	require.Equal(t, siteapi.StreamImportStateComplete, run.State)
}

// set saves the setting and leaves its job queued.
func (n *newsletter) set(t *testing.T, client *siteapi.Client, connection siteapi.EntityID, on bool) (*siteapi.ConnectionResource, error) {
	t.Helper()
	// test writes: the setting under test.
	return client.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{Name: "Newsletter", VouchForSubscribers: siteapi.NewOptBool(on)},
		siteapi.SiteConnectionsUpdateParams{WorkspaceID: n.workspace, ConnectionID: connection})
}

// vouch saves the setting and works its job.
func (n *newsletter) vouch(t *testing.T, connection siteapi.EntityID, on bool) {
	t.Helper()
	_, err := n.set(t, n.owner, connection, on)
	require.NoError(t, err)
	n.settle(t)
}

func (n *newsletter) settle(t *testing.T) {
	t.Helper()
	n.env.PerformEnqueuedJobs(t, connectionsubscribers.SettleArgs{})
}

func (n *newsletter) details(t *testing.T, connection siteapi.EntityID) *siteapi.ConnectionDetails {
	t.Helper()
	details, err := n.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: n.workspace, ConnectionID: connection})
	require.NoError(t, err)
	return details
}

func (n *newsletter) contact(t *testing.T, email string) siteapi.SiteContactListItem {
	t.Helper()
	list, err := n.owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: n.workspace, Search: siteapi.NewOptString(email)})
	require.NoError(t, err)
	found, ok := lo.Find(list.Items, func(c siteapi.SiteContactListItem) bool { return c.Email == email })
	require.True(t, ok, email)
	return found
}

// proof is how the address is verified and the Connection its Contact's page names, "" when it is not.
func (n *newsletter) proof(t *testing.T, email string) string {
	t.Helper()
	c := n.contact(t, email)
	consent, err := n.owner.SiteContactConsentsGet(t.Context(), siteapi.SiteContactConsentsGetParams{WorkspaceID: n.workspace, ContactID: c.ID})
	require.NoError(t, err)
	if c.EmailVerification.Null {
		require.True(t, consent.EmailVerifiedThrough.Null)
		return ""
	}
	return fmt.Sprintf("%s:%s", c.EmailVerification.Value.Via, consent.EmailVerifiedThrough.Value.ID)
}

func through(connection siteapi.EntityID) string { return "connection:" + string(connection) }

func (n *newsletter) optOut(t *testing.T, email string) {
	t.Helper()
	// test writes: the person takes their consent back.
	err := n.owner.SiteContactOptOutsCreate(t.Context(), optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Everything()),
		optOutParams(fixtures.ReadersID, testhelper.Key(n.contact(t, email).ID)))
	require.NoError(t, err)
}

func (n *newsletter) move(t *testing.T, from, to string) {
	t.Helper()
	id := testhelper.Key(n.contact(t, from).ID)
	in := testhelper.SiteContactEdit(t.Context(), t, n.owner, fixtures.ReadersID, id, func(in *siteapi.SiteUpdateContactInput) { in.Email = to })
	// test writes: the person's address changes.
	_, err := n.owner.SiteContactsUpdate(t.Context(), in, siteapi.SiteContactsUpdateParams{WorkspaceID: n.workspace, ContactID: idStr(id)})
	require.NoError(t, err)
}

func (n *newsletter) serverVerifies(t *testing.T, email string) {
	t.Helper()
	n.serverSays(t, email, true)
}

func (n *newsletter) serverSays(t *testing.T, email string, verified bool) {
	t.Helper()
	c := n.contact(t, email)
	// test writes: the customer's server says whether the address is verified.
	_, err := n.env.ExternalWithToken(t, n.env.ScopedBearerFor(t, fixtures.ReadersID, apitokens.ScopeContactsWrite)).ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), EmailVerified: externalapi.NewOptBool(verified),
	}, externalapi.ContactsUpdateParams{ContactID: externalapi.EntityID(c.ID), IfMatch: fmt.Sprintf(`"%d"`, c.Revision)})
	require.NoError(t, err)
}

func TestAnOwnerVouchesForTheSubscribersOfAConnection(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), reader(silentReader)}
	connection := readersMembers()
	untouched := n.details(t, connection)
	n.read(t, connection)

	off := n.details(t, connection)
	whileOff := n.proof(t, subscribedReader)
	n.vouch(t, connection, true)
	on := n.details(t, connection)
	verified := n.env.StoredEvents(t, "email.verified")
	proof, without := n.proof(t, subscribedReader), n.proof(t, silentReader)

	assert.False(t, untouched.Subscribers.Set)
	assert.Equal(t, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{Unverified: 1}), off.Subscribers)
	assert.True(t, off.SubscribersVouchedSince.Null)
	assert.Empty(t, whileOff)
	assert.False(t, on.SubscribersVouchedSince.Null)
	assert.Equal(t, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{}), on.Subscribers)
	assert.Equal(t, through(connection), proof)
	assert.Empty(t, without)
	// The person did nothing today: what the setting verifies of those already here is history.
	assert.Equal(t, []bool{true}, lo.Map(verified, func(e *ent.Event, _ int) bool { return events.WasHistory(e) }))

	n.vouch(t, connection, false)
	proof, again := n.proof(t, subscribedReader), n.details(t, connection)
	assert.Empty(t, proof)
	assert.Equal(t, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{Unverified: 1}), again.Subscribers)
}

func TestAVouchedConnectionVerifiesTheSubscribersWhoComeLater(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)

	n.feed.customers["members"] = append(n.feed.customers["members"], subscriber(lateReader), reader(silentReader))
	n.read(t, connection)

	late, silent := n.proof(t, lateReader), n.proof(t, silentReader)
	live := n.env.QueuedMessages(t, "email.verified")
	assert.Equal(t, through(connection), late)
	assert.Empty(t, silent)
	assert.Empty(t, live, "an import starts nothing")
}

func TestAnAddressVerifiedAnotherWayOutlivesTheWord(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader), subscriber(lateReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.serverVerifies(t, subscribedReader)
	n.vouch(t, connection, true)
	before := n.proof(t, subscribedReader)
	n.serverVerifies(t, otherReader)

	n.vouch(t, connection, false)

	first, replaced, alone := n.proof(t, subscribedReader), n.proof(t, otherReader), n.proof(t, lateReader)
	assert.Equal(t, "server:", before)
	assert.Equal(t, "server:", first)
	assert.Equal(t, "server:", replaced)
	assert.Empty(t, alone)
}

func TestAnAddressOfTwoVouchedConnectionsStaysVerifiedUntilBothAreOff(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	n.feed.customers["guests"] = []*v1.Customer{subscriber(subscribedReader)}
	first, second := readersMembers(), readersGuests()
	n.read(t, first)
	n.read(t, second)
	n.vouch(t, first, true)
	n.vouch(t, second, true)
	at := n.contact(t, subscribedReader).EmailVerification.Value.VerifiedAt

	n.vouch(t, first, false)
	other, stillAt := n.proof(t, subscribedReader), n.contact(t, subscribedReader).EmailVerification.Value.VerifiedAt
	n.vouch(t, second, false)
	none := n.proof(t, subscribedReader)

	assert.Equal(t, through(second), other)
	assert.Equal(t, at, stillAt)
	assert.Empty(t, none)
}

func TestADeletedConnectionVouchesForNobody(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	// test writes: the pause and the deletion are the operations under test.
	_, err := n.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: n.workspace, ConnectionID: connection})
	require.NoError(t, err)
	n.settle(t)
	paused := n.proof(t, subscribedReader)

	// test writes: the deletion under test.
	err = n.owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams{WorkspaceID: n.workspace, ConnectionID: connection})
	require.NoError(t, err)
	n.settle(t)

	left, err := n.env.Unscoped.ConnectionSubscriber.Query().All(t.Context())
	require.NoError(t, err)
	deleted := n.proof(t, subscribedReader)
	assert.Equal(t, through(connection), paused)
	assert.Empty(t, deleted)
	assert.NotContains(t, lo.Map(left, func(row *ent.ConnectionSubscriber, _ int) string { return row.Email.String() }), subscribedReader)
}

func TestTheWordCoversOnlyAConsentThatStands(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.optOut(t, subscribedReader)

	counted := n.details(t, connection).Subscribers.Value.Unverified
	n.vouch(t, connection, true)
	n.optOut(t, otherReader)

	before, after := n.proof(t, subscribedReader), n.proof(t, otherReader)
	assert.EqualValues(t, 1, counted)
	assert.Empty(t, before, "the consent was withdrawn before the word was given")
	assert.Equal(t, through(connection), after, "a consent withdrawn later says nothing of whose address it is")
}

func TestTheWordIsForTheAddressTheServiceNamed(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.move(t, otherReader, "moved.before@reader.example.com")
	n.vouch(t, connection, true)
	n.move(t, subscribedReader, "moved.after@reader.example.com")

	before, after := n.proof(t, "moved.before@reader.example.com"), n.proof(t, "moved.after@reader.example.com")
	assert.Empty(t, before)
	assert.Empty(t, after)
}

func TestAChangeOfTheSettingOvertakesTheJobOfTheOneBefore(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	for _, on := range []bool{true, false, true, false} {
		_, err := n.set(t, n.owner, connection, on)
		require.NoError(t, err)
	}
	n.settle(t)
	off := n.proof(t, subscribedReader)
	for _, on := range []bool{true, false, true} {
		_, err := n.set(t, n.owner, connection, on)
		require.NoError(t, err)
	}
	n.settle(t)
	on := n.proof(t, subscribedReader)
	// River runs a job again after a worker is lost.
	n.env.RetryJobs(t, connectionsubscribers.SettleArgs{})
	n.settle(t)
	again := n.proof(t, subscribedReader)

	assert.Empty(t, off)
	assert.Equal(t, through(connection), on)
	assert.Equal(t, through(connection), again)
}

func TestTheSettingReachesMoreSubscribersThanOneBatch(t *testing.T) {
	n := setupNewsletter(t)
	emails := lo.Times(101, func(i int) string { return fmt.Sprintf("reader-%03d@many.example.com", i) })
	n.feed.customers["members"] = lo.Map(emails, func(email string, _ int) *v1.Customer { return subscriber(email) })
	connection := readersMembers()
	n.read(t, connection)

	n.vouch(t, connection, true)
	first, last := n.proof(t, emails[0]), n.proof(t, emails[100])
	n.vouch(t, connection, false)

	firstOff, lastOff := n.proof(t, emails[0]), n.proof(t, emails[100])
	assert.Equal(t, []string{through(connection), through(connection)}, []string{first, last})
	assert.Equal(t, []string{"", ""}, []string{firstOff, lastOff})
}

// wordsInTheAuditLog are who turned the setting on or off, as the Audit entries of the Connections say it.
func wordsInTheAuditLog(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.FilterMap(env.AuditEntries(t, fixtures.ReadersID, "connection.update"), func(entry *events.AuditEntry, _ int) (string, bool) {
		diff, err := json.Marshal(entry.Diff["subscribers_vouched_since"])
		require.NoError(t, err)
		var change struct {
			From *time.Time `json:"from"`
			To   *time.Time `json:"to"`
		}
		require.NoError(t, json.Unmarshal(diff, &change))
		return fmt.Sprintf("%s on=%t", entry.Actor.ID, change.To != nil), change.From != nil || change.To != nil
	})
}

func TestOnlyAPersonWhoManagesTheWorkspaceVouchesAndTheAuditLogSaysWho(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	_, early := n.set(t, n.owner, connection, true)
	n.read(t, connection)

	_, refused := n.set(t, n.env.SiteActor(t, fixtures.ReadersMemberEmail), connection, true)
	on, err := n.set(t, n.env.SiteActor(t, fixtures.ReadersAdminEmail), connection, true)
	require.NoError(t, err)
	// test writes: an edit of something else keeps the setting.
	kept, err := n.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{Name: "Newsletter"},
		siteapi.SiteConnectionsUpdateParams{WorkspaceID: n.workspace, ConnectionID: connection})
	require.NoError(t, err)
	read, err := n.env.ExternalWithToken(t, n.env.ScopedBearerFor(t, fixtures.ReadersID, apitokens.ScopeIntegrationsRead)).ConnectionsGet(t.Context(), externalapi.ConnectionsGetParams{ConnectionID: externalapi.EntityID(connection)})
	require.NoError(t, err)
	_, err = n.set(t, n.owner, connection, false)
	require.NoError(t, err)

	testhelper.SiteRefusal(t, early, http.StatusBadRequest)
	testhelper.SiteRefusal(t, refused, http.StatusForbidden)
	assert.Equal(t, on.SubscribersVouchedSince, kept.SubscribersVouchedSince)
	assert.Equal(t, time.Time(on.SubscribersVouchedSince.Value).UTC(), time.Time(read.Response.SubscribersVouchedSince.Value).UTC())
	said := wordsInTheAuditLog(t, n.env)
	assert.Equal(t, []string{
		testhelper.ID(fixtures.ReadersAdminID) + " on=true", testhelper.ID(fixtures.ReadersOwnerID) + " on=false",
	}, said)
}

func TestAnErasureForgetsWhatAServiceSaidOfTheAddress(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), reader(silentReader)}
	connection := readersMembers()
	n.read(t, connection)
	// The address passes to another person, whom the service did not name with it.
	n.move(t, subscribedReader, "moved@reader.example.com")
	n.move(t, silentReader, subscribedReader)

	// test writes: the Erasure under test.
	err := n.owner.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceID: n.workspace, ContactID: n.contact(t, subscribedReader).ID})
	require.NoError(t, err)

	left, err := n.env.Unscoped.ConnectionSubscriber.Query().All(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, lo.Map(left, func(row *ent.ConnectionSubscriber, _ int) string { return row.Email.String() }), subscribedReader)
}

// The answer to a consent question of a service's own form is a consent through its Connection too, and
// one the person gives now, so what it verifies can start an Automation.
func TestAVouchedConnectionVerifiesWhoTicksTheConsentOfItsForm(t *testing.T) {
	const secret = "desk-fixture-secret"
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(integrationstest.SupportDesk{}.Provider()))
	n := &newsletter{env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: acme()}
	// test writes: configure a signed Connection whose form asks for the consent.
	row, err := n.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Ticket forms", ProviderID: integrationstest.SupportDeskProviderID, Authorization: siteapi.ConnectionSettings{},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: n.workspace})
	require.NoError(t, err)
	// test writes: select the question that is the consent.
	reception, err := n.owner.SiteConnectionsPutReception(t.Context(), &siteapi.SiteReceptionInput{
		Settings: siteapi.ConnectionSettings{"secret": secret}, ConsentQuestions: siteapi.ConnectionSettings{"ticket-form": "news"},
	}, siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: n.workspace, ConnectionID: row.ID})
	require.NoError(t, err)
	submit := func(key, email string, ticked bool) {
		t.Helper()
		in := integrationstest.SupportDeskConsentSubmission(secret, key, key, email, "news", ticked)
		req := httptest.NewRequestWithContext(t.Context(), in.GetMethod(), reception.Address.Value, bytes.NewReader(in.GetBody()))
		for _, header := range in.GetHeaders() {
			for _, value := range header.GetValues() {
				req.Header.Add(header.GetName(), string(value))
			}
		}
		// test writes: the service reports the submission.
		reply := env.Serve(req)
		require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
		env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	}
	submit("first", subscribedReader, true)
	n.vouch(t, row.ID, true)

	submit("second", lateReader, true)
	submit("third", silentReader, false)

	here, late, silent := n.proof(t, subscribedReader), n.proof(t, lateReader), n.proof(t, silentReader)
	live := env.QueuedMessages(t, "email.verified")
	assert.Equal(t, through(row.ID), here)
	assert.Equal(t, through(row.ID), late)
	assert.Empty(t, silent)
	assert.Equal(t, []string{lateReader}, lo.Map(live, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["email"]) }))
}

// A click in a Captured message is no proof for the sends that are delivered (ADR 0058), so the word takes its
// place, and gives way to the person's own click in a delivered one.
func TestTheWordStandsBetweenACapturedClickAndADeliveredOne(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	person := linkedContact{fixtures.ReadersOwnerEmail, fixtures.ReadersID, testhelper.Key(n.contact(t, subscribedReader).ID), subscribedReader}
	person.confirms(t, n.env, true)

	counted := n.details(t, connection).Subscribers.Value.Unverified
	n.vouch(t, connection, true)
	word := n.proof(t, subscribedReader)
	person.confirms(t, n.env, false)
	n.vouch(t, connection, false)
	click := n.proof(t, subscribedReader)

	assert.EqualValues(t, 1, counted)
	assert.Equal(t, through(connection), word)
	assert.Equal(t, "person:", click)
}

func TestTheWordFollowsAnAddressThroughAMerge(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), reader(silentReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	survivor := siteapi.SiteContactMergesPreviewParams{WorkspaceID: n.workspace, ContactID: n.contact(t, silentReader).ID}
	choice := siteapi.SiteContactMergeChoice{OtherID: n.contact(t, subscribedReader).ID, TakeEmail: true}
	preview, err := n.owner.SiteContactMergesPreview(t.Context(), &choice, survivor)
	require.NoError(t, err)
	// test writes: the survivor of the merge takes the address the service named.
	err = n.owner.SiteContactMergesCreate(t.Context(), &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(survivor))
	require.NoError(t, err)

	merged := n.proof(t, subscribedReader)
	n.vouch(t, connection, false)
	off, left := n.proof(t, subscribedReader), n.details(t, connection)

	assert.Equal(t, through(connection), merged)
	assert.Empty(t, off)
	assert.Equal(t, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{Unverified: 1}), left.Subscribers)
}

// addressesOf are the addresses the Connection's service is known to have called subscribed.
func (n *newsletter) addressesOf(t *testing.T, connection siteapi.EntityID) []string {
	t.Helper()
	rows, err := n.env.Unscoped.ConnectionSubscriber.Query().
		Where(connectionsubscriber.ConnectionID(testhelper.Key(connection))).Order(ent.Asc(connectionsubscriber.FieldEmail)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.ConnectionSubscriber, _ int) string { return row.Email.String() })
}

// The release before this one knows no Connection of a verification: it writes another proof, or none, and
// leaves the id (ADR 0368).
func TestAProofThatTheReleaseBeforeWroteOutlivesTheWord(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader), subscriber(lateReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	contacts := n.env.DB.Scoped(fixtures.ReadersID).Contact()
	// test writes: the release before replaces a proof and leaves the id.
	err := contacts.UpdateOneID(testhelper.Key(n.contact(t, subscribedReader).ID)).SetEmailVerifiedVia(emailverifiedvia.Server).Exec(t.Context())
	require.NoError(t, err)
	// test writes: the release before takes a proof back and leaves the id.
	err = contacts.UpdateOneID(testhelper.Key(n.contact(t, otherReader).ID)).ClearEmailVerifiedVia().ClearEmailVerifiedAt().Exec(t.Context())
	require.NoError(t, err)
	server, none := n.proof(t, subscribedReader), n.proof(t, otherReader)

	// test writes: the deletion takes the word back and drops the subscribers after it.
	err = n.owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams{WorkspaceID: n.workspace, ConnectionID: connection})
	require.NoError(t, err)
	n.settle(t)

	kept, word, left := n.proof(t, subscribedReader), n.proof(t, lateReader), n.addressesOf(t, connection)
	assert.Equal(t, "server:", server)
	assert.Empty(t, none)
	assert.Equal(t, "server:", kept)
	assert.Empty(t, word)
	assert.Empty(t, left)
}

func TestTheWordIsNotForWhomTheServiceNoLongerCallsSubscribed(t *testing.T) {
	for name, now := range map[string]func(string) *v1.Customer{"unsubscribed": unsubscriber, "no answer": reader} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
			n.feed.customers["guests"] = []*v1.Customer{subscriber(subscribedReader)}
			connection := readersMembers()
			n.read(t, connection)
			n.feed.customers["members"] = []*v1.Customer{now(subscribedReader), subscriber(otherReader)}
			n.read(t, connection)
			// Another service of the Workspace brings a consent that stands.
			n.read(t, readersGuests())

			counted := n.details(t, connection)
			n.vouch(t, connection, true)
			left, stays := n.proof(t, subscribedReader), n.proof(t, otherReader)

			named := n.addressesOf(t, connection)
			assert.Equal(t, []string{otherReader}, named)
			assert.EqualValues(t, 1, counted.Subscribers.Value.Unverified)
			assert.Empty(t, left)
			assert.Equal(t, through(connection), stays)
		})
	}
}

// Whose address it is does not change when they leave the list, as when they take their consent back.
func TestAnAddressVerifiedOnTheWordStaysSoWhenItsPersonLeavesTheList(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	n.feed.customers["members"] = []*v1.Customer{reader(subscribedReader)}
	n.read(t, connection)

	left := n.proof(t, subscribedReader)
	n.vouch(t, connection, false)
	off := n.proof(t, subscribedReader)

	assert.Equal(t, through(connection), left)
	assert.Empty(t, off)
}

// A shop keeps its customers and its mailing list apart: the customer's record says nothing of the list.
func TestARecordThatSaysNothingLeavesWhatAnotherRecordOfTheAddressSaid(t *testing.T) {
	n := setupNewsletter(t)
	customer := reader(subscribedReader)
	customer.ExternalId = "customer-1"
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.feed.customers["members"] = []*v1.Customer{customer}
	n.read(t, connection)
	kept := n.addressesOf(t, connection)

	refusing := unsubscriber(subscribedReader)
	refusing.ExternalId = "customer-1"
	n.feed.customers["members"] = []*v1.Customer{refusing}
	n.read(t, connection)
	refused := n.addressesOf(t, connection)

	assert.Equal(t, []string{subscribedReader}, kept)
	assert.Empty(t, refused, "a refusal is one whatever record says it")
}

func TestARecordThatNamesAnotherAddressOrNoneEndsWhatItSaidOfTheOne(t *testing.T) {
	for name, now := range map[string]string{"another": lateReader, "none": ""} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
			connection := readersMembers()
			n.read(t, connection)
			moved := subscriber(now)
			moved.ExternalId = subscribedReader
			n.feed.customers["members"] = []*v1.Customer{moved}
			n.read(t, connection)

			left := n.addressesOf(t, connection)
			assert.Equal(t, []string{otherReader}, left)
		})
	}
}

// ADR 0428: the customer's server may take a verification back, and a service that says again what it said
// does not undo that. The person who turns the setting on again does.
func TestASubscriberReadAgainIsNotVerifiedAgain(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	n.serverSays(t, subscribedReader, false)

	n.read(t, connection)
	readAgain := n.proof(t, subscribedReader)
	n.vouch(t, connection, false)
	n.vouch(t, connection, true)

	turnedOn := n.proof(t, subscribedReader)
	assert.Empty(t, readAgain)
	assert.Equal(t, through(connection), turnedOn)
}

func TestTheWordReachesASubscriberWhoConsentsAgain(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.optOut(t, subscribedReader)
	n.vouch(t, connection, true)
	withdrawn := n.proof(t, subscribedReader)

	returned := subscriber(subscribedReader)
	returned.EmailSubscription.RecordedAt = timestamppb.New(time.Now().Add(time.Minute))
	n.feed.customers["members"] = []*v1.Customer{returned}
	n.read(t, connection)

	consented := n.proof(t, subscribedReader)
	assert.Empty(t, withdrawn)
	assert.Equal(t, through(connection), consented)
}

// An import the release before this one ran brought consents and kept no subscriber.
func TestAConnectionSaysThatANewImportBringsTheSubscribersItDoesNotKnow(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(fixtures.ReadersImportedEmail)}
	connection := testhelper.EID[siteapi.EntityID](fixtures.ConnectionReadersImportedID)
	never, before := n.details(t, readersMembers()), n.details(t, connection)

	// test writes: the run whose end brings the subscribers.
	_, err := n.owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(n.stream(connection)))
	require.NoError(t, err)
	started := n.details(t, connection)
	n.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	again := n.details(t, connection)

	assert.False(t, never.SubscribersUnread)
	assert.True(t, before.SubscribersUnread)
	assert.False(t, before.Subscribers.Set)
	assert.True(t, started.SubscribersUnread, "a run that read nothing yet brought nobody")
	assert.False(t, again.SubscribersUnread)
	assert.EqualValues(t, 1, again.Subscribers.Value.Unverified)
}

func TestAConnectionSaysWhileItsSubscribersAreBroughtInLine(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	_, err := n.set(t, n.owner, connection, true)
	require.NoError(t, err)
	during := n.details(t, connection)
	n.settle(t)
	after := n.details(t, connection)

	assert.Equal(t, siteapi.ConnectionSubscribers{Unverified: 1, Applying: true}, during.Subscribers.Value)
	assert.Equal(t, siteapi.ConnectionSubscribers{}, after.Subscribers.Value)
}

// An import page and the job of a switch-off meet at the Workspace lock: whichever goes first, nobody is
// left verified on a word taken back.
func TestAnImportPageAndASwitchOffTakeTurns(t *testing.T) {
	feed := &subscriberFeed{customers: map[string][]*v1.Customer{"members": {subscriber(subscribedReader)}}}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(feed.Provider()), testhelper.Committed())
	n := &newsletter{env: env, feed: feed, owner: env.SiteActor(t, fixtures.ReadersOwnerEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.ReadersID)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	feed.customers["members"] = append(feed.customers["members"], subscriber(lateReader))
	// test writes: the run whose page meets the switch-off.
	_, err := n.owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(n.stream(connection)))
	require.NoError(t, err)
	s, id := env.DB.Scoped(fixtures.ReadersID), testhelper.Key(connection)

	errs := env.QueueBehindWorkspaceLock(t, s,
		testhelper.Writer{Name: "page", Run: func() error {
			// test writes: the page is one side of the race.
			return testhelper.Module[*connections.Module](env).WorkStream(t.Context(), s, connections.ImportTarget{ConnectionID: id, StreamID: "people"}, time.Now().Add(time.Minute)).Err
		}},
		testhelper.Writer{Name: "off", Run: func() error {
			if _, err := n.set(t, n.owner, connection, false); err != nil {
				return err
			}
			// test writes: the job of the switch-off is the other side.
			return testhelper.Module[*connectionsubscribers.Module](env).Settle(t.Context(), s, connectionsubscribers.SettleArgs{WorkspaceID: fixtures.ReadersID, ConnectionID: id})
		}},
	)

	first, late := n.proof(t, subscribedReader), n.proof(t, lateReader)
	require.NoError(t, errs["page"])
	require.NoError(t, errs["off"])
	assert.Empty(t, first)
	assert.Empty(t, late)
}

// A merge moves a subscriber to another Contact, which the job of the setting would pass over if it read the
// Contacts before and wrote them after.
func TestAMergeAndTheJobOfTheSettingTakeTurns(t *testing.T) {
	feed := &subscriberFeed{customers: map[string][]*v1.Customer{"members": {subscriber(subscribedReader), reader(silentReader)}}}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(feed.Provider()), testhelper.Committed())
	n := &newsletter{env: env, feed: feed, owner: env.SiteActor(t, fixtures.ReadersOwnerEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.ReadersID)}
	connection := readersMembers()
	n.read(t, connection)
	_, err := n.set(t, n.owner, connection, true)
	require.NoError(t, err)
	survivor := siteapi.SiteContactMergesPreviewParams{WorkspaceID: n.workspace, ContactID: n.contact(t, silentReader).ID}
	choice := siteapi.SiteContactMergeChoice{OtherID: n.contact(t, subscribedReader).ID, TakeEmail: true}
	preview, err := n.owner.SiteContactMergesPreview(t.Context(), &choice, survivor)
	require.NoError(t, err)
	s := env.DB.Scoped(fixtures.ReadersID)

	errs := env.QueueBehindWorkspaceLock(t, s,
		testhelper.Writer{Name: "merge", Run: func() error {
			// test writes: the merge is one side of the race.
			return n.owner.SiteContactMergesCreate(t.Context(), &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(survivor))
		}},
		testhelper.Writer{Name: "on", Run: func() error {
			// test writes: the job of the switch-on is the other side.
			return testhelper.Module[*connectionsubscribers.Module](env).Settle(t.Context(), s, connectionsubscribers.SettleArgs{WorkspaceID: fixtures.ReadersID, ConnectionID: testhelper.Key(connection), On: true})
		}},
	)

	merged := n.proof(t, subscribedReader)
	require.NoError(t, errs["merge"])
	require.NoError(t, errs["on"])
	assert.Equal(t, through(connection), merged)
}

// clickProof is what proof says of an address the person's own click verified: it rests on no Connection.
const clickProof = "person:"

// A click the service recorded is the person's own proof (ADR 0428), and a consent alone, which is what a
// single opt-in is, verifies nothing.
func TestAClickTheServiceRecordedVerifiesTheAddress(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, time.Now().Add(-time.Hour)), subscriber(otherReader), reader(silentReader)}
	connection := readersMembers()
	n.read(t, connection)

	click, singleOptIn, silent := n.proof(t, subscribedReader), n.proof(t, otherReader), n.proof(t, silentReader)
	verified, live := n.env.StoredEvents(t, "email.verified"), n.env.QueuedMessages(t, "email.verified")
	told := n.details(t, connection)
	assert.Equal(t, clickProof, click)
	assert.Empty(t, singleOptIn)
	assert.Empty(t, silent)
	assert.Equal(t, []bool{true}, lo.Map(verified, func(e *ent.Event, _ int) bool { return events.WasHistory(e) }))
	assert.Empty(t, live, "an import starts nothing")
	assert.Equal(t, siteapi.NewOptConnectionSubscribers(siteapi.ConnectionSubscribers{Unverified: 1}), told.Subscribers)
}

func TestAClickVerifiesNobodyWithoutARecordedConsent(t *testing.T) {
	left, silent := unsubscriber(subscribedReader), reader(silentReader)
	left.EmailProven, silent.EmailProven = true, true
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{left, silent, subscriber(otherReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.optOut(t, otherReader)
	// The consent of this click was withdrawn after it.
	n.feed.customers["members"] = []*v1.Customer{clicked(otherReader, time.Now().Add(-time.Hour))}
	n.read(t, connection)
	withdrawn := n.proof(t, otherReader)
	n.feed.customers["members"] = []*v1.Customer{clicked(otherReader, time.Now().Add(time.Minute))}
	n.read(t, connection)

	unsubscribed, noAnswer, consentedAgain := n.proof(t, subscribedReader), n.proof(t, silentReader), n.proof(t, otherReader)
	assert.Empty(t, unsubscribed)
	assert.Empty(t, noAnswer)
	assert.Empty(t, withdrawn)
	assert.Equal(t, clickProof, consentedAgain)
}

func TestAClickVerifiesOnlyTheAddressItWasIn(t *testing.T) {
	n := setupNewsletter(t)
	at := time.Now().Add(-time.Hour)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), clicked(otherReader, at)}
	connection := readersMembers()
	n.read(t, connection)
	n.move(t, otherReader, "moved@reader.example.com")
	// The click was in an address the service has now, and the Contact holds the one from before.
	elsewhere := clicked(lateReader, at)
	elsewhere.ExternalId = subscribedReader
	// This one clicks in the address their Contact has left, later than the click read before.
	n.feed.customers["members"] = []*v1.Customer{elsewhere, clicked(otherReader, at.Add(time.Minute))}
	n.read(t, connection)

	held, moved := n.proof(t, subscribedReader), n.proof(t, "moved@reader.example.com")
	assert.Empty(t, held)
	assert.Empty(t, moved)
}

func TestALaterRecordWithoutTheClickLeavesTheAddressVerified(t *testing.T) {
	for name, now := range map[string]func(string) *v1.Customer{"single opt-in": subscriber, "unsubscribed": unsubscriber, "no answer": reader} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, time.Now().Add(-time.Hour))}
			connection := readersMembers()
			n.read(t, connection)
			n.feed.customers["members"] = []*v1.Customer{now(subscribedReader)}
			n.read(t, connection)

			kept := n.proof(t, subscribedReader)
			assert.Equal(t, clickProof, kept)
		})
	}
}

// The person's click is a stronger proof than the word for their Connection, whichever comes first, so the
// word taken back leaves it.
func TestAClickOutlivesTheWordForItsConnection(t *testing.T) {
	n := setupNewsletter(t)
	at := time.Now().Add(-time.Hour)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(silentReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.vouch(t, connection, true)
	word := n.proof(t, subscribedReader)
	n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, at), clicked(lateReader, at)}
	n.read(t, connection)
	whileOn := n.proof(t, lateReader)

	n.vouch(t, connection, false)

	replaced, both, alone := n.proof(t, subscribedReader), n.proof(t, lateReader), n.proof(t, silentReader)
	assert.Equal(t, through(connection), word)
	assert.Equal(t, clickProof, whileOn)
	assert.Equal(t, clickProof, replaced)
	assert.Equal(t, clickProof, both)
	assert.Empty(t, alone)
}

// The customer's server may take the verification back, and the same click read again does not undo that. A
// click the service recorded after it does.
func TestAClickReadAgainDoesNotUndoTheServersWord(t *testing.T) {
	for name, at := range map[string]time.Time{"with its time": time.Now().Add(-time.Hour).Truncate(time.Second).Add(123456789), "without a time": {}} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, at)}
			connection := readersMembers()
			n.read(t, connection)
			first := n.proof(t, subscribedReader)
			n.serverSays(t, subscribedReader, false)

			n.read(t, connection)
			again := n.proof(t, subscribedReader)
			// A record between the two that says nothing of the click does not make it a new one.
			n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
			n.read(t, connection)
			n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, at)}
			n.read(t, connection)
			later := n.proof(t, subscribedReader)
			n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, time.Now().Add(time.Minute))}
			n.read(t, connection)

			clickedAgain := n.proof(t, subscribedReader)
			assert.Equal(t, clickProof, first)
			assert.Empty(t, again)
			assert.Empty(t, later)
			assert.Equal(t, clickProof, clickedAgain)
		})
	}
}

// The service kept the person's consent before it recorded a click, so the click is news of a known
// subscriber. It is read too where the server's own proof stands, and is no news once the server takes that back.
func TestAClickOfAKnownSubscriberIsReadOnce(t *testing.T) {
	n := setupNewsletter(t)
	at := time.Now().Add(-time.Hour)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader), subscriber(otherReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.serverVerifies(t, otherReader)
	n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, at), clicked(otherReader, at)}
	n.read(t, connection)
	known, server := n.proof(t, subscribedReader), n.proof(t, otherReader)
	n.serverSays(t, otherReader, false)
	n.read(t, connection)

	takenBack := n.proof(t, otherReader)
	assert.Equal(t, clickProof, known)
	assert.Equal(t, "server:", server)
	assert.Empty(t, takenBack)
}

// A store that keeps the record of the click when the customer's address changes says that they clicked in the new
// one, where nobody did. The address may change here first or at the store, and the click may have no time.
func TestAClickInTheAddressBeforeDoesNotVerifyTheNextOne(t *testing.T) {
	at := time.Now().Add(-time.Hour)
	record := func(email string, at time.Time) []*v1.Customer {
		c := clicked(email, at)
		c.ExternalId = "42"
		return []*v1.Customer{c}
	}
	type change func(t *testing.T, n *newsletter, at time.Time)
	here := func(t *testing.T, n *newsletter, _ time.Time) {
		t.Helper()
		n.move(t, subscribedReader, lateReader)
	}
	atTheStore := func(t *testing.T, n *newsletter, at time.Time) {
		t.Helper()
		n.feed.customers["members"] = record(lateReader, at)
		n.read(t, readersMembers())
	}
	for name, tt := range map[string]struct {
		at      time.Time
		changes []change
	}{
		"changed here first":                         {at: at, changes: []change{here, atTheStore}},
		"changed at the store first":                 {at: at, changes: []change{atTheStore, here}},
		"changed here first, without a time":         {changes: []change{here, atTheStore}},
		"changed at the store first, without a time": {changes: []change{atTheStore, here}},
	} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			connection := readersMembers()
			n.feed.customers["members"] = record(subscribedReader, tt.at)
			n.read(t, connection)
			before := n.proof(t, subscribedReader)
			for _, change := range tt.changes {
				change(t, n, tt.at)
			}
			n.read(t, connection)
			n.read(t, connection)
			old := n.proof(t, lateReader)
			n.feed.customers["members"] = record(lateReader, time.Now().Add(time.Minute))
			n.read(t, connection)

			clickedThere := n.proof(t, lateReader)
			assert.Equal(t, clickProof, before)
			assert.Empty(t, old)
			assert.Equal(t, clickProof, clickedThere)
		})
	}
}

// The click read of an address was its holder's: the service's record of the next holder is news.
func TestAClickCountsForThePersonTheAddressPassedTo(t *testing.T) {
	n := setupNewsletter(t)
	at := time.Now().Add(-time.Hour)
	next := clicked(subscribedReader, at)
	next.ExternalId = "next-holder"
	n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, at), reader(silentReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.move(t, subscribedReader, "moved@reader.example.com")
	n.move(t, silentReader, subscribedReader)
	unread := n.proof(t, subscribedReader)
	n.feed.customers["members"] = []*v1.Customer{next}
	n.read(t, connection)

	read := n.proof(t, subscribedReader)
	assert.Empty(t, unread)
	assert.Equal(t, clickProof, read)
}

// A click that verified nobody, since the person had taken their consent back, was not read: it counts once a
// consent is recorded again, here by another service of the Workspace.
func TestAClickCountsOnceTheConsentStandsAgain(t *testing.T) {
	n := setupNewsletter(t)
	n.feed.customers["members"] = []*v1.Customer{subscriber(subscribedReader)}
	connection := readersMembers()
	n.read(t, connection)
	n.optOut(t, subscribedReader)
	n.feed.customers["members"] = []*v1.Customer{clicked(subscribedReader, time.Now().Add(-time.Hour))}
	n.read(t, connection)
	withdrawn := n.proof(t, subscribedReader)
	returned := subscriber(subscribedReader)
	returned.EmailSubscription.RecordedAt = timestamppb.New(time.Now().Add(time.Minute))
	n.feed.customers["guests"] = []*v1.Customer{returned}
	n.read(t, readersGuests())
	consented := n.proof(t, subscribedReader)
	n.read(t, connection)

	verified := n.proof(t, subscribedReader)
	assert.Empty(t, withdrawn)
	assert.Empty(t, consented)
	assert.Equal(t, clickProof, verified)
}

func TestTheNewestClickOfAPageIsTheOneRead(t *testing.T) {
	older, newer := clicked(subscribedReader, time.Now().Add(-2*time.Hour)), clicked(subscribedReader, time.Now().Add(-time.Hour))
	older.ExternalId = "customer-1"
	for name, page := range map[string][]*v1.Customer{"newest first": {newer, older}, "newest last": {older, newer}} {
		t.Run(name, func(t *testing.T) {
			n := setupNewsletter(t)
			n.feed.customers["members"] = page
			connection := readersMembers()
			n.read(t, connection)
			first := n.proof(t, subscribedReader)
			n.serverSays(t, subscribedReader, false)
			n.feed.customers["members"] = []*v1.Customer{newer}
			n.read(t, connection)

			again := n.proof(t, subscribedReader)
			assert.Equal(t, clickProof, first)
			assert.Empty(t, again)
		})
	}
}
