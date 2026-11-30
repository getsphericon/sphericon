using TypeSpec.Http;

namespace Sphericon;

/** Case-insensitive text search over the identifying fields of a collection */
model SiteListSearch {
  /** Text contained in the name or identifying text of a record */
  @query search?: string;
}
