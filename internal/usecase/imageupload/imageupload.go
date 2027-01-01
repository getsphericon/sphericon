// Package imageupload is the use case that uploads a picture to a Workspace's image library (ADR
// 0078, ADR 0102): it chooses the base the Image's address is built on and stores the file through
// the images module, which keeps the address for good. The choice is a use case's because the
// Workspace's Tracking domain belongs to the sending context, above the content one the library
// sits in. The base is the operator's media origin (SPHERICON_MEDIA_URL) when set; otherwise the
// image route on the Workspace's serving Tracking domain, else on the Instance's link origin
// (SPHERICON_LINK_URL): the choice the open pixel makes.
package imageupload

import (
	"context"
	"io"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// UseCase uploads pictures. Every call receives the Workspace-scoped client (ADR 0017) built by the
// entry point.
type UseCase struct {
	images   *images.Module
	tracking *trackingdomains.Module
	links    origin.Origin
	media    origin.Origin
}

// New builds the use case over the image library, the Tracking domains whose serving host an
// address is built on, the Instance's link origin and the operator's media origin (empty for
// none).
func New(library *images.Module, tracking *trackingdomains.Module, links, media origin.Origin) *UseCase {
	return &UseCase{images: library, tracking: tracking, links: links, media: media}
}

// Input is an uploaded file and the Membership of the Member who uploads it, nil for an API token.
type Input struct {
	File         io.Reader
	MembershipID *int64
}

// Upload stores the file as a new Image of the Workspace, served at an address on the base the use
// case chooses (images.Module.Upload, whose refusals it returns).
func (u *UseCase) Upload(ctx context.Context, s *scoped.Scoped, in Input) (*ent.Image, error) {
	base, err := u.base(ctx, s)
	if err != nil {
		return nil, err
	}
	return u.images.Upload(ctx, s, images.UploadInput{File: in.File, MembershipID: in.MembershipID, Base: base})
}

// base is the media origin when set; otherwise the image route on the Workspace's serving Tracking
// domain, else on the Instance's link origin.
func (u *UseCase) base(ctx context.Context, s *scoped.Scoped) (images.Base, error) {
	if u.media != "" {
		return images.AtRoot(u.media), nil
	}
	host, err := u.tracking.ServingHost(ctx, s)
	if err != nil {
		return images.Base{}, err
	}
	if host == "" {
		return images.OnRoute(u.links), nil
	}
	return images.OnRoute(origin.HTTPS(host)), nil
}
