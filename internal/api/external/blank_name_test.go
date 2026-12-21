package external_test

import (
	"net/http"
	"testing"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A name the schema's validators refuse is the client's to fix: 400, never a server error (found by
// fuzzing the contract, mise run check:contract).
func TestExternalBlankNamesAreRefusedWith400(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeBroadcastsWrite)
	const def = `{"kind":"group","combinator":"and","entries":[]}`

	_, segment := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def)}, externalapi.SegmentsCreateParams{})
	// test writes: the update over /api is the operation under test: a blank name is refused
	_, broadcast := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})

	testhelper.ExternalRefusal(t, segment, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, broadcast, http.StatusBadRequest)
}
