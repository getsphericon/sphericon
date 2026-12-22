import "@typespec/http";

using TypeSpec.Http;

namespace Sphericon;

// Its own file so that a surface with no archivable list takes the page templates without it.

/** Filter of a list of archivable resources */
model ArchivedFilter {
  /** true lists the archived resources instead of the kept ones; the default hides them */
  @query archived?: boolean;
}
