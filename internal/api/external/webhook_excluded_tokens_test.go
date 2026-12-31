package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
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

// halcyonWebhook reads Halcyon's endpoint over /api.
func halcyonWebhook(t *testing.T, env *testhelper.TestEnv) *externalapi.WebhookResource {
	t.Helper()
	hook, err := halcyonManager(t, env).WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: entityIDString(fixtures.WebhookHalcyonID)})
	require.NoError(t, err)
	return &hook.Response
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

// A new endpoint names no token, and hears of the changes of every one.
func TestANewWebhookHearsOfEveryToken(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the new endpoint under test
	made, err := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite).
		WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{URL: "https://example.com/new"}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)

	createContact(t, env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite), "one@example.com")
	createContact(t, env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase), "another@example.com")

	kept := keptFor(t, env, testhelper.Key(made.Response.ID))
	assert.Empty(t, made.Response.ExcludedAPITokenIds)
	assert.Equal(t, []string{systemevent.ContactCreated, systemevent.ContactCreated}, kept)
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
				Handle: func(ctx context.Context, s *ent.Scoped, _ events.Envelope, _ events.DomainEvent) error {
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

// Revoking the token changes nothing on the endpoint, which reads as before, and the token that replaces
// it is heard until the endpoint names it.
func TestAWebhookKeepsNamingATokenThatWasRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	before := halcyonWebhook(t, env)

	// test writes: the revocation the endpoint's list outlives
	err := env.SiteActor(t, fixtures.HalcyonOwnerHalEmail).SiteTokensDelete(t.Context(), siteapi.SiteTokensDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonID), TokenID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonCrmTokenID),
	})
	require.NoError(t, err)
	createContact(t, halcyonShop(t, env), "replacement@halcyon.example")

	after := halcyonWebhook(t, env)
	kept := keptForHalcyon(t, env)
	assert.Equal(t, before, after)
	assert.Equal(t, []string{systemevent.ContactCreated}, kept)
}

// A revoked token stays in the list while another is added, and once taken out it is not put back.
// Fixture: WebhookCodebasicsDisabled names ProductionToken and RevokedToken.
func TestARevokedTokenIsTakenOutOfTheListAndNotPutBack(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	ctx := t.Context()
	anchor, production, revoked := entityIDString(fixtures.AnchorTokenID), entityIDString(fixtures.ProductionTokenID), entityIDString(fixtures.RevokedTokenID)
	webhookID := entityIDString(fixtures.WebhookCodebasicsDisabledID)

	// test writes: the edits of the list under test
	added, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{anchor, production, revoked}},
		externalapi.WebhooksUpdateParams{WebhookID: webhookID, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, fixtures.WebhookCodebasicsDisabledID))})
	require.NoError(t, err)
	takenOut, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{production}},
		externalapi.WebhooksUpdateParams{WebhookID: webhookID, IfMatch: added.ETag})
	require.NoError(t, err)
	_, putBack := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{production, revoked}},
		externalapi.WebhooksUpdateParams{WebhookID: webhookID, IfMatch: takenOut.ETag})
	read, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: webhookID})
	require.NoError(t, err)

	assert.Equal(t, []externalapi.EntityID{anchor, production, revoked}, added.Response.ExcludedAPITokenIds)
	testhelper.ExternalRefusal(t, putBack, http.StatusBadRequest)
	assert.Equal(t, []externalapi.EntityID{production}, read.Response.ExcludedAPITokenIds)
}

// The list takes API tokens of the Workspace alone: anything else is refused on the field, a token of
// another Workspace as one that does not exist, and the endpoint stays as it was.
func TestAWebhookRefusesToLeaveOutWhatIsNoAPITokenOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	before := halcyonWebhook(t, env)
	manager := halcyonManager(t, env)
	halcyon := externalapi.WebhooksUpdateParams{
		WebhookID: entityIDString(fixtures.WebhookHalcyonID), IfMatch: testhelper.ETag(env.WebhookRevision(t.Context(), t, fixtures.WebhookHalcyonID)),
	}

	details := map[string][]string{}
	for name, id := range map[string]int64{
		"no such token":                 999999999,
		"a token of another Workspace":  fixtures.ProductionTokenID,
		"a Personal token":              fixtures.HalcyonPersonalTokenID,
		"an Agent connection":           fixtures.HalcyonAgentConnectionID,
		"an API token that was revoked": fixtures.HalcyonRevokedTokenID,
	} {
		list := []externalapi.EntityID{entityIDString(fixtures.HalcyonCrmTokenID), entityIDString(id)}
		_, updateErr := manager.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: list}, halcyon)
		_, createErr := manager.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{URL: "https://example.com/refused", ExcludedAPITokenIds: list}, externalapi.WebhooksCreateParams{})
		updateRefusal := testhelper.ExternalRefusal(t, updateErr, http.StatusBadRequest, name)
		createRefusal := testhelper.ExternalRefusal(t, createErr, http.StatusBadRequest, name)
		onUpdate, onCreate := testhelper.FieldDetails(updateRefusal.Errors), testhelper.FieldDetails(createRefusal.Errors)

		assert.Equal(t, []string{"/excludedApiTokenIds"}, lo.Keys(onUpdate), name)
		assert.Equal(t, onUpdate, onCreate, name)
		details[name] = onUpdate["/excludedApiTokenIds"]
	}

	assert.Equal(t, details["no such token"], details["a token of another Workspace"], "nothing tells that the token exists")
	after := halcyonWebhook(t, env)
	assert.Equal(t, before, after)
}

// The list is written with the endpoint and read back wherever the endpoint is: an update that does not
// name it keeps it, one that changes it alone moves the ETag, and an empty one clears it.
func TestExternalWebhooksReadAndWriteTheTokensTheyLeaveOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	ctx := t.Context()
	anchor, production := entityIDString(fixtures.AnchorTokenID), entityIDString(fixtures.ProductionTokenID)

	made, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{
		URL: "https://example.com/hook", ExcludedAPITokenIds: []externalapi.EntityID{production, anchor, production},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)
	kept, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("https://example.com/moved")},
		externalapi.WebhooksUpdateParams{WebhookID: made.Response.ID, IfMatch: made.ETag})
	require.NoError(t, err)
	narrowed, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{anchor}},
		externalapi.WebhooksUpdateParams{WebhookID: made.Response.ID, IfMatch: kept.ETag})
	require.NoError(t, err)
	_, stale := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{production}},
		externalapi.WebhooksUpdateParams{WebhookID: made.Response.ID, IfMatch: kept.ETag})
	read, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: made.Response.ID})
	require.NoError(t, err)
	cleared, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{}},
		externalapi.WebhooksUpdateParams{WebhookID: made.Response.ID, IfMatch: narrowed.ETag})
	require.NoError(t, err)

	assert.Equal(t, []externalapi.EntityID{anchor, production}, made.Response.ExcludedAPITokenIds, "each once, ascending")
	assert.Equal(t, made.Response.ExcludedAPITokenIds, kept.Response.ExcludedAPITokenIds)
	assert.Equal(t, []externalapi.EntityID{anchor}, narrowed.Response.ExcludedAPITokenIds)
	assert.NotEqual(t, kept.ETag, narrowed.ETag, "a change of the list alone is a change of the endpoint")
	testhelper.ExternalRefusal(t, stale, http.StatusPreconditionFailed)
	assert.Equal(t, narrowed.Response, read.Response)
	assert.Empty(t, cleared.Response.ExcludedAPITokenIds)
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
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	organization, workspace := entityIDString(fixtures.AcmeOrganizationID), entityIDString(fixtures.AcmeID)
	read, err := c.OrganizationWorkspacesGet(t.Context(), externalapi.OrganizationWorkspacesGetParams{OrganizationID: organization, WorkspaceID: workspace})
	require.NoError(t, err)

	_, err = c.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Acme Renamed"},
		externalapi.OrganizationWorkspacesUpdateParams{OrganizationID: organization, WorkspaceID: workspace, IfMatch: read.ETag})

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
	writer := h.env.ScopedToken(t, fixtures.AcmeID, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	asker := h.env.ScopedToken(t, fixtures.AcmeID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	h.publish("kept.before@example.com")
	h.edit(h.id, &externalapi.UpdateWebhookInput{ExcludedAPITokenIds: []externalapi.EntityID{entityIDString(writer.ID), entityIDString(asker.ID)}})

	h.publish("left.out@example.com")
	h.work()
	heardFirst := h.heardOf()
	require.Equal(t, []string{"kept.before@example.com"}, heardFirst)
	_, err := h.redeliver(h.got()[0].header.Get(standardwebhooks.HeaderWebhookID))
	require.NoError(t, err)
	h.work()

	heard := h.heardOf()
	assert.Equal(t, []string{"kept.before@example.com", "kept.before@example.com"}, heard)
}
