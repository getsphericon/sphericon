package external_test

import (
	"bytes"
	"image"
	"image/png"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// pngFile is a picture of w by w pixels.
func pngFile(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, w))))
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

// acmeLibrary is the ids of the Images in Acme's library, newest first.
func acmeLibrary(t *testing.T, env *testhelper.TestEnv) []externalapi.EntityID {
	t.Helper()
	page, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).ImagesList(t.Context(), externalapi.ImagesListParams{})
	require.NoError(t, err)
	return lo.Map(page.Items, func(it externalapi.ImageResource, _ int) externalapi.EntityID { return it.ID })
}

// A picture uploaded over /api joins the library the frontend shows, first as the newest, names no
// uploader, and is served as it is at its address with no session.
func TestExternalAnUploadedPictureJoinsTheLibraryAndIsServed(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 4)

	rec := upload(t, env, file, nil)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := bodyOf(t, rec)
	id := externalapi.EntityID(body["id"].(string))
	library := acmeLibrary(t, env)
	stored, err := env.Unscoped.Image.Get(t.Context(), testhelper.Key(id))
	require.NoError(t, err)
	served := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, body["url"].(string), nil))

	assert.Equal(t, []externalapi.EntityID{id, entityIDString(fixtures.ImageAcmeLogoID)}, library)
	assert.Equal(t, "png", body["type"])
	assert.Nil(t, stored.MembershipID)
	assert.Equal(t, http.StatusOK, served.Code)
	assert.Equal(t, file, served.Body.Bytes())
}

// A retry under the same Idempotency-Key answers the first upload and stores nothing again.
func TestExternalARepeatedUploadStoresOnePicture(t *testing.T) {
	env := testhelper.Setup(t)
	file, key := pngFile(t, 4), map[string]string{"Idempotency-Key": "logo-2026"}

	first := upload(t, env, file, key)
	again := upload(t, env, file, key)
	library := acmeLibrary(t, env)

	require.Equal(t, http.StatusCreated, first.Code, first.Body.String())
	assert.Equal(t, http.StatusCreated, again.Code)
	assert.JSONEq(t, first.Body.String(), again.Body.String())
	uploaded := externalapi.EntityID(bodyOf(t, first)["id"].(string))
	assert.Equal(t, []externalapi.EntityID{uploaded, entityIDString(fixtures.ImageAcmeLogoID)}, library)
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
			library := acmeLibrary(t, tc.env)

			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json"))
			assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ImageAcmeLogoID)}, library)
		})
	}
}

// A picture of more bytes than any other request may carry is stored: an upload has its own cap.
func TestExternalAPictureOverTheDefaultBodyCapIsStored(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Default = 64 }))

	rec := upload(t, env, pngFile(t, 64), nil)

	assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
}

func TestExternalAnImageOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	own, err := c.ImagesGet(t.Context(), externalapi.ImagesGetParams{ImageID: entityIDString(fixtures.ImageAcmeLogoID)})
	require.NoError(t, err)
	_, foreign := c.ImagesGet(t.Context(), externalapi.ImagesGetParams{ImageID: entityIDString(fixtures.ImageGlobexLogoID)})

	assert.Equal(t, fixtures.ImageAcmeLogoURL, own.URL)
	testhelper.ExternalRefusal(t, foreign, http.StatusNotFound)
}
