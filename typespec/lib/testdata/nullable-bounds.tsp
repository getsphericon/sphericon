// A property that may be null is emitted as an anyOf of its type and null, and the bounds written
// on the property sit on the outer schema, beside the anyOf, which ogen drops (ADR 0222). A bound
// on a value that may be null is declared on a named scalar or model, where it stays.
import "../main.tsp";

namespace Fixture;

@maxLength(32)
scalar Phone extends string;

@maxItems(3)
model Tags is string[];

model Input {
  // expect-next-line: sphericon/bound-on-nullable
  @maxLength(255) city?: string | null;

  // expect-next-line: sphericon/bound-on-nullable
  @minLength(1) @pattern("^[a-z]+$") code: string | null;

  // expect-next-line: sphericon/bound-on-nullable
  @minValue(0) @maxValue(10) score: int32 | null;

  // expect-next-line: sphericon/bound-on-nullable
  @maxItems(5) names: string[] | null;

  phone?: Phone | null;
  tags: Tags | null;
  @maxLength(255) name: string;
  @minValue(1) count?: int32;
}
