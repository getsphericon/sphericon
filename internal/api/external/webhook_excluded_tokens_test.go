package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/webhookendpointexcludedtoken"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditcredential"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Most tests below run in Halcyon, whose one endpoint (WebhookHalcyon) receives every ordinary Event but
// those of the changes of HalcyonCrmToken, the system that listens on it and writes over /api.
// HalcyonShopToken is another system. An Automation and a Rule answer the creation of a Contact.

// halcyonCRM and halcyonShop are the /api clients of the two systems.
func halcyonCRM(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite))
}

func halcyonShop(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeContactsWrite))
}

// halcyonManager is the /api client that manages Halcyon's endpoint.
func halcyonManager(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite))
}

// storedList is what a write of an endpoint's list may change: the endpoint's revision and the tokens
// it names, ascending.
type storedList struct {
	revision int64
	tokens   []int64
}

func storedListOf(t *testing.T, env *testhelper.TestEnv, endpointID int64) storedList {
	t.Helper()
	tokens := env.Unscoped.WebhookEndpointExcludedToken.Query().
		Where(webhookendpointexcludedtoken.WebhookEndpointID(endpointID)).
		Order(ent.Asc(webhookendpointexcludedtoken.FieldAPITokenID)).AllX(t.Context())
	return storedList{
		revision: env.Unscoped.WebhookEndpoint.GetX(t.Context(), endpointID).Revision,
		tokens:   lo.Map(tokens, func(e *ent.WebhookEndpointExcludedToken, _ int) int64 { return e.APITokenID }),
	}
}

// updateList sends the list to the endpoint of c's Workspace, on the revision it has now.
func updateList(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client, endpointID int64, list ...int64) (*externalapi.WebhooksGetOKHeaders, error) {
	t.Helper()
	params := externalapi.WebhooksUpdateParams{WebhookID: entityIDString(endpointID), IfMatch: testhelper.ETag(env.WebhookRevision(t.Context(), t, endpointID))}
	ids := lo.Map(list, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
	// test writes: the change of the list is what every caller checks
	return c.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: ids}, params)
}

// createBy makes a Contact as a change of the API token, whose creation the endpoint hears of.
func (h *webhookRedeliveriesHarness) createBy(tokenID int64, email string) {
	h.t.Helper()
	ctx := events.WithChangeSource(h.t.Context(), events.TokenSource(auditcredential.APIToken, tokenID))
	// test writes: the change whose delivery is under test, which queues it: no row can hold a queued job.
	_, err := testhelper.Module[*contacts.Module](h.env).Create(ctx, scoped.New(h.env.DB, h.workspace), createdvia.API,
		contacts.CreateInput{Email: new(email)})
	require.NoError(h.t, err)
	h.env.PerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{})
}

// keptForHalcyon dispatches what was published and returns the event types of the deliveries kept for
// Halcyon's endpoint, the oldest first.
func keptForHalcyon(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return keptFor(t, env, fixtures.WebhookHalcyonID)
}

// keptFor is keptForHalcyon for the endpoint of the id.
func keptFor(t *testing.T, env *testhelper.TestEnv, endpointID int64) []string {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	kept, err := env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WebhookEndpointID(endpointID)).
		Order(ent.Asc(webhookdelivery.FieldID)).Select(webhookdelivery.FieldEventType).Strings(t.Context())
	require.NoError(t, err)
	return kept
}

func createContact(t *testing.T, c *externalapi.Client, email string) {
	t.Helper()
	// test writes: the change whose delivery is under test
	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
}

// idaOptsOutOver records Ida's opt-out of the broadcasts over /api.
func idaOptsOutOver(t *testing.T, c *externalapi.Client) {
	t.Helper()
	// test writes: the opt-out whose delivery is under test
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactHalcyonIdaEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
}

// An endpoint that names an API token hears of an opt-out from everyone but that token: a system does not
// hear back what it wrote itself, and nothing else is lost to it.
func TestAWebhookLeavesOutOnlyTheOptOutsOfTheTokenItNames(t *testing.T) {
	heard := []string{systemevent.EmailUnsubscribed}
	for name, tc := range map[string]struct {
		optOut func(t *testing.T, env *testhelper.TestEnv)
		want   []string
	}{
		"recorded with the named token": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			idaOptsOutOver(t, halcyonCRM(t, env))
		}, []string{}},
		"recorded with another token": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			idaOptsOutOver(t, halcyonShop(t, env))
		}, heard},
		"recorded in the frontend": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the opt-out a Member records
			err := env.SiteActor(t, fixtures.HalcyonOwnerHalEmail).SiteContactOptOutsCreate(t.Context(), &siteapi.ContactOptOutInput{
				Channel: siteapi.ChannelStateChannelEmail, SendingSource: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts},
			}, siteapi.SiteContactOptOutsCreateParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactHalcyonIdaID),
			})
			require.NoError(t, err)
		}, heard},
		"made by the person": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the opt-out the person makes on the Preference page
			env.OptOutByLink(t, linktarget.Unsubscribe{
				Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactHalcyonIdaEmail,
				WorkspaceID: fixtures.HalcyonID, ContactID: fixtures.ContactHalcyonIdaID,
			})
		}, heard},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			tc.optOut(t, env)

			kept := keptForHalcyon(t, env)
			assert.ElementsMatch(t, tc.want, kept)
		})
	}
}

// A new endpoint names no token.
func TestANewWebhookNamesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)

	made, err := c.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{URL: "https://example.com/new"}, externalapi.WebhooksCreateParams{})

	require.NoError(t, err)
	assert.Empty(t, made.Response.ExcludedAPITokenIds)
	stored := storedListOf(t, env, testhelper.Key(made.Response.ID))
	assert.Empty(t, stored.tokens)
}

// An endpoint that names no token hears of the changes of every one (fixtures: the endpoint of Relay Hooks).
func TestAWebhookThatNamesNoTokenHearsOfEveryToken(t *testing.T) {
	for name, scopes := range map[string][]apitokens.Scope{
		"one token":     {apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite},
		"another token": {apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayHooksID, scopes...))
			form := &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("heard@relay.test")}

			_, err := c.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

			require.NoError(t, err)
			kept := keptFor(t, env, fixtures.WebhookRelayHooksID)
			assert.Equal(t, []string{systemevent.ContactCreated}, kept)
		})
	}
}

// What a subscriber publishes in the request's own transaction is a change of the request, left out with
// it and delivered with it.
func TestAWebhookLeavesOutWhatASubscriberPublishesWithinTheRequest(t *testing.T) {
	const reaction = "reaction.within_the_request"
	for name, tc := range map[string]struct {
		writer func(*testing.T, *testhelper.TestEnv) *externalapi.Client
		want   []string
	}{
		"of the named token": {halcyonCRM, []string{}},
		"of another token":   {halcyonShop, []string{systemevent.ContactCreated, reaction}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.Bus.UseSubscribers(events.Subscriber{
				Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
					_, ok := ev.(*contactevents.ContactCreated)
					return ok
				},
				Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, _ events.DomainEvent) error {
					return env.Bus.PublishIn(ctx, s, &events.CollectedEvent{WorkspaceID: s.WorkspaceID(), Action: reaction})
				},
			})

			createContact(t, tc.writer(t, env), "reacted@halcyon.example")

			kept := keptForHalcyon(t, env)
			assert.ElementsMatch(t, tc.want, kept)
		})
	}
}

// What a Rule and an Automation do in answer to a change is work of jobs the request queued, so it is
// delivered, though the change they answered is left out.
func TestAWebhookHearsWhatARuleAndAnAutomationAnswerTheNamedToken(t *testing.T) {
	env := testhelper.Setup(t)

	createContact(t, halcyonCRM(t, env), "answered@halcyon.example")
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})

	kept := keptForHalcyon(t, env)
	assert.NotContains(t, kept, systemevent.ContactCreated, "the token's own change")
	assert.Contains(t, kept, systemevent.ContactTagged, "the Rule's answer")
	assert.Contains(t, kept, systemevent.AutomationEnrolled, "the Automation's answer")
}

// Revoking the token changes nothing on the endpoint, and the token that replaces it is heard until the
// endpoint names it.
func TestAWebhookKeepsNamingATokenThatWasRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	before := storedListOf(t, env, fixtures.WebhookHalcyonID)
	owner := env.SiteActor(t, fixtures.HalcyonOwnerHalEmail)
	params := siteapi.SiteTokensDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonID), TokenID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonCrmTokenID),
	}

	// test writes: revoking the token is the operation under test
	err := owner.SiteTokensDelete(t.Context(), params)

	require.NoError(t, err)
	after := storedListOf(t, env, fixtures.WebhookHalcyonID)
	assert.Equal(t, before, after)
}

// A revoked token stays in the list while another is added, and one that is not in it is not put in.
// Fixtures: WebhookCodebasicsDisabled names ProductionToken and RevokedToken, WebhookCodebasics none.
func TestARevokedTokenStaysInTheListWhileAnotherIsAdded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)

	added, err := updateList(t, env, c, fixtures.WebhookCodebasicsDisabledID, fixtures.AnchorTokenID, fixtures.ProductionTokenID, fixtures.RevokedTokenID)

	require.NoError(t, err)
	want := []int64{fixtures.AnchorTokenID, fixtures.ProductionTokenID, fixtures.RevokedTokenID}
	answered := lo.Map(added.Response.ExcludedAPITokenIds, func(id externalapi.EntityID, _ int) int64 { return testhelper.Key(id) })
	assert.Equal(t, want, answered)
	stored := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)
	assert.Equal(t, want, stored.tokens)
}

func TestARevokedTokenIsTakenOutOfTheList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)

	_, err := updateList(t, env, c, fixtures.WebhookCodebasicsDisabledID, fixtures.ProductionTokenID)

	require.NoError(t, err)
	stored := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)
	assert.Equal(t, []int64{fixtures.ProductionTokenID}, stored.tokens)
}

func TestARevokedTokenIsNotPutIntoAList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	before := storedListOf(t, env, fixtures.WebhookCodebasicsID)

	_, err := updateList(t, env, c, fixtures.WebhookCodebasicsID, fixtures.ProductionTokenID, fixtures.RevokedTokenID)

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	details := testhelper.FieldDetails(problem.Errors)
	assert.Equal(t, []string{"/excludedApiTokenIds"}, lo.Keys(details))
	after := storedListOf(t, env, fixtures.WebhookCodebasicsID)
	assert.Equal(t, before, after)
}

// notAPITokens are ids a list of Halcyon's endpoint refuses. One of another Workspace reads as one that
// does not exist, so nothing tells that it exists.
var notAPITokens = map[string]int64{
	"no such token":                 999999999,
	"a token of another Workspace":  fixtures.ProductionTokenID,
	"a Personal token":              fixtures.HalcyonPersonalTokenID,
	"an Agent connection":           fixtures.HalcyonAgentConnectionID,
	"an API token that was revoked": fixtures.HalcyonRevokedTokenID,
}

// excludedRefusal is what every one of notAPITokens is refused with.
const excludedRefusal = "choose API tokens of this workspace that are not revoked: a personal token or an agent connection cannot be left out"

func TestAWebhookUpdateRefusesToLeaveOutWhatIsNoAPITokenOfTheWorkspace(t *testing.T) {
	for name, id := range notAPITokens {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := storedListOf(t, env, fixtures.WebhookHalcyonID)

			_, err := updateList(t, env, halcyonManager(t, env), fixtures.WebhookHalcyonID, fixtures.HalcyonCrmTokenID, id)

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			details := testhelper.FieldDetails(problem.Errors)
			assert.Equal(t, map[string][]string{"/excludedApiTokenIds": {excludedRefusal}}, details)
			after := storedListOf(t, env, fixtures.WebhookHalcyonID)
			assert.Equal(t, before, after)
		})
	}
}

func TestAWebhookCreateRefusesToLeaveOutWhatIsNoAPITokenOfTheWorkspace(t *testing.T) {
	for name, id := range notAPITokens {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := &externalapi.CreateWebhookInput{
				URL:                 "https://example.com/refused",
				ExcludedAPITokenIds: []externalapi.EntityID{entityIDString(fixtures.HalcyonCrmTokenID), entityIDString(id)},
			}

			_, err := halcyonManager(t, env).WebhooksCreate(t.Context(), form, externalapi.WebhooksCreateParams{})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			details := testhelper.FieldDetails(problem.Errors)
			assert.Equal(t, map[string][]string{"/excludedApiTokenIds": {excludedRefusal}}, details)
			stored := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.URL(form.URL)).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// The list is written with the endpoint, each token once and ascending.
func TestExternalWebhookIsCreatedWithTheTokensItLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	anchor, production := entityIDString(fixtures.AnchorTokenID), entityIDString(fixtures.ProductionTokenID)
	form := &externalapi.CreateWebhookInput{URL: "https://example.com/hook", ExcludedAPITokenIds: []externalapi.EntityID{production, anchor, production}}

	made, err := c.WebhooksCreate(t.Context(), form, externalapi.WebhooksCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, []externalapi.EntityID{anchor, production}, made.Response.ExcludedAPITokenIds)
	stored := storedListOf(t, env, testhelper.Key(made.Response.ID))
	assert.Equal(t, []int64{fixtures.AnchorTokenID, fixtures.ProductionTokenID}, stored.tokens)
}

func TestExternalWebhookUpdateThatNamesNoListKeepsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	params := externalapi.WebhooksUpdateParams{
		WebhookID: entityIDString(fixtures.WebhookCodebasicsDisabledID),
		IfMatch:   testhelper.ETag(env.WebhookRevision(t.Context(), t, fixtures.WebhookCodebasicsDisabledID)),
	}

	kept, err := c.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("https://example.com/moved")}, params)

	require.NoError(t, err)
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ProductionTokenID), entityIDString(fixtures.RevokedTokenID)}, kept.Response.ExcludedAPITokenIds)
	stored := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)
	assert.Equal(t, []int64{fixtures.ProductionTokenID, fixtures.RevokedTokenID}, stored.tokens)
}

// A change of the list alone is a change of the endpoint: it moves the ETag.
func TestExternalWebhookChangeOfTheListAloneMovesItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	before := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)

	narrowed, err := updateList(t, env, c, fixtures.WebhookCodebasicsDisabledID, fixtures.ProductionTokenID)

	require.NoError(t, err)
	after := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)
	assert.Greater(t, after.revision, before.revision)
	assert.Equal(t, testhelper.ETag(after.revision), narrowed.ETag)
}

// Fixtures: WebhookRelayTwinSecond is at revision 3.
func TestExternalWebhookListOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayTwinID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite))
	token := env.ScopedToken(t, fixtures.RelayTwinID, apitokens.ScopeContactsRead)
	params := externalapi.WebhooksUpdateParams{WebhookID: entityIDString(fixtures.WebhookRelayTwinSecondID), IfMatch: testhelper.ETag(2)}
	form := &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{entityIDString(token.ID)}}

	_, err := c.WebhooksUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	stored := env.Unscoped.WebhookEndpointExcludedToken.Query().
		Where(webhookendpointexcludedtoken.WebhookEndpointID(fixtures.WebhookRelayTwinSecondID)).AllX(t.Context())
	assert.Empty(t, stored)
}

func TestExternalWebhookEmptyListClearsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)

	cleared, err := updateList(t, env, c, fixtures.WebhookCodebasicsDisabledID)

	require.NoError(t, err)
	assert.Empty(t, cleared.Response.ExcludedAPITokenIds)
	stored := storedListOf(t, env, fixtures.WebhookCodebasicsDisabledID)
	assert.Empty(t, stored.tokens)
}

// The page of endpoints reads the list of each, a revoked token included.
func TestExternalWebhooksListReadsTheTokensEachLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)

	page, err := c.WebhooksList(t.Context(), externalapi.WebhooksListParams{})
	require.NoError(t, err)

	lists := lo.SliceToMap(page.Items, func(w externalapi.WebhookResource) (externalapi.EntityID, []externalapi.EntityID) {
		return w.ID, w.ExcludedAPITokenIds
	})
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ProductionTokenID), entityIDString(fixtures.RevokedTokenID)},
		lists[entityIDString(fixtures.WebhookCodebasicsDisabledID)])
	assert.Equal(t, []externalapi.EntityID{}, lists[entityIDString(fixtures.WebhookCodebasicsID)])
}

// Every way a request brings an API token marks what it publishes with the token.
func TestEveryRequestOfAnAPITokenMarksWhatItPublishes(t *testing.T) {
	email := externalapi.NewOptNilEmailAddress("marked@halcyon.example")
	for name, write := range map[string]func(*testing.T, *testhelper.TestEnv) error{
		"a call": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			_, err := halcyonCRM(t, env).ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: email}, externalapi.ContactsCreateParams{})
			return err
		},
		"a call with an Idempotency-Key": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			_, err := halcyonCRM(t, env).ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: email},
				externalapi.ContactsCreateParams{IdempotencyKey: externalapi.NewOptString("marked-1")})
			return err
		},
		"a batch": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			_, err := halcyonCRM(t, env).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{Email: email}}},
				externalapi.ContactsBatchUpsertParams{})
			return err
		},
		"a tool call of /mcp": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			bearer := env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite)
			_, err := env.ExternalOverMCP(t, bearer).ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: email}, externalapi.ContactsCreateParams{})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := write(t, env)

			require.NoError(t, err)
			sources := sourcesOf(t, env, systemevent.ContactCreated)
			assert.Equal(t, []events.ChangeSource{{Kind: changesource.APIToken, APITokenID: fixtures.HalcyonCrmTokenID}}, sources)
		})
	}
}

// A User's own credential marks what it publishes with its kind and names no token, so no endpoint can
// leave it out.
func TestAUsersOwnTokenMarksItsKindAlone(t *testing.T) {
	for kind, client := range map[changesource.Kind]func(*testing.T, *testhelper.TestEnv) *externalapi.Client{
		changesource.PersonalToken: func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
			t.Helper()
			return env.ExternalWithToken(t, env.PersonalBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail, apitokens.ScopeContactsWrite))
		},
		changesource.AgentConnection: func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
			t.Helper()
			return env.ExternalOverMCP(t, env.AgentConnectionBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail,
				apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite, apitokens.ScopeMcpSend))
		},
	} {
		t.Run(string(kind), func(t *testing.T) {
			env := testhelper.Setup(t)

			createContact(t, client(t, env), "own@halcyon.example")

			sources := sourcesOf(t, env, systemevent.ContactCreated)
			assert.Equal(t, []events.ChangeSource{{Kind: kind}}, sources)
		})
	}
}

// So does an Organization token, on what it changes in a Workspace.
func TestAnOrganizationTokenMarksItsKindAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenRelayPrefix, fixtures.OrganizationTokenRelaySecret))
	revision := env.Unscoped.Workspace.GetX(t.Context(), fixtures.RelayID).Revision
	params := externalapi.OrganizationWorkspacesUpdateParams{
		OrganizationID: entityIDString(fixtures.RelayOrganizationID), WorkspaceID: entityIDString(fixtures.RelayID), IfMatch: testhelper.ETag(revision),
	}

	_, err := c.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Relay Renamed"}, params)

	require.NoError(t, err)
	sources := lo.Uniq(sourcesOf(t, env, events.NameAuditEntry))
	assert.Equal(t, []events.ChangeSource{{Kind: changesource.OrganizationToken}}, sources)
}

// sourcesOf is the ChangeSource of each queued event of the name.
func sourcesOf(t *testing.T, env *testhelper.TestEnv, name string) []events.ChangeSource {
	t.Helper()
	return lo.Map(env.QueuedEnvelopes(t, name), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource })
}

// The list decides what is kept from then on. What was kept before still goes out, and a Redelivery sends
// a kept delivery again, also when the token it was made or is asked for with is named.
func TestAWebhookStillGetsWhatWasKeptBeforeItNamedTheToken(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	writer := h.env.ScopedToken(t, h.workspace, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	asker := h.env.ScopedToken(t, h.workspace, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	h.createBy(writer.ID, "kept.before@example.com")
	h.edit(h.id, webhookendpoints.UpdateInput{ExcludedAPITokenIDs: patch.Set([]int64{writer.ID, asker.ID})})
	h.createBy(writer.ID, "left.out@example.com")
	h.work()
	heardFirst := h.heardOf()
	require.Equal(t, []string{"kept.before@example.com"}, heardFirst)

	_, err := h.redeliver(h.got()[0].header.Get(standardwebhooks.HeaderWebhookID))

	require.NoError(t, err)
	h.work()
	heard := h.heardOf()
	assert.Equal(t, []string{"kept.before@example.com", "kept.before@example.com"}, heard)
}
