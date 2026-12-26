package external_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A blank name, empty or whitespace only, is refused with the same 400 on create and update, and
// nothing is stored or changed.
func TestExternalBroadcastsRefuseABlankName(t *testing.T) {
	for _, name := range []string{"", "   "} {
		t.Run("create "+name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			c := env.ExternalScoped(t, authorScopes...)
			// test writes: the create over /api is the operation under test: the guards refuse the request
			_, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{Name: externalapi.Name(name), Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{}), SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID))})
			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", refused.Detail.Value)

			stored, err := env.Unscoped.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID), broadcast.NameIn(name, strings.TrimSpace(name))).IDs(ctx)
			require.NoError(t, err)
			assert.Empty(t, stored, "nothing is stored")
		})
		t.Run("update "+name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			c := env.ExternalScoped(t, authorScopes...)

			// test writes: the update over /api is the operation under test: the guards refuse the request
			_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName(externalapi.Name(name))},
				externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", refused.Detail.Value)
			assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name)
		})
	}
}

// A failure of the Workspace's own provider on a test send is the author's to fix: a 400 that says
// where to look and nothing of the cause, and the broadcast stays a draft.
func TestExternalBroadcastTestSendReportsAFailedSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	env.CustomerMail.SetErr(errors.New("smtp unavailable"))

	// test writes: a refusal naming no cause, nothing sent, and the draft stays a draft
	_, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.EmailBroadcastsTestSendParams{BroadcastID: draftBroadcast})
	failed := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, failed.Detail.Value, "check the integration's settings")
	assert.NotContains(t, failed.Detail.Value, "smtp unavailable", "the refusal names no cause")
	assert.Empty(t, env.CustomerMail.Messages())
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}

// The report carries the reason a broadcast is held.
func TestExternalBroadcastReportCarriesTheHoldReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UnroutedID, apitokens.ScopeBroadcastsRead))

	report, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastUnroutedNewsletterID)})
	require.NoError(t, err)
	assert.Equal(t, externalapi.HoldReasonUnverifiedDomain, report.HoldReason.Value)
}
