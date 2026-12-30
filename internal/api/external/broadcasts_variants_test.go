package external_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
)

// A Broadcast holds at most eight Variants (ADR 0152): a create with nine over /api is a 400 naming
// `variants`, and nothing is stored.
func TestExternalBroadcastRefusesANinthVariant(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bearer := env.ScopedBearer(t, authorScopes...)
	variant := `{"channel":"sms","text":"Hi"}`

	rec := send(t, env, bearer, http.MethodPost, "/api/sms-broadcasts", `{"name":"Nine variants","variants":[`+strings.Repeat(variant+`,`, 8)+variant+`]}`,
		map[string]string{"Content-Type": "application/json"})
	stored := env.DB.Scoped(fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Nine variants")).ExistX(ctx)

	refused := pointers(t, rec)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, refused, "/variants")
	assert.False(t, stored, "a refused create stores nothing")
}

// A test duration was set for the Winner metric it was set with (ADR 0152): an update that changes the
// metric and says nothing of the duration takes the new metric's default, 24 hours on revenue.
func TestExternalAChangeOfTheWinnerMetricTakesItsDefaultDuration(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearerFor(t, fixtures.DuetID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	address := "/api/email-broadcasts/" + strconv.FormatInt(fixtures.BroadcastDuetDraftID, 10)
	read := send(t, env, bearer, http.MethodGet, address, "", nil)

	rec := send(t, env, bearer, http.MethodPatch, address, `{"winnerMetric":"revenue_per_recipient"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDuetDraftID)
	assert.Equal(t, new(winnermetric.RevenuePerRecipient), stored.WinnerMetric)
	assert.Equal(t, new(24), stored.TestDuration)
	assert.Equal(t, new(40), stored.TestShare)
}
