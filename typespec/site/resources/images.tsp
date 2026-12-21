using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The type of an Image's file, read from its bytes */
enum ImageType {
  png,
  jpeg,
  gif,
}

/** An Image of the Workspace's image library (ADR 0078): a picture a Member uploaded and the
 * permanent public address it is served at. A message shows it by that address. */
model SiteImage {
  /** Unique identifier */
  id: EntityId;

  /** The public address the picture is served at, chosen at upload and never changed: it carries
   * no Workspace id and no file name */
  url: string;

  type: ImageType;

  /** The file's size in bytes */
  size: int64;

  /** Upload timestamp */
  createdAt: Timestamp;
}

@tag("Site Images")
namespace SiteImages {
  /**
   * Upload a picture to the Workspace's image library: the file's bytes as the body, stored as they
   * are. Its type is read from the bytes, whatever the request or the file name says: a PNG, a JPEG
   * or a GIF (an animated one included); anything else, an SVG or a WebP among them, is refused
   * (400). A file larger than the Instance's image limit is refused before it is stored (413). The
   * answer is 409 with code `image_storage_not_configured` when the Instance has no storage for
   * uploads. Every Member who may edit a message may upload.
   */
  @post
  @requiresPermissions(#[])
  @action("images")
  @autoRoute
  op upload(
    ...ResourceParameters<SiteWorkspaceResource>,
    @header contentType: "application/octet-stream",
    @body body: bytes,
  ): SiteImage | SiteErrorResponse;

  /** List the Workspace's image library, newest first: the pictures its Members uploaded, for a
   * message to reuse one by its address. Every Member who may edit a message may list it. */
  @get
  @requiresPermissions(#[])
  @action("images")
  @autoRoute
  op list(...ResourceParameters<SiteWorkspaceResource>, ...PageQuery):
    | Page<SiteImage>
    | SiteErrorResponse;
}
