package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/brandkit"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast over the API, created, read, updated and test sent through email's own
// endpoints (ADR 0210). What every Channel shares (the list, Segment, Schedule, the report) stays on
// /broadcasts.

// An email Broadcast's read holds email's content only, and names its Channel beside it.
func TestExternalEmailBroadcastReadHoldsOnlyEmailFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)
	resource, content := testhelper.JSONKeys(t, read), testhelper.JSONKeys(t, &read.Variants[0])

	assert.Equal(t, fixtures.BroadcastDraftName, read.Name)
	assert.Contains(t, resource, "channel")
	assert.Empty(t, lo.Intersect(resource, []string{"recipients", "unsent"}))
	assert.Equal(t, []string{"body", "channel", "doc", "fromName", "id", "previewText", "style", "subject"}, content)
}

// An email create that names no content takes email's defaults: an empty subject and body, the Brand
// kit's style, and the Integration's From, which no From of its own names.
func TestExternalEmailBroadcastCreateWithoutContentTakesEmailsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	// test writes: the create over /api is the operation under test: the shape of the created email Broadcast
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{Name: "Spring"})

	require.NoError(t, err)
	kit := env.Unscoped.BrandKit.Query().Where(brandkit.WorkspaceID(fixtures.AcmeID)).OnlyX(t.Context())
	style := externalapi.MessageStyle{
		BackgroundColor: externalapi.HexColor(kit.BackgroundColor), TextColor: externalapi.HexColor(kit.TextColor),
		AccentColor: externalapi.HexColor(kit.AccentColor), ButtonTextColor: externalapi.HexColor(kit.ButtonTextColor),
		HeadingFont: externalapi.FontFamily(kit.HeadingFont), BodyFont: externalapi.FontFamily(kit.BodyFont), ButtonRadius: 4,
	}
	require.NotEmpty(t, created.Response.Variants)
	assert.Equal(t, []externalapi.EmailBroadcastVariant{{
		ID:       created.Response.Variants[0].ID,
		Channel:  externalapi.EmailBroadcastVariantChannelEmail,
		Style:    style,
		FromName: externalapi.NilString{Null: true},
	}}, created.Response.Variants)
	assert.True(t, created.Response.FromEmail.Null)
	assert.True(t, created.Response.SegmentID.Null, "the audience is chosen later (ADR 0149)")
}
