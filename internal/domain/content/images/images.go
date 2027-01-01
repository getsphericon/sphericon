// Package images is a Workspace's image library (ADR 0078): the pictures its Members and its API
// tokens upload, each an Image, the file kept in the storage the operator configures (gocloud.dev/blob) under a random key
// and served at a public address that a message shows it by. The bytes are never in the database,
// and nothing processes them: a file is stored as it was uploaded.
package images

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/samber/lo"
	"gocloud.dev/blob"
	"gocloud.dev/gcerrors"
	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/image"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/imagetype"
)

// Refusals of an upload: nothing is stored.
var (
	// ErrStorageNotConfigured means the Instance has no storage for uploads (SPHERICON_BLOB_URL).
	ErrStorageNotConfigured = validation.Conflict("images: no storage is configured", i18n.ErrorsImageStorageNotConfigured).
				Coded(validation.CodeImageStorageNotConfigured)
	// ErrUnsupportedType means the file's bytes are not a PNG, a JPEG or a GIF.
	ErrUnsupportedType = validation.Refuse("images: the file is not a PNG, JPEG or GIF", i18n.ErrorsImageUnsupportedType)
	// ErrTooLarge means the file is larger than the Instance's image limit.
	ErrTooLarge = validation.Refuse("images: the file is larger than the limit", i18n.ErrorsImageTooLarge)
)

// ErrImageNotFound means the Workspace has no Image of that id.
var ErrImageNotFound = validation.NotFound("images: image not found", i18n.ErrorsImageNotFound)

// ErrNotFound means no file is stored under the key: an address never handed out, or one whose
// Workspace's files are gone.
var ErrNotFound = errors.New("images: no such image")

// A key is drawn at random, so two never meet.
var _ = db.Declare(db.Fault("image_key", "the key is 128 random bits drawn at upload"))

// fileType is a type a picture may have: the ent type of its Image and its key's extension.
type fileType struct {
	typ imagetype.Type
	ext string
}

// The types a picture may have, by the MIME type its bytes are (net/http's sniffing of the first
// bytes), which it is served with.
var types = map[string]fileType{
	"image/png":  {imagetype.PNG, "png"},
	"image/jpeg": {imagetype.JPEG, "jpg"},
	"image/gif":  {imagetype.GIF, "gif"},
}

// keyShape is every key the module draws: 128 random bits in hex and the extension of one of the
// types, nothing else. A key of another shape is never looked up.
var keyShape = regexp.MustCompile(`^[0-9a-f]{32}\.(` +
	strings.Join(lo.MapToSlice(types, func(_ string, t fileType) string { return regexp.QuoteMeta(t.ext) }), "|") + `)$`)

// Module keeps the Images of the Workspaces.
type Module struct {
	bucket   *blob.Bucket
	maxBytes int64
}

// New is the image library over the storage bucket, nil when the Instance has none, and the
// largest file it stores, in bytes (SPHERICON_IMAGE_MAX_BYTES).
func New(bucket *blob.Bucket, maxBytes int64) *Module {
	return &Module{bucket: bucket, maxBytes: maxBytes}
}

// Available reports whether the Instance has storage for uploads (SPHERICON_BLOB_URL): without it
// every upload is refused, and the frontend offers none.
func (m *Module) Available() bool { return m.bucket != nil }

// UploadInput is an uploaded file, the Membership of the Member who uploads it, nil for an API token,
// and the base its address is built on.
type UploadInput struct {
	File         io.Reader
	MembershipID *int64
	Base         Base
}

// Base is where an Image's address starts: the Instance's image route on one of its origins, or
// the operator's media origin (SPHERICON_MEDIA_URL), which serves the same keys at its root.
type Base struct {
	origin origin.Origin
	// route is whether the address goes through the image route's prefix.
	route bool
}

// OnRoute is the base of the image route on o: the Instance's own origin or a Tracking domain.
func OnRoute(o origin.Origin) Base { return Base{origin: o, route: true} }

// AtRoot is the base of a media origin that serves each key at its root, such as the operator's
// CDN or public bucket domain.
func AtRoot(o origin.Origin) Base { return Base{origin: o} }

// Upload stores a picture as a new Image of the Workspace: its type read from its bytes (a PNG, a
// JPEG or a GIF, anything else refused), at most the module's limit, kept as it is under a new random
// key with the type's extension, and served at the address built on in.Base, which the Image keeps
// for good. A refused file is not stored.
func (m *Module) Upload(ctx context.Context, s *scoped.Scoped, in UploadInput) (*ent.Image, error) {
	if m.bucket == nil {
		return nil, ErrStorageNotConfigured
	}
	data, err := io.ReadAll(io.LimitReader(in.File, m.maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	if int64(len(data)) > m.maxBytes {
		return nil, ErrTooLarge.Args(map[string]any{"Max": m.maxBytes})
	}
	mime := http.DetectContentType(data)
	kind, ok := types[mime]
	if !ok {
		return nil, ErrUnsupportedType
	}
	key := newKey(kind.ext)
	err = m.bucket.WriteAll(ctx, key, data, &blob.WriterOptions{ContentType: mime})
	if err != nil {
		return nil, fmt.Errorf("store image: %w", err)
	}
	img, err := s.Image().Create().
		SetNillableMembershipID(in.MembershipID).
		SetType(kind.typ).
		SetSize(int64(len(data))).
		SetKey(key).
		SetURL(Address(in.Base, key)).
		Save(ctx)
	if err != nil {
		// The file no row names would be served but listed nowhere.
		cleanup.Report("delete the stored image of a refused row", m.bucket.Delete(context.WithoutCancel(ctx), key))
		return nil, fmt.Errorf("save image: %w", err)
	}
	return img, nil
}

// List is a page of the Workspace's Images, newest first, to reuse one by its address.
// It reads only the rows, so it answers whether or not the Instance has storage.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[*ent.Image], error) {
	return pagination.List(ctx, p, s.Image().Query().Order(ent.Desc(image.FieldCreatedAt), ent.Desc(image.FieldID)))
}

// Get reads one Image of the Workspace, or ErrImageNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Image, error) {
	img, err := s.Image().Get(ctx, id)
	return img, db.NotFoundAs(err, ErrImageNotFound)
}

// Address is the public address of the file under key, served from base: the one place an Image's
// address is built.
func Address(base Base, key string) string {
	if base.route {
		return paths.MediaEndpoint.Link(key).On(base.origin)
	}
	return applink.At("", key).On(base.origin)
}

// File is a stored picture as the image route serves it: its bytes, its MIME type and its size.
type File struct {
	Body io.ReadCloser
	Type string
	Size int64
}

// OpenOwn is Open for a key of the scope's Workspace, for its own Tracking host: a key of another
// Workspace's Image is ErrNotFound there.
func (m *Module) OpenOwn(ctx context.Context, s *scoped.Scoped, key string) (File, error) {
	own, err := s.Image().Query().Where(image.Key(key)).Exist(ctx)
	if err != nil {
		return File{}, fmt.Errorf("find image: %w", err)
	}
	if !own {
		return File{}, ErrNotFound
	}
	return m.Open(ctx, key)
}

// Open reads the file stored under key, for the public image route on the Instance's own origins: it
// needs no session, since the key is drawn at random and listed nowhere. A key of another shape than
// the module draws, or one under which nothing is stored, is ErrNotFound.
func (m *Module) Open(ctx context.Context, key string) (File, error) {
	if m.bucket == nil || !keyShape.MatchString(key) {
		return File{}, ErrNotFound
	}
	r, err := m.bucket.NewReader(ctx, key, nil)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return File{}, ErrNotFound
	}
	if err != nil {
		return File{}, fmt.Errorf("open image: %w", err)
	}
	return File{Body: r, Type: r.ContentType(), Size: r.Size()}, nil
}

// DeleteFilesArgs is the job that deletes the stored files under Keys (DeleteKeys), queued in the
// transaction of a Workspace's erase (ADR 0145) so that it runs iff the erase commits. It names no
// Workspace: the keys are random and hold nothing personal, and the erase purges the jobs of the
// Workspace it commits, which must not take this one. The job runner works it (internal/jobs).
type DeleteFilesArgs struct {
	Keys []string `json:"keys"`
}

// Kind is the job's kind in the queue.
func (DeleteFilesArgs) Kind() string { return "image_files_delete" }

// deleteConcurrency bounds the object store deletes a job runs at once.
const deleteConcurrency = 16

// KeysOf is the storage keys of the Workspace's Images ids, for the Workspace's erase, which queues
// their deletion (DeleteFilesArgs) and deletes their rows. An Instance with no storage has no file
// it could reach: it returns none, so the erase of a Workspace still finishes when the operator has
// unset the storage since its uploads.
func (m *Module) KeysOf(ctx context.Context, s *scoped.Scoped, ids []int64) ([]string, error) {
	if m.bucket == nil {
		return nil, nil
	}
	keys, err := s.Image().Query().Where(image.IDIn(ids...)).Select(image.FieldKey).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read image keys: %w", err)
	}
	return keys, nil
}

// DeleteKeys deletes the stored files under keys, deleteConcurrency at a time. A file already gone
// counts as deleted, so a job that failed part way deletes the rest on its retry. It deletes none
// on an Instance with no storage.
func (m *Module) DeleteKeys(ctx context.Context, keys []string) error {
	if m.bucket == nil {
		return nil
	}
	var g errgroup.Group
	g.SetLimit(deleteConcurrency)
	for _, key := range keys {
		g.Go(func() error {
			err := m.bucket.Delete(ctx, key)
			if err != nil && gcerrors.Code(err) != gcerrors.NotFound {
				return fmt.Errorf("delete image %s: %w", key, err)
			}
			return nil
		})
	}
	return g.Wait()
}

// newKey draws a key: 128 random bits in hex, then the extension. It returns no error:
// crypto/rand.Read never fails (the runtime aborts if the system source does).
func newKey(ext string) string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:]) + "." + ext
}
