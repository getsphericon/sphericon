namespace Sphericon;

/**
 * The revision a console write may name (ADR 0205). Omitted, the server compares none and the last
 * write wins; named, a write made on a revision the resource has moved past is a 409 with code
 * `revision_changed`, and nothing is written (ADR 0119).
 */
model SiteRevisionInput {
  /** The resource's `revision` the write was made on: the one it was read with. Omitted, the write is made on whatever the resource holds */
  revision?: Revision;
}
