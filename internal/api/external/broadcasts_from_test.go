package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The From of a Broadcast is a verified Sending domain of the Workspace (ADR 0010).
func TestExternalBroadcastIsCreatedFromAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	form := fromCheck("news@" + fixtures.SendingDomainVerifiedDomain)

	// test writes: the create over /api is the operation under test: the sender fields are refused or kept
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	require.NoError(t, err)
	stored := storedBroadcast(t, env, testhelper.Key(created.Response.ID))
	assert.Equal(t, emailaddress.Address("news@"+fixtures.SendingDomainVerifiedDomain), lo.FromPtr(stored.FromEmail))
}

// fromCheck is a Broadcast with the From address from.
func fromCheck(from string) *externalapi.CreateEmailBroadcastInput {
	return &externalapi.CreateEmailBroadcastInput{
		Name:      "from check",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{}),
		FromEmail: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(from)),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}
}

// The external API, and so MCP, refuses another domain with 400 at save time.
func TestExternalBroadcastIsNotCreatedFromAnotherDomain(t *testing.T) {
	for name, domain := range map[string]string{
		"an unverified domain":         fixtures.SendingDomainUnverifiedDomain,
		"another Workspace's verified": fixtures.SendingDomainGlobexDomain,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
			form := fromCheck("news@" + domain)

			// test writes: the create over /api is the operation under test: the sender fields are refused or kept
			_, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("from check")).ExistX(t.Context())
			assert.False(t, made)
		})
	}
}

func TestExternalBroadcastIsNotGivenAFromOfAnUnverifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	form := &externalapi.UpdateEmailBroadcastInput{
		Variants:  testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{}),
		FromEmail: externalapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainUnverifiedDomain),
	}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastDraftID), IfMatch: testhelper.ETag(1)}
	before := storedBroadcast(t, env, fixtures.BroadcastDraftID).String()

	// test writes: the update over /api is the operation under test: the sender fields are refused or kept
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := storedBroadcast(t, env, fixtures.BroadcastDraftID).String()
	assert.Equal(t, before, after)
}

// An update that leaves the From alone is not re-checked, so a draft whose domain lost verification
// stays editable.
func TestExternalADraftOfALostDomainIsStillEdited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	form := &externalapi.UpdateEmailBroadcastInput{
		Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{Subject: externalapi.NewOptString("New subject")}),
	}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastDraftFromLostDomainID), IfMatch: testhelper.ETag(1)}

	// test writes: the update over /api is the operation under test: the sender fields are refused or kept
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, form, params)

	require.NoError(t, err)
	subjects := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(fixtures.BroadcastDraftFromLostDomainID)).
		Select(broadcastvariant.FieldSubject).StringsX(t.Context())
	assert.Equal(t, []string{"New subject"}, subjects)
}

// A Broadcast is not scheduled from a From on no verified Sending domain (ADR 0233): the external API,
// and so MCP, refuses with a 400 on the From, as the From's save check does.
func TestExternalBroadcastScheduleRefusesAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	form, _ := broadcastInAnHour()
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastDraftFromLostDomainID), IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/fromEmail")
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftFromLostDomainID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assertNoSendJobQueued(t, env)
}

// The review lists that refusal, it does not answer it: the code Schedule refuses with, on the From.
func TestExternalBroadcastReviewListsAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	params := externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastDraftFromLostDomainID)}

	reviewed, err := c.EmailBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	codes := lo.Map(reviewed.Refusals, func(r externalapi.ReviewRefusal, _ int) externalapi.ProblemCode { return r.Code })
	assert.Equal(t, []externalapi.ProblemCode{externalapi.ProblemCodeInvalidRequest}, codes)
	fields := lo.Map(reviewed.Refusals, func(r externalapi.ReviewRefusal, _ int) externalapi.OptString { return r.Field })
	assert.Equal(t, []externalapi.OptString{externalapi.NewOptString("/fromEmail")}, fields)
}
