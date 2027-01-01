package external_test

import (
	"bytes"
	picture "image"
	"image/png"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/image"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// pngFile is a picture of w by w pixels.
func pngFile(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, picture.NewRGBA(picture.Rect(0, 0, w, w))))
	return buf.Bytes()
}

// upload sends file to Acme's image library over /api as over the network, with its length known.
func upload(t *testing.T, env *testhelper.TestEnv, file []byte, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	with := map[string]string{"Content-Type": "application/octet-stream"}
	maps.Copy(with, headers)
	return send(t, env, bearer, http.MethodPost, "/api/images", string(file), with)
}

// storedImages is the ids of the Images Acme has stored.
func storedImages(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Image.Query().Where(image.WorkspaceID(fixtures.AcmeID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// A picture uploaded over /api joins the library the frontend shows: the answer names the stored
// Image and its address, the storage holds the bytes sent, and it names no uploader. The library's
// order and the serving of a stored picture at its address with no session are internal/api/site
// images_test.go's.
func TestExternalAnUploadedPictureJoinsTheLibrary(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 4)

	rec := upload(t, env, file, nil)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := bodyOf(t, rec)
	stored := env.Unscoped.Image.Query().Where(image.WorkspaceID(fixtures.AcmeID), image.IDNEQ(fixtures.ImageAcmeLogoID)).OnlyX(t.Context())
	assert.Equal(t, testhelper.ID(stored.ID), body["id"])
	assert.Equal(t, stored.URL, body["url"])
	assert.Equal(t, "png", body["type"])
	assert.Nil(t, stored.MembershipID)
	blob, err := testhelper.Module[*images.Module](env).Open(t.Context(), stored.Key)
	require.NoError(t, err)
	defer cleanup.Close(blob.Body, "stored image")
	held, err := io.ReadAll(blob.Body)
	require.NoError(t, err)
	assert.Equal(t, file, held)
}

// An upload under an Idempotency-Key keeps its answer, which a retry replays without storing again
// (idempotency_test.go).
func TestExternalAnUploadKeepsItsAnswerUnderTheIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)

	rec := upload(t, env, pngFile(t, 4), map[string]string{"Idempotency-Key": "logo-2026"})

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	row := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("logo-2026")).OnlyX(t.Context())
	assert.Equal(t, new(http.StatusCreated), row.ResponseStatus)
	assert.JSONEq(t, rec.Body.String(), string(row.ResponseBody))
}

// What is no picture, a picture over the limit and one an Instance cannot store are refused, and the
// library stays as it was.
func TestExternalAnUploadIsRefused(t *testing.T) {
	limited := testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Image = 64 })
	unstored := testhelper.WithConfig(func(c *config.Config) { c.BlobURL = "" })
	for name, tc := range map[string]struct {
		env    *testhelper.TestEnv
		file   []byte
		status int
	}{
		"an SVG":         {testhelper.Setup(t), []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), http.StatusBadRequest},
		"over the limit": {testhelper.Setup(t, limited), pngFile(t, 64), http.StatusRequestEntityTooLarge},
		"no storage":     {testhelper.Setup(t, unstored), pngFile(t, 4), http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			rec := upload(t, tc.env, tc.file, nil)

			library := storedImages(t, tc.env)

			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json"))
			assert.Equal(t, []int64{fixtures.ImageAcmeLogoID}, library)
		})
	}
}

// A picture of more bytes than any other request may carry is stored: an upload has its own cap.
func TestExternalAPictureOverTheDefaultBodyCapIsStored(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Default = 64 }))

	file := pngFile(t, 64)

	rec := upload(t, env, file, nil)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created externalapi.ImageResource
	require.NoError(t, created.UnmarshalJSON(rec.Body.Bytes()))
	stored := env.Unscoped.Image.GetX(t.Context(), testhelper.Key(created.ID))
	sent := int64(len(file))
	assert.Equal(t, sent, stored.Size)
}

// The library is listed newest first: Rebuy's newer picture is the one with the higher id.
func TestExternalImagesAreListedNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeTemplatesRead))

	page, err := c.ImagesList(t.Context(), externalapi.ImagesListParams{})

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(img externalapi.ImageResource, _ int) externalapi.EntityID { return img.ID })
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ImageRebuyNewerID), entityIDString(fixtures.ImageRebuyOlderID)}, ids)
}

func TestExternalAnImageIsReadByItsID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	own, err := c.ImagesGet(t.Context(), externalapi.ImagesGetParams{ImageID: entityIDString(fixtures.ImageAcmeLogoID)})

	require.NoError(t, err)
	assert.Equal(t, fixtures.ImageAcmeLogoURL, own.URL)
}

func TestExternalAnImageOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	_, err := c.ImagesGet(t.Context(), externalapi.ImagesGetParams{ImageID: entityIDString(fixtures.ImageGlobexLogoID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
