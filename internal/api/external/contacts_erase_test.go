package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	// test writes: the Contact erasure through /api is the operation under test: every caller asserts the state it leaves (its rows)
	err := initechClient(t, env, "contacts:erase").ContactsDelete(t.Context(),
		externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactErasableID)})
	require.NoError(t, err)
}

func eventByID(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Event {
	t.Helper()
	e, err := env.Unscoped.Event.Get(t.Context(), id)
	require.NoError(t, err)
	return e
}

// contacts:write does not erase.
func TestExternalContactsEraseNeedsTheEraseScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := initechClient(t, env, "contacts:read", "contacts:write")

	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactErasableID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	still, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, still)
}

// sendingRates are the trailing complaint and bounce rates of Initech.
func sendingRates(t *testing.T, env *testhelper.TestEnv) map[string][]ratio.Rate {
	t.Helper()
	rates, err := testhelper.Module[*reputation.Module](env).TrailingRates(t.Context(), scoped.New(env.DB, fixtures.InitechID), 365)
	require.NoError(t, err)
	return lo.SliceToMap(rates, func(r reputation.DomainRates) (string, []ratio.Rate) {
		return r.Domain.Domain, []ratio.Rate{r.Complaint, r.ComplaintCoverage, r.Bounce, r.SenderRejection}
	})
}

// eventsByAction is the number of Initech's Events of each action: the billable and reported volume.
func eventsByAction(t *testing.T, env *testhelper.TestEnv) map[string]int {
	t.Helper()
	var rows []struct {
		Action string `json:"action"`
		Count  int    `json:"count"`
	}
	require.NoError(t, env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.InitechID)).
		GroupBy(event.FieldAction).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(t.Context(), &rows))
	return lo.SliceToMap(rows, func(r struct {
		Action string `json:"action"`
		Count  int    `json:"count"`
	}) (string, int) {
		return r.Action, r.Count
	})
}

// The clock is a day after the fixture Events, so the trailing window holds them whatever day the test
// runs. Initech has no Event at a mailbox provider that reports complaints, so the complaint rate stays
// 0 of 0 and is not covered here: the bounce rate, its coverage and the sender rejections are.
func TestExternalContactsEraseDoesNotMoveRatesOrMetering(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC) }))
	c := initechClient(t, env, "contacts:erase")
	actions := []string{
		systemevent.MessageSent, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.MessageDelivered, systemevent.EmailDelayed,
		systemevent.EmailDropped, systemevent.EmailBounced, systemevent.EmailComplained, systemevent.EmailUnsubscribed,
		systemevent.ContactCreated,
	}
	ratesBefore, countsBefore := sendingRates(t, env), eventsByAction(t, env)
	require.Equal(t, 2, countsBefore[systemevent.MessageSent])
	bounce := ratesBefore["mail.initech.test"][2]
	require.Equal(t, []int{1, 2}, []int{bounce.Numerator, bounce.Denominator})

	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactErasableID)})

	require.NoError(t, err)
	ratesAfter := sendingRates(t, env)
	assert.Equal(t, ratesBefore, ratesAfter, "complaint and bounce rates")
	countsAfter := eventsByAction(t, env)
	assert.Equal(t, lo.PickByKeys(countsBefore, actions), lo.PickByKeys(countsAfter, actions))
}

func TestExternalContactsEraseIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// An Acme token cannot erase an Initech Contact: it does not exist for Acme.
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(ctx,
		externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactErasableID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	still, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, still)
	sent := eventByID(t, env, fixtures.EventErasableSentID)
	assert.Equal(t, fixtures.ContactErasableEmail, sent.Email.String())
}

// An erasure does not block the address's next creation: an address left with an opt-out and no
// Contact, as an Erasure leaves it, takes a new Contact, and the opt-out still binds it.
func TestExternalContactsEraseDoesNotBlockReappearance(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	const address = fixtures.UnsubscribeAcmeLeftEntirelyDestination

	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress(address),
	}, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	made := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(address)).OnlyIDX(t.Context())
	assert.Equal(t, made, testhelper.Key(created.Response.ID))
	optOuts := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(address), unsubscribe.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.UnsubscribeAcmeLeftEntirelyID}, optOuts, "the opt-out outlives the gap")
}

// How the person stopped is not personal data: the opt-out the Erasure keeps still says it (ADR
// 0213).
func TestExternalContactsEraseKeepsHowTheOptOutWasMade(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsErase))

	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactPeopleDeskPatID)})

	require.NoError(t, err)
	kept := env.Unscoped.Unsubscribe.GetX(t.Context(), fixtures.UnsubscribePeopleDeskPatID)
	assert.Equal(t, "link", string(lo.FromPtr(kept.Via)))
	assert.Equal(t, "everything", string(kept.SendingSource))
	assert.Equal(t, "pat@peopledesk.test", kept.Destination)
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
