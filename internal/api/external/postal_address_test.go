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
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// An agent reads the Workspace's postal address before it arms marketing email (ADR 0156): it
// cannot set one, so it sees the gap and asks a person.
func TestExternalWorkspaceCarriesItsPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)

	ws := workspaceOf(t, env)

	assert.Equal(t, "US", ws.PostalAddress.Value.Country)
	assert.Equal(t, "100 Market Street", ws.PostalAddress.Value.Line1)
}

func TestExternalWorkspaceWithoutAPostalAddressShowsTheGap(t *testing.T) {
	env := testhelper.Setup(t)

	ws := workspaceOfID(t, env, fixtures.PostlessID)

	assert.True(t, ws.PostalAddress.Null)
}

func TestExternalSchedulingAnEmailBroadcastWithoutAPostalAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeBroadcastsSend))
	form := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastPostlessDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodePostalAddressRequired, refused.Code)
	stored, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastPostlessDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assert.Equal(t, int64(1), stored.Revision)
	assertNoSendJobQueued(t, env)
}
