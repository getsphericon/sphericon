package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// initechClient is an /api client for the Initech Workspace, the tenant that holds the
// fixture Contact carrying every dependent row (ContactErasable).
func initechClient(t *testing.T, env *testhelper.TestEnv, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, scopes...))
}

func eraseErasable(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the Contact erasure through /api is the operation under test: every caller asserts the state it leaves (its rows, the Erasure and the export streams that announce it)
	err := initechClient(t, env, "contacts:erase").ContactsDelete(t.Context(),
		externalapi.ContactsDeleteParams{ID: entityIDString(fixtures.ContactErasableID)})
	require.NoError(t, err)
}

func eventByID(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Event {
	t.Helper()
	e, err := env.Unscoped.Event.Get(t.Context(), id)
	require.NoError(t, err)
	return e
}

func TestExternalContactsEraseNeedsTheEraseScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.ContactErasableID)

	err := initechClient(t, env, "contacts:read", "contacts:write").ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "contacts:write does not erase")
	still, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, still)

	eraseErasable(t, env)
	gone, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

func TestExternalContactsEraseDoesNotMoveRatesOrMetering(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := initechClient(t, env, "contacts:erase", "sending_domains:read")

	ratesOf := func() any {
		ok, err := c.SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{})
		require.NoError(t, err)
		return ok.Items
	}
	// The billable/reported volume: system Event rows per action in the Workspace.
	countsOf := func() map[string]int {
		var rows []struct {
			Action string `json:"action"`
			Count  int    `json:"count"`
		}
		require.NoError(t, env.Unscoped.Event.Query().
			Where(event.WorkspaceID(fixtures.InitechID)).
			GroupBy(event.FieldAction).
			Aggregate(ent.As(ent.Count(), "count")).
			Scan(ctx, &rows))
		out := map[string]int{}
		for _, r := range rows {
			out[r.Action] = r.Count
		}
		return out
	}

	ratesBefore, countsBefore := ratesOf(), countsOf()
	assert.Equal(t, 2, countsBefore[systemevent.EmailSent])

	err := c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: entityIDString(fixtures.ContactErasableID)})
	require.NoError(t, err)

	assert.Equal(t, ratesBefore, ratesOf(), "complaint and bounce rates")
	countsAfter := countsOf()
	for _, action := range []string{
		systemevent.EmailSent, systemevent.EmailOpened, systemevent.EmailClicked, systemevent.EmailDelivered, systemevent.EmailDelayed,
		systemevent.EmailDropped, systemevent.EmailBounced, systemevent.EmailComplained, systemevent.EmailUnsubscribed,
		systemevent.ContactCreated,
	} {
		assert.Equalf(t, countsBefore[action], countsAfter[action], "%s count", action)
	}
}

func TestExternalContactsEraseIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// An Acme token cannot erase an Initech Contact: it does not exist for Acme.
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(ctx,
		externalapi.ContactsDeleteParams{ID: entityIDString(fixtures.ContactErasableID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	still, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, still)
	sent := eventByID(t, env, fixtures.EventErasableSentID)
	assert.Equal(t, fixtures.ContactErasableEmail, sent.Email.String())
}

// An erased person who reappears is a new Contact, and the surviving opt-out still binds
// their address.
func TestExternalContactsEraseDoesNotBlockReappearance(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	eraseErasable(t, env)

	created, err := initechClient(t, env, "contacts:write").ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactErasableEmail),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	assert.NotEqual(t, entityIDString(fixtures.ContactErasableID), created.Response.ID)

	optOuts, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactErasableEmail), unsubscribe.WorkspaceID(fixtures.InitechID)).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.UnsubscribeErasableID}, optOuts, "the opt-out outlives the gap")
}

// How the person stopped is not personal data: the opt-out the Erasure keeps still says it (ADR
// 0213), as the consent read of the address's next Contact shows.
func TestExternalContactsEraseKeepsHowTheOptOutWasMade(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	_, err := initechClient(t, env, "contacts:write").UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactErasableEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	eraseErasable(t, env)

	created, err := initechClient(t, env, "contacts:write").ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactErasableEmail),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	read := channelOf(t, consentOf(t, initechClient(t, env, "contacts:read"), testhelper.Key(created.Response.ID)), externalapi.ChannelStateChannelEmail)
	vias := lo.SliceToMap(read.OptOuts, func(o externalapi.StandingOptOut) (externalapi.SendingSourceKind, externalapi.NilOptOutVia) {
		return o.SendingSource.Kind, o.Via
	})
	assert.Equal(t, externalapi.NewNilOptOutVia(externalapi.OptOutViaManual), vias[externalapi.SendingSourceKindEverything],
		"the address's next Contact reads the opt-out the Erasure kept, and how it was made")
}

// The contact.erased signal names the API token that asked for the Erasure.
func TestExternalContactsEraseRecordsTheTokenRequester(t *testing.T) {
	env := testhelper.Setup(t)

	eraseErasable(t, env)

	msgs := env.QueuedMessages(t, systemevent.ContactErased)
	requesterKinds := lo.Map(msgs, func(m testhelper.QueuedMessage, _ int) any { return m.Data["requesterKind"] })
	require.Equal(t, []any{"api_token"}, requesterKinds)
	assert.NotZero(t, msgs[0].Data["requesterId"])
}
