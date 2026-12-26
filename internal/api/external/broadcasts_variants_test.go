package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast holds one Variant for now (ADR 0152): a create with two over /api is a 400 naming
// `variants`, and nothing is stored.
func TestExternalBroadcastRefusesASecondVariant(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bearer := env.ScopedBearer(t, authorScopes...)
	variant := `{"channel":"sms","text":"Hi"}`

	rec := send(t, env, bearer, http.MethodPost, "/api/sms-broadcasts", `{"name":"Two variants","variants":[`+variant+`,`+variant+`]}`,
		map[string]string{"Content-Type": "application/json"})
	stored := env.DB.Scoped(fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Two variants")).ExistX(ctx)

	refused := pointers(t, rec)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, refused, "/variants")
	assert.False(t, stored, "a refused create stores nothing")
}
