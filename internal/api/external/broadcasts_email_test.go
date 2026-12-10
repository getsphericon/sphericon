package external_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast over the API, created, read, updated and test sent through email's own
// endpoints (ADR 0210). What every Channel shares (the list, Segment, Schedule, the report) stays on
// /broadcasts.

// jsonKeys are the keys of the JSON object v writes, sorted.
func jsonKeys(t *testing.T, v json.Marshaler) []string {
	t.Helper()
	raw := testhelper.JSONOf(t, v)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(raw), &fields))
	keys := lo.Keys(fields)
	slices.Sort(keys)
	return keys
}

// An email Broadcast's read holds email's content only, and names its Channel beside it.
func TestExternalEmailBroadcastReadHoldsOnlyEmailFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	resource, content := jsonKeys(t, read), jsonKeys(t, &read.Content)

	assert.Equal(t, fixtures.BroadcastDraftName, read.Name)
	assert.Contains(t, resource, "channel")
	assert.Empty(t, lo.Intersect(resource, []string{"recipients", "unsent"}))
	assert.Equal(t, []string{"body", "channel", "doc", "fromEmail", "fromName", "previewText", "style", "subject"}, content)
}

// An email create that names no content takes email's defaults: an empty subject and body, the Brand
// kit's style, and the Integration's From, which no From of its own names.
func TestExternalEmailBroadcastCreateWithoutContentTakesEmailsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{Name: "Spring"})

	require.NoError(t, err)
	kit, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).BrandKitGet(t.Context())
	require.NoError(t, err)
	assert.Equal(t, externalapi.EmailBroadcastContent{
		Channel:  externalapi.EmailBroadcastContentChannelEmail,
		Style:    testhelper.ExternalKitStyle(&kit.Response),
		FromName: externalapi.NilString{Null: true}, FromEmail: externalapi.NilEmailAddress{Null: true},
	}, created.Response.Content)
	assert.True(t, created.Response.SegmentId.Null, "the audience is chosen later (ADR 0202)")
}
