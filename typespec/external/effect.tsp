import "../lib/main.tsp";

namespace Sphericon;

/** What an operation does (ADR 0182). It is the MCP hints' source, not the HTTP status: `create` is
 * an operation that only adds (a Tag applied, an Event recorded), and only one that makes a resource
 * with its own address answers `201` with `Location` (ADR 0222). */
enum Effect {
  read,
  create,
  change,
  remove,
  send,
}

/** Declare what the operation does as `x-effect`. */
extern dec effect(target: Reflection.Operation, value: valueof Effect);
