// Package imageupload is the use case that uploads a picture to a Workspace's image library (ADR
// 0078, ADR 0102): it chooses the origin the Image's address is built on and stores the file through
// the images module, which keeps the address for good. The choice is a use case's because the
// Workspace's own picture hosts belong to the sending context, above the content one the library
// sits in; today it is the Instance's own origin (SPHERICON_APP_URL).
package imageupload

import (
	"context"
	"io"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// UseCase uploads pictures. Every call receives the Workspace-scoped client (ADR 0017) built by the
// entry point.
type UseCase struct {
	images *images.Module
	appURL origin.Origin
}

// New builds the use case over the image library and the Instance's public origin.
func New(library *images.Module, appURL origin.Origin) *UseCase {
	return &UseCase{images: library, appURL: appURL}
}

// Input is an uploaded file and the Membership of the Member who uploads it.
type Input struct {
	File         io.Reader
	MembershipID int64
}

// Upload stores the file as a new Image of the Workspace, served at an address on the origin the
// use case chooses (images.Module.Upload, whose refusals it returns).
func (u *UseCase) Upload(ctx context.Context, s *ent.Scoped, in Input) (*ent.Image, error) {
	return u.images.Upload(ctx, s, images.UploadInput{File: in.File, MembershipID: in.MembershipID, Base: u.appURL})
}
