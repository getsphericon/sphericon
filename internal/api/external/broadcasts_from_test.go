package external_test

import (
	"net/http"
	"testing"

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
		_, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
			Name:      "from check",
			Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{FromEmail: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(from))}),
			SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
		})
		return err
	}
	require.NoError(t, create("news@"+fixtures.SendingDomainVerifiedDomain))
	testhelper.ExternalRefusal(t, create("news@"+fixtures.SendingDomainUnverifiedDomain), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, create("news@"+fixtures.SendingDomainGlobexDomain), http.StatusBadRequest)

	_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{FromEmail: externalapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainUnverifiedDomain)})}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, int64(fixtures.BroadcastDraftID))))), ID: fixtures.BroadcastDraftID})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("New subject")})}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, int64(fixtures.BroadcastDraftFromLostDomainID))))), ID: fixtures.BroadcastDraftFromLostDomainID})
	require.NoError(t, err)
}
