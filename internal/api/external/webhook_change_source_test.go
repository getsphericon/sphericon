package external_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What a delivery says made the change (ADR 0421), read in Halcyon, whose endpoint hears of every ordinary
// Event and leaves out the changes of HalcyonCrmToken alone.

// fromAPIToken is the changeSource of a change made with the API token.
func fromAPIToken(id int64) map[string]any {
	return map[string]any{"kind": "api_token", "apiTokenId": testhelper.ID(id)}
}

// from is the changeSource of any other kind, which names nobody.
func from(kind string) map[string]any {
	return map[string]any{"kind": kind, "apiTokenId": nil}
}

// deliveredToHalcyon dispatches what was published and returns the bodies of the deliveries kept for
// Halcyon's endpoint, by their event type.
func deliveredToHalcyon(t *testing.T, env *testhelper.TestEnv) map[string][]byte {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	bodies := map[string][]byte{}
	for _, d := range env.QueuedDeliveries(t) {
		if d.EndpointID == fixtures.WebhookHalcyonID {
			bodies[d.EventName] = d.Body
		}
	}
	return bodies
}

// The same opt-out says who recorded it, and only an API token is named.
func TestAnOptOutsDeliverySaysWhoRecordedIt(t *testing.T) {
	idasLink := func(t *testing.T, env *testhelper.TestEnv) string {
		t.Helper()
		return env.UnsubscribeToken(t, linktarget.Unsubscribe{
			Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactHalcyonIdaEmail,
			WorkspaceID: fixtures.HalcyonID, ContactID: fixtures.ContactHalcyonIdaID,
		})
	}
	for name, tc := range map[string]struct {
		optOut func(t *testing.T, env *testhelper.TestEnv)
		want   map[string]any
	}{
		"with an API token": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			idaOptsOutOver(t, halcyonShop(t, env))
		}, fromAPIToken(fixtures.HalcyonShopTokenID)},
		"in the frontend": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the opt-out a Member records
			err := env.SiteActor(t, fixtures.HalcyonOwnerHalEmail).SiteContactOptOutsCreate(t.Context(), &siteapi.ContactOptOutInput{
				Channel: siteapi.ChannelStateChannelEmail, SendingSource: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts},
			}, siteapi.SiteContactOptOutsCreateParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HalcyonID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactHalcyonIdaID),
			})
			require.NoError(t, err)
		}, from("user")},
		"by the person on the Preference page": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the opt-out the person makes
			_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{},
				siteapi.SitePublicPreferencesCreateOptOutParams{Token: idasLink(t, env)})
			require.NoError(t, err)
		}, from("contact")},
		"by the person's mail client": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the one-click opt-out the person asks their mail client for
			res := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.LinkUnsubscribe+idasLink(t, env), nil))
			require.Equal(t, http.StatusNoContent, res.Code)
		}, from("contact")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			tc.optOut(t, env)

			source := testhelper.ChangeSourceOf(t, deliveredToHalcyon(t, env)[systemevent.EmailUnsubscribed])
			assert.Equal(t, tc.want, source)
		})
	}
}

// A change with a User's own credential says the kind of the credential, and nothing in the delivery
// tells the User.
func TestAUsersOwnTokenIsSaidByItsKindAlone(t *testing.T) {
	for kind, client := range map[string]func(*testing.T, *testhelper.TestEnv) *externalapi.Client{
		"personal_token": func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
			t.Helper()
			return env.ExternalWithToken(t, env.PersonalBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail, apitokens.ScopeContactsWrite))
		},
		"agent_connection": func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
			t.Helper()
			return env.ExternalOverMCP(t, env.AgentConnectionBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail,
				apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite, apitokens.ScopeMcpSend))
		},
	} {
		t.Run(kind, func(t *testing.T) {
			env := testhelper.Setup(t)

			createContact(t, client(t, env), "own@halcyon.example")

			body := deliveredToHalcyon(t, env)[systemevent.ContactCreated]
			source := testhelper.ChangeSourceOf(t, body)
			assert.Equal(t, from(kind), source)
			assert.NotContains(t, string(body), fixtures.HalcyonOwnerHalEmail)
		})
	}
}

// What a Rule and an Automation publish in answer to a change is the app's own, and does not repeat the
// source of the change.
func TestWhatARuleAndAnAutomationAnswerIsTheSystems(t *testing.T) {
	env := testhelper.Setup(t)

	createContact(t, halcyonShop(t, env), "answered@halcyon.example")
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})

	delivered := deliveredToHalcyon(t, env)
	change := testhelper.ChangeSourceOf(t, delivered[systemevent.ContactCreated])
	rule := testhelper.ChangeSourceOf(t, delivered[systemevent.ContactTagged])
	automation := testhelper.ChangeSourceOf(t, delivered[systemevent.AutomationEnrolled])
	assert.Equal(t, fromAPIToken(fixtures.HalcyonShopTokenID), change)
	assert.Equal(t, from("system"), rule)
	assert.Equal(t, from("system"), automation)
}

// An event a subscriber publishes inside the request's transaction is part of the request's change.
func TestWhatASubscriberPublishesWithinTheRequestHasItsSource(t *testing.T) {
	const reaction = "reaction.within_the_request"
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

	createContact(t, halcyonShop(t, env), "reacted@halcyon.example")

	source := testhelper.ChangeSourceOf(t, deliveredToHalcyon(t, env)[reaction])
	assert.Equal(t, fromAPIToken(fixtures.HalcyonShopTokenID), source)
}

// A Redelivery sends the source the first delivery had, whoever asks for it and even once the token is gone.
func TestAWebhookRedeliverySaysTheFirstSource(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	writer := h.env.ScopedToken(t, fixtures.AcmeID, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	_, deliveryID := h.deliverOne("redeliver.source@example.com")
	// test writes: the token is revoked between the delivery and its Redelivery
	err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTokensDelete(t.Context(), siteapi.SiteTokensDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TokenID: testhelper.EID[siteapi.EntityID](writer.ID),
	})
	require.NoError(t, err)

	_, err = h.redeliver(deliveryID)
	require.NoError(t, err)
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RedeliverArgs{})

	toEndpoint := lo.Filter(h.requestsOf(deliveryID), func(r received, _ int) bool { return r.path == redeliveryPath })
	sources := lo.Map(toEndpoint, func(r received, _ int) any { return testhelper.ChangeSourceOf(t, r.body) })
	assert.Equal(t, []any{fromAPIToken(writer.ID), fromAPIToken(writer.ID)}, sources)
}

// Every event type carries the source, in one shape, and a new one without it fails here.
func TestExternalContractEveryWebhookEventCarriesItsChangeSource(t *testing.T) {
	spec := readWebhookContract(t)
	members := spec.Components.Schemas["WebhookEvent"].OneOf
	require.NotEmpty(t, members)
	for _, member := range members {
		name := strings.TrimPrefix(member.Ref, "#/components/schemas/")
		event := spec.Components.Schemas[name]
		assert.Contains(t, event.Required, "changeSource", name)
		assert.Equal(t, "#/components/schemas/WebhookChangeSource", event.Properties["changeSource"].Ref, name)
	}
}

// The kind is an open enum, as the one of Needs attention is (ADR 0345), and its description names every
// kind known today and what it means.
func TestExternalContractChangeSourceKindIsAnOpenEnum(t *testing.T) {
	spec := readWebhookContract(t)
	kind := spec.Components.Schemas["WebhookChangeSource"].Properties["kind"]
	known := spec.Components.Schemas["WebhookChangeSourceKind"].Enum
	assert.Equal(t, "string", kind.Type)
	assert.Empty(t, kind.Enum, "a closed enum would reject a kind a later release adds")
	assert.Equal(t, "WebhookChangeSourceKind", kind.OpenEnum)
	require.NotEmpty(t, known)
	for _, k := range known {
		assert.Contains(t, kind.Description, fmt.Sprintf("`%s`: ", k))
	}
}
