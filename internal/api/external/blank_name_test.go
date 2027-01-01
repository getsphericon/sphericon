package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/segment"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A name the schema's validators refuse is the client's to fix: 400, never a server error (found by
// fuzzing the contract, mise run check:contract).
func TestExternalBlankNamesAreRefusedWith400(t *testing.T) {
	for name, tc := range map[string]struct {
		send func(*testing.T, *testhelper.TestEnv, *externalapi.Client) error
	}{
		"a Segment": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
				Name: "", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
			}, externalapi.SegmentsCreateParams{})
			return err
		}},
		"a Broadcast": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			revision := env.BroadcastRevision(t.Context(), t, testhelper.Key(draftBroadcast))
			// test writes: the update over /api is the operation under test: a blank name is refused
			_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("")},
				externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(revision), BroadcastID: draftBroadcast})
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeBroadcastsWrite)

			err := tc.send(t, env, c)

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			blankSegments := env.Unscoped.Segment.Query().Where(segment.Name("")).IDsX(t.Context())
			assert.Empty(t, blankSegments)
			blankBroadcasts := env.Unscoped.Broadcast.Query().Where(broadcast.Name("")).IDsX(t.Context())
			assert.Empty(t, blankBroadcasts)
		})
	}
}
