package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An automation of another Workspace is not a valid sendingSource: 400, and no
// Unsubscribe row is written.
func TestExternalUnsubscribesCreateRejectsForeignAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination:   fixtures.ContactAliceEmail,
		SendingSource: testhelper.SendingSourceIn(sendingsource.Automation(fixtures.AutomationGlobexID)),
	}, externalapi.UnsubscribesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	written, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, written)
}
