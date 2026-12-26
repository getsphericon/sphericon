using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The type of an Image's file, read from its bytes. Open: a client accepts a value it does not know. */
enum ImageType {
  png,
  jpeg,
  gif,
}

const ExampleImage: ImageResource = #{
  id: "6101",
  url: "https://links.example.com/media/4409e46050e88edd07ed96e789489bc3.png",
  type: ImageType.png,
  size: 48213,
  createdAt: "2026-03-14T09:30:00Z",
};

/**
 * A picture in the Workspace's image library and the permanent public address it is served at. An email
 * shows it by that address.
 */
@example(ExampleImage)
@resource("images")
@segment("images")
model ImageResource {
  /** Unique identifier */
  @key("imageId")
  id: EntityId;

  /** The public address the picture is served at, chosen at upload and never changed */
  url: string;

  /** The type of the file */
  type: ImageType;

  /** The file's size in bytes */
  size: int64;

  /** Upload timestamp */
  createdAt: Timestamp;
}

/** A page of the Workspace's Images, newest first, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ExampleImage], totalItems: 1, totalPages: 1 })
model ImagePage is NumberedPage<ImageResource>;

/**
 * The Workspace's image library (ADR 0078), the one the console shows. Reading needs the
 * `templates:read` scope and an upload `templates:write`: a picture is part of an email's content.
 */
@tag("Images")
interface Images {
  /** List the Workspace's Images, newest first: the pictures its Members and its API tokens uploaded */
  @summary("List Images")
  @listsResource(ImageResource)
  @list
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.templatesRead])
  list(...ResourceCollectionParameters<ImageResource>, ...NumberedQuery):
    | RateLimited<ImagePage>
    | ApiProblem;

  /** Read one Image. An Image of another Workspace answers 404. */
  @summary("Read an Image")
  @readsResource(ImageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.templatesRead])
  get(...ResourceParameters<ImageResource>):
    | RateLimited<ImageResource>
    | ApiProblem;

  /**
   * Upload a picture: the file's bytes as the body, stored as they are. Send them as
   * `application/octet-stream`, whatever the picture's type: another content type is refused (415). The
   * type is read from the bytes: a PNG, a JPEG or a GIF (an animated one included); anything else, an
   * SVG or a WebP among them, is refused (400). A file larger than the Instance's image limit, 5 MiB
   * unless its operator set another, is refused (413). An Instance with no storage for uploads answers
   * 409 with the code `image_storage_not_configured`. The address in the answer is public and permanent:
   * whoever has it sees the picture.
   */
  @summary("Upload an Image")
  @createsResource(ImageResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.templatesWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<ImageResource>,
    @header contentType: "application/octet-stream",
    @body body: bytes,
  ): Created<ImageResource> | ApiProblem;
}
