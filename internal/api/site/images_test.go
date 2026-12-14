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
	"regexp"
	"testing"

	ht "github.com/ogen-go/ogen/http"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entimage "github.com/getsphericon/sphericon/ent/image"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// uploadImage uploads file to Acme's image library.
func uploadImage(t *testing.T, client *siteapi.Client, file []byte) (*siteapi.SiteImage, error) {
	t.Helper()
	return uploadImageTo(t, client, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), file)
}

// uploadImageTo uploads file to the image library of the Workspace ws.
func uploadImageTo(t *testing.T, client *siteapi.Client, ws siteapi.EntityId, file []byte) (*siteapi.SiteImage, error) {
	t.Helper()
	// test writes: the image upload is the operation under test: every caller asserts the address it serves or its refusal
	return client.SiteImagesUpload(t.Context(),
		siteapi.SiteImagesUploadReq{Data: bytes.NewReader(file)},
		siteapi.SiteImagesUploadParams{WorkspaceId: ws})
}

// onTheWire is a transport that hands the server a request as the network does: with the length
// of its body, which the in-memory transport leaves at zero, so every layer that reads a body by
// its length reads the picture.
type onTheWire struct{ inner ht.Client }

func (w onTheWire) Do(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	return w.inner.Do(r)
}

// uploader is a client of the Member with email whose requests reach the server as over
// the network.
func uploader(t *testing.T, env *testhelper.TestEnv, email string) *siteapi.Client {
	t.Helper()
	return env.SiteActorVia(t, email, func(inner ht.Client) ht.Client { return onTheWire{inner} })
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

// acmeImages is the keys of the Images Acme's library holds: its fixture Image's alone until an
// upload stores another.
func acmeImages(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	keys, err := env.Unscoped.Image.Query().Where(entimage.HasWorkspaceWith(workspace.ID(fixtures.AcmeID))).Select(entimage.FieldKey).Strings(t.Context())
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

// A picture of each allowed type is stored as it was uploaded and served at its address to anyone,
// with its own type, never sniffed, and cached for good, since the bytes under a key never change.
func TestAnUploadedPictureIsServedAtItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	member := uploader(t, env, fixtures.MemberMaryEmail)
	cases := []struct {
		name string
		file []byte
		typ  siteapi.ImageType
		mime string
		ext  string
	}{
		{"png", pngFile(t, 2, 2), siteapi.ImageTypePNG, "image/png", "png"},
		{"jpeg", jpegFile(t), siteapi.ImageTypeJpeg, "image/jpeg", "jpg"},
		{"animated gif", animatedGIF(t), siteapi.ImageTypeGIF, "image/gif", "gif"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := uploadImage(t, member, tc.file)
			require.NoError(t, err)
			res := fetch(t, env, img.URL)

			// The address is the Instance's image route and a random key with the type's extension:
			// no Workspace id and no file name.
			assert.Regexp(t, `^`+regexp.QuoteMeta(env.AppURL)+`/media/[0-9a-f]{32}\.`+tc.ext+`$`, img.URL)
			assert.Equal(t, tc.typ, img.Type)
			assert.Equal(t, http.StatusOK, res.status)
			assert.Equal(t, tc.file, res.body)
			assert.Equal(t, tc.mime, res.header.Get("Content-Type"))
			assert.Equal(t, "nosniff", res.header.Get("X-Content-Type-Options"))
			assert.Equal(t, "public, max-age=31536000, immutable", res.header.Get("Cache-Control"))
		})
	}
}

// A picture larger than the default body cap but within the image limit is stored: the upload has
// a cap of its own.
func TestAPictureOverTheDefaultBodyCapIsStored(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Default = 64 }))
	owner := uploader(t, env, fixtures.OwnerJohnEmail)
	file := pngFile(t, 8, 8)

	img, err := uploadImage(t, owner, file)
	require.NoError(t, err)
	res := fetch(t, env, img.URL)

	assert.Equal(t, file, res.body)
}

// An address no upload handed out is not found, as is one of another shape than a key.
func TestAnUnknownAddressIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	unknown := fetch(t, env, env.AppURL+"/media/0123456789abcdef0123456789abcdef.png")
	malformed := fetch(t, env, env.AppURL+"/media/..%2Fsecret.png")

	assert.Equal(t, http.StatusNotFound, unknown.status)
	assert.Equal(t, http.StatusNotFound, malformed.status)
}

// A file whose bytes are not a PNG, a JPEG or a GIF is refused, whatever it is called or sent as,
// and nothing is stored: the library holds its fixture Image alone.
func TestAnUploadOfAnotherTypeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := uploader(t, env, fixtures.OwnerJohnEmail)

	_, disguised := uploadImage(t, owner, []byte("<html><body><script>alert(1)</script></body></html>"))
	_, svg := uploadImage(t, owner, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	_, webp := uploadImage(t, owner, []byte("RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00\x00\x00"))

	stored := acmeImages(t, env)

	refusedDisguised := testhelper.SiteRefusal(t, disguised, http.StatusBadRequest)
	refusedSVG := testhelper.SiteRefusal(t, svg, http.StatusBadRequest)
	refusedWebP := testhelper.SiteRefusal(t, webp, http.StatusBadRequest)
	assert.Contains(t, refusedDisguised.Detail.Value, "not a PNG, JPEG or GIF")
	assert.Contains(t, refusedSVG.Detail.Value, "not a PNG, JPEG or GIF")
	assert.Contains(t, refusedWebP.Detail.Value, "not a PNG, JPEG or GIF")
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
}

// A file over the Instance's image limit is refused with the limit before anything is stored.
func TestAnUploadOverTheLimitIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Image = 64 }))
	owner := uploader(t, env, fixtures.OwnerJohnEmail)

	_, err := uploadImage(t, owner, pngFile(t, 8, 8))
	stored := acmeImages(t, env)

	tooLarge := testhelper.SiteRefusal(t, err, http.StatusRequestEntityTooLarge)
	assert.Contains(t, tooLarge.Detail.Value, "64 bytes")
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
}

// Every Member of the Workspace may upload, as every Member may edit a message; someone outside it
// is answered as for a Workspace that does not exist, and no session is refused.
func TestOnlyAMemberUploadsToTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 2, 2)

	_, member := uploadImage(t, uploader(t, env, fixtures.MemberMaryEmail), file)
	_, outsider := uploadImage(t, uploader(t, env, fixtures.OutsiderOscarEmail), file)
	_, otherWorkspace := uploadImage(t, uploader(t, env, fixtures.OwnerJaneEmail), file)
	_, anonymous := uploadImage(t, env.SiteAnonymous(t), file)

	require.NoError(t, member)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	testhelper.SiteRefusal(t, otherWorkspace, http.StatusNotFound)
	testhelper.SiteRefusal(t, anonymous, http.StatusUnauthorized)
}

// An Instance whose operator set no storage refuses an upload with a code the console branches on,
// and its Workspaces say upload is off, so the console offers none.
func TestAnUploadWithoutStorageIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BlobURL = "" }))
	owner := uploader(t, env, fixtures.OwnerJohnEmail)

	_, err := uploadImage(t, owner, pngFile(t, 2, 2))
	stored := acmeImages(t, env)
	view := workspaceOf(t, owner, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeImageStorageNotConfigured, refused.Code)
	assert.Equal(t, []string{fixtures.ImageAcmeLogoKey}, stored)
	assert.False(t, view.ImageUploadAvailable)
}

// With storage, every Member's Workspace says upload is on: any Member who edits a message uploads.
func TestUploadIsAvailableWithStorage(t *testing.T) {
	env := testhelper.Setup(t)

	view := workspaceOf(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	assert.True(t, view.ImageUploadAvailable)
}

// The uploader is the Member who uploaded.
func TestAnImageKeepsItsUploader(t *testing.T) {
	env := testhelper.Setup(t)

	img, err := uploadImage(t, uploader(t, env, fixtures.MemberMaryEmail), pngFile(t, 2, 2))
	require.NoError(t, err)
	stored, err := env.Unscoped.Image.Get(t.Context(), testhelper.Key(img.ID))
	require.NoError(t, err)

	assert.Equal(t, new(int64(fixtures.AcmeMemberMembershipID)), stored.MembershipID)
}

// listImages is a page of workspaceID's image library, pageSize Images long.
func listImages(t *testing.T, client *siteapi.Client, workspaceID siteapi.EntityId, page, pageSize int32) (*siteapi.SiteImagesListOK, error) {
	t.Helper()
	return client.SiteImagesList(t.Context(), siteapi.SiteImagesListParams{
		WorkspaceId: workspaceID, Page: siteapi.NewOptInt32(page), PageSize: siteapi.NewOptInt32(pageSize),
	})
}

// urls is the addresses of a page's Images, in its order.
func urls(page *siteapi.SiteImagesListOK) []string {
	return lo.Map(page.Items, func(img siteapi.SiteImage, _ int) string { return img.URL })
}

// The library lists the Workspace's pictures newest first, a page at a time, for a Member to reuse
// one; another Workspace's pictures are not among them. SqLists holds four Images, the First the
// newest.
func TestTheLibraryListsTheWorkspacesPicturesNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	owner := uploader(t, env, fixtures.SqOwnerEmail)

	sq := testhelper.EID[siteapi.EntityId](fixtures.SqListsID)
	whole, err := listImages(t, owner, sq, 1, 100)
	require.NoError(t, err)
	newest, err := listImages(t, owner, sq, 1, 2)
	require.NoError(t, err)
	next, err := listImages(t, owner, sq, 2, 2)
	require.NoError(t, err)
	globex, err := listImages(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityId](fixtures.GlobexID), 1, 100)
	require.NoError(t, err)

	named := []string{fixtures.ImageSqListsFirstURL, fixtures.ImageSqListsSecondURL, fixtures.ImageSqListsThirdURL, fixtures.ImageSqListsFourthURL}
	assert.Equal(t, named, urls(whole), "newest first")
	assert.EqualValues(t, 4, whole.TotalItems)
	assert.EqualValues(t, 1, whole.TotalPages)
	assert.Equal(t, named[:2], urls(newest))
	assert.EqualValues(t, 4, newest.TotalItems)
	assert.EqualValues(t, 2, newest.TotalPages)
	assert.Equal(t, named[2:], urls(next), "the second page of two starts with the picture after them")
	assert.Contains(t, urls(globex), fixtures.ImageGlobexLogoURL)
	assert.NotContains(t, urls(globex), fixtures.ImageSqListsFirstURL, "another Workspace's pictures are not among them")
	assert.NotContains(t, urls(whole), fixtures.ImageGlobexLogoURL)
}

// Every Member of the Workspace may list its library; someone outside it is answered as for a
// Workspace that does not exist, and no session is refused.
func TestOnlyAMemberListsTheLibrary(t *testing.T) {
	env := testhelper.Setup(t)

	_, member := listImages(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), 1, 25)
	_, outsider := listImages(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), 1, 25)
	_, otherWorkspace := listImages(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), 1, 25)
	_, anonymous := listImages(t, env.SiteAnonymous(t), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), 1, 25)

	require.NoError(t, member)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	testhelper.SiteRefusal(t, otherWorkspace, http.StatusNotFound)
	testhelper.SiteRefusal(t, anonymous, http.StatusUnauthorized)
}

// A Workspace's pictures go with its erase, once its deletion window has passed: their addresses
// are not found, while another Workspace's pictures still serve. The image route reads only the
// storage, so an address that is not found is a key the storage no longer holds: the erase queues
// the deletion of the files, and the job removes them. Razed's (past its window) and Globex's fixture
// Images are stored.
func TestADeletedWorkspacesPicturesAreErasedWithIt(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the erase of the due Workspaces is the operation under test: the pictures go with it
	_, err := testhelper.Module[*workspacedeletion.UseCase](env).EraseDue(t.Context())
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, images.DeleteFilesArgs{})
	erased := fetch(t, env, onAppRoute(env, fixtures.ImageRazedBannerKey))
	kept := fetch(t, env, onAppRoute(env, fixtures.ImageGlobexLogoKey))

	assert.Equal(t, http.StatusNotFound, erased.status)
	assert.Equal(t, http.StatusOK, kept.status)
	assert.Equal(t, "image/png", kept.header.Get("Content-Type"))
}
