import "./main.tsp";

namespace Sphericon;

/** What an operation does (ADR 0182). */
enum Effect {
  read,
  create,
  change,
  remove,
  send,
}

/** Declare what the operation does as `x-effect`. */
extern dec effect(target: Reflection.Operation, value: valueof Effect);
