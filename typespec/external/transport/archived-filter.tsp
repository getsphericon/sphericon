import "@typespec/http";

using TypeSpec.Http;

namespace Sphericon;

// Its own file so that a surface with no page-numbered list (the external API, ADR 0222) takes the
// filter alongside the External cursor pagination templates.

/** Filter of a list of archivable resources */
model ArchivedFilter {
  /** true lists the archived resources instead of the kept ones; the default hides them */
  @query archived?: boolean;
}
