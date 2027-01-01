package site_test

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entimage "github.com/getsphericon/sphericon/ent/image"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// uploader is a client of the Member with email whose requests reach the server as over
// the network: with the length of their body, which the in-memory transport leaves at zero.
func uploader(t *testing.T, env *testhelper.TestEnv, email string) *siteapi.Client {
	t.Helper()
	return env.SiteActorVia(t, email, siteapi.WithRequestEditor(testhelper.BufferedBody()))
}

// fetched is the image route's answer: its status, headers and body.
type fetched struct {
	status int
	header http.Header
	body   []byte
}

// fetch is what a mail client gets for address: the image route's answer, without a session.
func fetch(t *testing.T, env *testhelper.TestEnv, address string) fetched {
	t.Helper()
	res := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)).Result()
	defer cleanup.Close(res.Body, "image answer")
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return fetched{status: res.StatusCode, header: res.Header, body: body}
}

// fixtureImage is the stored file of a fixture Image: fixtures/images holds it under its key.
func fixtureImage(t *testing.T, key string) []byte {
	t.Helper()
	file, err := os.ReadFile(filepath.Join(testhelper.ProjectRoot(), "fixtures", "images", key))
	require.NoError(t, err)
	return file
}

// storedImage is the file the Instance's storage holds under the key an Image's address ends with, and
// the type it is served as.
func storedImage(t *testing.T, env *testhelper.TestEnv, address string) (mime string, file []byte) {
	t.Helper()
	stored, err := testhelper.Module[*images.Module](env).Open(t.Context(), path.Base(address))
	require.NoError(t, err)
	defer cleanup.Close(stored.Body, "stored image")
	file, err = io.ReadAll(stored.Body)
	require.NoError(t, err)
	return stored.Type, file
}

// acmeImages is the keys of the Images Acme's library holds: its fixture Image's alone until an
// upload stores another.
func acmeImages(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	keys, err := scoped.New(env.DB, fixtures.AcmeID).Image().Query().Select(entimage.FieldKey).Strings(t.Context())
	require.NoError(t, err)
	return keys
}

// picture is a w×h image of noise, so its file does not compress below its pixels.
func picture(t *testing.T, w, h int) *image.RGBA {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	_, err := rand.Read(img.Pix)
	require.NoError(t, err)
	return img
}

func pngFile(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := picture(t, w, h)
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func jpegFile(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := picture(t, 4, 4)
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

// animatedGIF is a GIF of two frames.
func animatedGIF(t *testing.T) []byte {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	frame := func(c uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
		img.Pix = []uint8{c, c, c, c}
		return img
	}
	var buf bytes.Buffer
	require.NoError(t, gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{frame(0), frame(1)}, Delay: []int{10, 10}}))
	return buf.Bytes()
}

// A picture of each allowed type is stored as it was uploaded, under its own type. Its address is the
// Instance's image route and a random key with the type's extension: no Workspace id and no file name.
func TestSiteImagesCreateStoresAPictureOfEachAllowedType(t *testing.T) {
	for name, tc := range map[string]struct {
		file      []byte
		imageType siteapi.ImageType
		mime, ext string
	}{
		"a PNG":           {pngFile(t, 2, 2), siteapi.ImageTypePNG, "image/png", "png"},
		"a JPEG":          {jpegFile(t), siteapi.ImageTypeJpeg, "image/jpeg", "jpg"},
		"an animated GIF": {animatedGIF(t), siteapi.ImageTypeGIF, "image/gif", "gif"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := uploader(t, env, fixtures.MemberMaryEmail)
			params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(tc.file)}

			img, err := mary.SiteImagesCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Regexp(t, `^`+regexp.QuoteMeta(mediaRoute(env.AppURL))+`[0-9a-f]{32}\.`+tc.ext+`$`, img.URL)
			assert.Equal(t, tc.imageType, img.Type)
			mime, file := storedImage(t, env, img.URL)
			assert.Equal(t, tc.mime, mime)
			assert.Equal(t, tc.file, file)
		})
	}
}

// A stored picture is served at its address to anyone, with its own type, never sniffed, and cached for
// good, since the bytes under a key never change.
func TestAnImagesAddressServesThePicture(t *testing.T) {
	env := testhelper.Setup(t)

	served := fetch(t, env, onAppRoute(env, fixtures.ImageAcmeLogoKey))

	assert.Equal(t, http.StatusOK, served.status)
	picture := fixtureImage(t, fixtures.ImageAcmeLogoKey)
	assert.Equal(t, picture, served.body)
	assert.Equal(t, "image/png", served.header.Get("Content-Type"))
	assert.Equal(t, "nosniff", served.header.Get("X-Content-Type-Options"))
	assert.Equal(t, "public, max-age=31536000, immutable", served.header.Get("Cache-Control"))
}

// An address no upload handed out is not found, as is one of another shape than a key.
func TestAnUnknownImageAddressIsNotFound(t *testing.T) {
	for name, key := range map[string]string{"an unknown key": "0123456789abcdef0123456789abcdef.png", "another shape": "..%2Fsecret.png"} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			answer := fetch(t, env, onAppRoute(env, key))

			assert.Equal(t, http.StatusNotFound, answer.status)
		})
	}
}

// A picture larger than the default body cap but within the image limit is stored: the upload has
// a cap of its own.
func TestSiteImagesCreateStoresAPictureOverTheDefaultBodyCap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Default = 64 }))
	john := uploader(t, env, fixtures.OwnerJohnEmail)
	params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	file := pngFile(t, 8, 8)
	form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(file)}

	img, err := john.SiteImagesCreate(t.Context(), form, params)

	require.NoError(t, err)
	_, stored := storedImage(t, env, img.URL)
	assert.Equal(t, file, stored)
}

// The uploader is the Member who uploaded.
func TestSiteImagesCreateKeepsTheUploader(t *testing.T) {
	env := testhelper.Setup(t)
	mary := uploader(t, env, fixtures.MemberMaryEmail)
	params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2, 2))}

	img, err := mary.SiteImagesCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Image.GetX(t.Context(), testhelper.Key(img.ID))
	assert.Equal(t, new(int64(fixtures.AcmeMemberMembershipID)), stored.MembershipID)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
}

// A file whose bytes are not a PNG, a JPEG or a GIF is refused, whatever it is called or sent as,
// and nothing is stored.
func TestSiteImagesCreateRefusesAnotherType(t *testing.T) {
	for name, file := range map[string]string{
		"a page": "<html><body><script>alert(1)</script></body></html>",
		"an SVG": `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"a WebP": "RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00\x00\x00",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := uploader(t, env, fixtures.OwnerJohnEmail)
			params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := siteapi.SiteImagesCreateReq{Data: strings.NewReader(file)}

			_, err := john.SiteImagesCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refusal), "not a PNG, JPEG or GIF")
			stored := acmeImages(t, env)
			assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
		})
	}
}

// A file over the Instance's image limit is refused with the limit before anything is stored.
func TestSiteImagesCreateRefusesAFileOverTheLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Image = 64 }))
	john := uploader(t, env, fixtures.OwnerJohnEmail)
	params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 8, 8))}

	_, err := john.SiteImagesCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusRequestEntityTooLarge)
	assert.Contains(t, testhelper.SiteMessage(refusal), "64 bytes")
	stored := acmeImages(t, env)
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
}

// Someone outside the Workspace is answered as for a Workspace that does not exist.
func TestSiteImagesCreateHidesTheWorkspaceFromAnOutsider(t *testing.T) {
	env := testhelper.Setup(t)
	jane := uploader(t, env, fixtures.OwnerJaneEmail)
	params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2, 2))}

	_, err := jane.SiteImagesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := acmeImages(t, env)
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
}

// An Instance whose operator set no storage refuses an upload with a code the frontend branches on.
func TestSiteImagesCreateIsRefusedWithoutStorage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BlobURL = "" }))
	john := uploader(t, env, fixtures.OwnerJohnEmail)
	params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2, 2))}

	_, err := john.SiteImagesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := acmeImages(t, env)
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
}

// Every Member's Workspace says whether upload is on, since any Member who edits a message uploads: it is
// on with a storage, and off without one, so the frontend offers none.
func TestSiteWorkspacesGetSaysWhetherUploadIsAvailable(t *testing.T) {
	for name, tc := range map[string]struct {
		blobURL string
		want    bool
	}{
		"with storage":    {"mem://", true},
		"without storage": {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BlobURL = tc.blobURL }))
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

			workspace, err := mary.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, workspace.ImageUploadAvailable)
		})
	}
}

// The library lists the Workspace's pictures alone, newest first, a page at a time, for a Member to reuse
// one. SqLists holds four Images, the First the newest.
func TestSiteImagesListIsNewestFirstAPageAtATime(t *testing.T) {
	first, second := fixtures.ImageSqListsFirstURL, fixtures.ImageSqListsSecondURL
	third, fourth := fixtures.ImageSqListsThirdURL, fixtures.ImageSqListsFourthURL
	for name, tc := range map[string]struct {
		page, pageSize, totalPages int32
		want                       []string
	}{
		"the whole library":      {1, 100, 1, []string{first, second, third, fourth}},
		"the first page of two":  {1, 2, 2, []string{first, second}},
		"the second page of two": {2, 2, 2, []string{third, fourth}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.SqOwnerEmail)
			params := siteapi.SiteImagesListParams{
				WorkspaceID: eid(fixtures.SqListsID), Page: siteapi.NewOptInt32(tc.page), PageSize: siteapi.NewOptInt32(tc.pageSize),
			}

			library, err := owner.SiteImagesList(t.Context(), params)

			require.NoError(t, err)
			addresses := lo.Map(library.Items, func(img siteapi.SiteImage, _ int) string { return img.URL })
			assert.Equal(t, tc.want, addresses)
			assert.Equal(t, int32(4), library.TotalItems)
			assert.Equal(t, tc.totalPages, library.TotalPages)
		})
	}
}

// Every Member of the Workspace may list its library.
func TestSiteImagesListIsAMembersToo(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteImagesListParams{WorkspaceID: eid(fixtures.AcmeID)}

	library, err := mary.SiteImagesList(t.Context(), params)

	require.NoError(t, err)
	addresses := lo.Map(library.Items, func(img siteapi.SiteImage, _ int) string { return img.URL })
	assert.Equal(t, []string{fixtures.ImageAcmeLogoURL}, addresses)
}

func TestSiteImagesListHidesTheWorkspaceFromAnOutsider(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteImagesListParams{WorkspaceID: eid(fixtures.AcmeID)}

	_, err := jane.SiteImagesList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A Workspace's pictures go with its erase, once its deletion window has passed, while another
// Workspace's pictures still serve. The image route reads only the storage: the erase queues
// the deletion of the files, and the job removes them. Razed is past its window.
func TestADeletedWorkspacesPicturesAreErasedWithIt(t *testing.T) {
	env := testhelper.Setup(t)
	library := testhelper.Module[*images.Module](env)

	// test writes: the erase of the due Workspaces is the operation under test: the pictures go with it
	_, err := testhelper.Module[*workspacedeletion.UseCase](env).EraseDue(t.Context())

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, images.DeleteFilesArgs{})
	_, err = library.Open(t.Context(), fixtures.ImageRazedBannerKey)
	require.ErrorIs(t, err, images.ErrNotFound)
	_, kept := storedImage(t, env, fixtures.ImageGlobexLogoURL)
	picture := fixtureImage(t, fixtures.ImageGlobexLogoKey)
	assert.Equal(t, picture, kept)
}
