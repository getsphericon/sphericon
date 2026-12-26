package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The From of a Broadcast is a verified Sending domain of the Workspace (ADR 0010): the external
// API, and so MCP, refuses another with 400 at save time, and an update that leaves the From
// alone is not re-checked, so a draft whose domain lost verification stays editable.
func TestExternalBroadcastFromEmailMustBeAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)

	create := func(from string) error {
		// test writes: the create over /api is the operation under test: the sender fields are refused or kept
		_, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
			Name:     "from check",
			Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{}), FromEmail: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(from)),
			SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
		})
		return err
	}
	require.NoError(t, create("news@"+fixtures.SendingDomainVerifiedDomain))
	testhelper.ExternalRefusal(t, create("news@"+fixtures.SendingDomainUnverifiedDomain), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, create("news@"+fixtures.SendingDomainGlobexDomain), http.StatusBadRequest)

	// test writes: the update over /api is the operation under test: the sender fields are refused or kept
	_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{}), FromEmail: externalapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainUnverifiedDomain)}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(entityIDString(fixtures.BroadcastDraftID)))))), BroadcastID: entityIDString(fixtures.BroadcastDraftID)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	// test writes: the update over /api is the operation under test: the sender fields are refused or kept
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{Subject: externalapi.NewOptString("New subject")})}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(entityIDString(fixtures.BroadcastDraftFromLostDomainID)))))), BroadcastID: entityIDString(fixtures.BroadcastDraftFromLostDomainID)})
	require.NoError(t, err)
}

// A Broadcast is not scheduled or reviewed from a From on no verified Sending domain (ADR 0233):
// the external API, and so MCP, refuses both with a 400 on the From, as the From's save check does.
func TestExternalBroadcastScheduleAndReviewRefuseAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead)
	id := entityIDString(fixtures.BroadcastDraftFromLostDomainID)

	_, err := c.EmailBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id))))), BroadcastID: id})
	scheduled := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	reviewed, err := c.EmailBroadcastsReview(ctx, externalapi.EmailBroadcastsReviewParams{BroadcastID: id})
	require.NoError(t, err, "the review lists the refusal, it does not answer it")

	assert.Contains(t, testhelper.FieldDetails(scheduled.Errors), "/fromEmail")
	assert.Equal(t, []externalapi.ReviewRefusal{{
		Code: externalapi.ProblemCodeInvalidRequest, Message: reviewed.Refusals[0].Message, Field: externalapi.NewOptString("/fromEmail"),
	}}, reviewed.Refusals, "the code Schedule refuses with, on the From")
}
