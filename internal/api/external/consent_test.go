package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func eligible(t *testing.T, env *testhelper.TestEnv, dest string, mode eligibility.Mode) eligibility.Decision {
	t.Helper()
	return eligibleIn(t, env, fixtures.AcmeID, channels.Email, dest, mode)
}

// eligibleIn is Send eligibility of a Destination in the Workspace.
func eligibleIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, channel channels.Channel, dest string, mode eligibility.Mode) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, workspaceID), eligibility.CheckInput{Channel: channel, Destination: dest, Mode: mode})
	require.NoError(t, err)
	return d
}

// Fixture contact 1 (alice) starts eligible everywhere; an agent-added Suppression
// takes her out of every send surface, transactional included.
func TestExternalSuppressionsCreateNarrowsEligibility(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)
	broadcastsBefore := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	require.True(t, broadcastsBefore.Eligible)
	transactionalBefore := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Transactional())
	require.True(t, transactionalBefore.Eligible)

	createdAnswer, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "Alice@Example.com"}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, fixtures.ContactAliceEmail, created.Destination)
	assert.Equal(t, externalapi.SuppressionReasonManual, created.Reason)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Suppression().Query().Where(suppression.DestinationEQ(fixtures.ContactAliceEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, entityIDString(row.ID), created.ID, "the answer names the row it stored")

	broadcasts := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.Suppressed, broadcasts.Reason)
	transactional := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Transactional())
	assert.False(t, transactional.Eligible, "suppression blocks transactional sends too")
}

// A number is suppressed on sms in E.164, and the resource says so.
func TestExternalSuppressionsCreateSuppressesANumberOnSMS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)

	createdAnswer, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{
		Channel: externalapi.NewOptSuppressionChannel(externalapi.SuppressionChannelSMS), Destination: "+1 415 555 0132",
	}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, externalapi.SuppressionChannelSMS, created.Channel)
	assert.Equal(t, "+14155550132", created.Destination)
	rows, err := scoped.New(env.DB, fixtures.AcmeID).Suppression().Query().Where(suppression.DestinationEQ("+14155550132")).All(t.Context())
	require.NoError(t, err)
	stored := lo.Map(rows, func(r *ent.Suppression, _ int) string {
		return fmt.Sprintf("%s %s %s", entityIDString(r.ID), r.Channel, r.Reason)
	})
	assert.Equal(t, []string{fmt.Sprintf("%s sms manual", created.ID)}, stored)
}

// Fixture suppression SuppressionGhostBounce (a bounce) already exists: adding it
// again is idempotent and never rewrites the reason.
func TestExternalSuppressionsCreateIsIdempotent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)
	gotAnswer, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: fixtures.SuppressionGhostBounceDestination}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)
	got := gotAnswer.Response
	assert.Equal(t, externalapi.SuppressionReasonBounce, got.Reason, "existing reason kept")

	kept, err := env.Unscoped.Suppression.Query().Where(suppression.DestinationEQ(fixtures.SuppressionGhostBounceDestination)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.SuppressionGhostBounceID}, kept, "the fixture Suppression, and no second one")
}

// optline is a client of the Optline Workspace (fixtures/workspaces.yml), whose Contacts stand in one
// consent state each.
func optline(t *testing.T, env *testhelper.TestEnv, scope apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, scope))
}

// standingOptOuts are the stored opt-outs of the address in the Workspace, as "source via".
func standingOptOuts(t *testing.T, env *testhelper.TestEnv, workspaceID int64, destination string) []string {
	t.Helper()
	rows, err := scoped.New(env.DB, workspaceID).Unsubscribe().Query().Where(unsubscribe.DestinationEQ(destination)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.Unsubscribe, _ int) string {
		return string(r.SendingSource) + " " + string(lo.FromPtr(r.Via))
	})
}

// An email unsubscribe of the broadcasts source: alice leaves broadcasts but remains eligible for
// automations and transactional mail.
func TestExternalUnsubscribesCreateOfBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	broadcastsBefore := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	require.True(t, broadcastsBefore.Eligible)

	createdAnswer, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: "Alice@Example.com", SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, fixtures.ContactAliceEmail, created.Destination)
	assert.Equal(t, externalapi.SendingSource{Kind: externalapi.SendingSourceKindBroadcasts}, created.SendingSource)

	broadcasts := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, broadcasts.Eligible)
	welcomeSeries := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))
	assert.True(t, welcomeSeries.Eligible)
	transactional := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Transactional())
	assert.True(t, transactional.Eligible)
}

// On email the Sending source has no default (ADR 0277): a request without one is refused, the
// problem names `sendingSource`, and nothing is recorded.
func TestExternalUnsubscribesCreateOnEmailRequiresASource(t *testing.T) {
	for name, channel := range map[string]externalapi.OptConsentChannel{
		"channel omitted": {},
		"channel email":   externalapi.NewOptConsentChannel(externalapi.ConsentChannelEmail),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
				Channel: channel, Destination: fixtures.ContactAliceEmail,
			}, externalapi.UnsubscribesCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/sendingSource")
			written := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
			assert.Empty(t, written)
		})
	}
}

// An opt-out of everything stops an Automation's messages too.
func TestExternalUnsubscribesCreateEverything(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	created, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Unsubscribe().Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, entityIDString(row.ID), created.Response.ID, "the answer names the row it stored")
	assert.Equal(t, sendingsource.KindEverything, row.SendingSource)
	welcomeSeries := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))
	assert.False(t, welcomeSeries.Eligible)
}

// Repeating an opt-out that stands records and publishes nothing.
func TestExternalUnsubscribesCreateRepeatedRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	repeated, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactOptlineSuppressedLeftEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, entityIDString(fixtures.UnsubscribeOptlineSuppressedEverythingID), repeated.Response.ID)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineSuppressedLeftEmail)
	assert.Equal(t, []string{"everything api"}, standing)
	published := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	assert.Empty(t, published)
}

// An opt-out an API token records is `api`, on the row and on email.unsubscribed (ADR 0270).
func TestExternalUnsubscribesCreateIsRecordedAsAPI(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	standing := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"broadcasts api"}, standing)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	vias := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) any { return m.Data["via"] })
	assert.Equal(t, []any{events.UnsubscribedByAPI}, vias)
}

func TestExternalUnsubscribesCreateAutomationSource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	in := &externalapi.CreateUnsubscribeInput{
		Destination:   fixtures.ContactAliceEmail,
		SendingSource: testhelper.SendingSourceIn(sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)),
	}
	createdAnswer, err := c.UnsubscribesCreate(t.Context(), in, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, externalapi.SendingSource{
		Kind: externalapi.SendingSourceKindAutomation, AutomationID: externalapi.NewOptEntityID(entityIDString(fixtures.AutomationWelcomeSeriesID)),
	}, created.SendingSource)
	welcomeSeries := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))
	assert.False(t, welcomeSeries.Eligible)
	other := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Automation(fixtures.AutomationWelcomeSeriesID+1)))
	assert.True(t, other.Eligible, "an opt-out of one Automation leaves the others")
	broadcasts := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, broadcasts.Eligible)
}

// A source of no Automation, an `automation` source without its Automation and another kind with
// one are refused, and nothing is written.
func TestExternalUnsubscribesCreateRejectsUnknownSource(t *testing.T) {
	welcome := externalapi.NewOptEntityID(entityIDString(fixtures.AutomationWelcomeSeriesID))
	for name, src := range map[string]externalapi.SendingSourceInput{
		"no such automation":     {Kind: externalapi.SendingSourceKindAutomation, AutomationID: externalapi.NewOptEntityID(entityIDString(999999))},
		"automation without one": {Kind: externalapi.SendingSourceKindAutomation},
		"broadcasts with one":    {Kind: externalapi.SendingSourceKindBroadcasts, AutomationID: welcome},
		"everything with one":    {Kind: externalapi.SendingSourceKindEverything, AutomationID: welcome},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
				Destination: fixtures.ContactAliceEmail, SendingSource: externalapi.NewOptSendingSourceInput(src),
			}, externalapi.UnsubscribesCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			written := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
			assert.Empty(t, written)
		})
	}
}

// Suppressing needs a write scope: reading Contacts is not enough.
func TestExternalSuppressionsCreateRequiresAWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: fixtures.ContactAliceEmail}, externalapi.SuppressionsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	transactional := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Transactional())
	assert.True(t, transactional.Eligible)
}

// Recording an opt-out needs contacts:write.
func TestExternalUnsubscribesCreateRequiresAWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	written := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Empty(t, written)
}

// Adding a Suppression is a scope of its own, as on /ui it is a Permission of its own (ADR
// 0061): a token that writes Contacts and records Unsubscribes suppresses nothing.
func TestExternalSuppressionsCreateNeedsTheSuppressionsWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	_, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: fixtures.ContactAliceEmail}, externalapi.SuppressionsCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, "the API token lacks a scope this operation needs: suppressions:write", refused.Detail.Value)
	transactional := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Transactional())
	assert.True(t, transactional.Eligible, "the refused call suppressed nothing")
}

// Consent only narrows through /api (ADR 0016): the contract has no operation that
// resubscribes, removes an Unsubscribe, lifts a Suppression or removes an Engagement tracking
// consent, but the one the customer's server lifts its own email opt-out with (ADR 0270).
func TestExternalContractHasNoWideningConsentOperation(t *testing.T) {
	raw, err := os.ReadFile("../../../openapi/external.openapi.json")
	require.NoError(t, err)
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(raw, &spec))

	type route struct{ method, path, id string }
	var routes []route
	for path, methods := range spec.Paths {
		for method, op := range methods {
			routes = append(routes, route{method: method, path: path, id: strings.ToLower(op.OperationID + " " + path)})
		}
	}
	for _, r := range routes {
		assert.NotContains(t, r.id, "resubscribe", "%s %s", r.method, r.path)
	}
	// A consent record is created and read back, never changed or removed: no PUT, PATCH or DELETE.
	consent := lo.Filter(routes, func(r route, _ int) bool {
		return strings.Contains(r.path, "suppression") || strings.Contains(r.path, "unsubscribe")
	})
	for _, r := range consent {
		assert.Containsf(t, []string{"get", "post"}, r.method, "%s %s: consent routes only narrow (create) and read", r.method, r.path)
	}
	consentPaths := lo.Uniq(lo.Map(consent, func(r route, _ int) string { return r.path }))
	assert.ElementsMatch(t, []string{"/suppressions", "/suppressions/{suppressionId}", "/unsubscribes", "/unsubscribe-lifts", "/unsubscribes/{unsubscribeId}"}, consentPaths,
		"exactly add-suppression and unsubscribe, with their reads and the lift of an API token's opt-out")
	// Engagement tracking consent is recorded and read, never lifted: a refusal stands until the
	// person lifts it (ADR 0121).
	tracking := lo.Filter(routes, func(r route, _ int) bool { return strings.Contains(r.path, "/engagement-tracking-") })
	assert.ElementsMatch(t, []string{"post /engagement-tracking-grants", "post /engagement-tracking-refusals", "get /engagement-tracking-consents", "get /engagement-tracking-consents/{engagementTrackingConsentId}"},
		lo.Map(tracking, func(r route, _ int) string { return r.method + " " + r.path }))
}

// On Telegram an opt-out by hand covers everything to the user, and is recorded on each Contact Bound to
// it.
func TestExternalUnsubscribesCreateOnTelegramCoversTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JlTgBobID, apitokens.ScopeContactsWrite))

	created, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelTelegram), Destination: fixtures.BindingJlTgBobBobDestination,
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.ConsentChannelTelegram, created.Response.Channel)
	assert.Equal(t, externalapi.SendingSource{Kind: externalapi.SendingSourceKindEverything}, created.Response.SendingSource)
	standing := standingOptOuts(t, env, fixtures.JlTgBobID, fixtures.BindingJlTgBobBobDestination)
	assert.Equal(t, []string{"everything api"}, standing)
	unsubscribed := env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{"via": events.UnsubscribedByAPI})
	assert.Equal(t, entityIDString(fixtures.ContactJlTgBobBobID), externalapi.EntityID(fmt.Sprint(unsubscribed.Data["contactId"])))
}

// A Telegram user suppressed by hand is sent nothing, transactional messages included.
func TestExternalSuppressionsCreateSuppressesATelegramUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)

	created, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{
		Channel: externalapi.NewOptSuppressionChannel(externalapi.SuppressionChannelTelegram), Destination: "4101",
	}, externalapi.SuppressionsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.SuppressionChannelTelegram, created.Response.Channel)
	transactional := eligibleIn(t, env, fixtures.AcmeID, channels.Telegram, "4101", eligibility.Transactional())
	assert.Equal(t, skipreason.Suppressed, transactional.Reason)
}

func TestExternalSuppressionsCreateRefusesATelegramDestinationThatIsNoUserID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)

	_, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{
		Channel: externalapi.NewOptSuppressionChannel(externalapi.SuppressionChannelTelegram), Destination: "@alice",
	}, externalapi.SuppressionsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	written := scoped.New(env.DB, fixtures.AcmeID).Suppression().Query().Where(suppression.DestinationEQ("@alice")).IDsX(t.Context())
	assert.Empty(t, written)
}
