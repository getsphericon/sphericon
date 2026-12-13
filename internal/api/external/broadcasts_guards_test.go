package external_test

import (
	"errors"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"net/http"
	"strings"
	"testing"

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
			_, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{Name: externalapi.Name(name), Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{}), SegmentId: externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID))})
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
				externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", refused.Detail.Value)
			assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name)
		})
	}
}

// A provider failure on a test send is a fault of the send, not a refusal of the request: a 500
// that says nothing of the cause, and the broadcast stays a draft.
func TestExternalBroadcastTestSendReportsAFailedSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	env.CustomerMail.SetErr(errors.New("smtp unavailable"))

	// test writes: the test send over /api is the operation under test: the guards refuse the request
	_, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.BroadcastsTestSendParams{ID: draftBroadcast})
	failed := testhelper.ExternalRefusal(t, err, http.StatusInternalServerError)
	assert.False(t, failed.Detail.IsSet(), "the 500 names no cause")
	assert.Empty(t, env.CustomerMail.Messages())
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}

// The report carries the reason a broadcast is held.
func TestExternalBroadcastReportCarriesTheHoldReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UnroutedID, apitokens.ScopeBroadcastsRead))

	report, err := c.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: entityIDString(fixtures.BroadcastUnroutedNewsletterID)})
	require.NoError(t, err)
	assert.Equal(t, externalapi.HoldReasonUnverifiedDomain, report.HoldReason.Value)
}
