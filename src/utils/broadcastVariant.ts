// The first Variant of a Broadcast (ADR 0152): the one a place with room for one message shows,
// and the one a Test send and a sender check read.
export function variantOf<V>(broadcast: { variants: readonly V[] }): V {
  const [variant] = broadcast.variants
  if (variant === undefined) {
    throw new Error('a Broadcast has at least one Variant')
  }
  return variant
}

// How a Variant is called in the frontend: A, B, C, by its place.
export function variantLetter(index: number): string {
  return String.fromCodePoint(65 + index)
}
