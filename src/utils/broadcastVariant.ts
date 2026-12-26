// The Variant a Broadcast's page reads: a Broadcast holds one for now (ADR 0152), and every reader
// takes it through here, so the Split test changes one place.
export function variantOf<V>(broadcast: { variants: readonly V[] }): V {
  const [variant] = broadcast.variants
  if (variant === undefined) {
    throw new Error('a Broadcast has at least one Variant')
  }
  return variant
}
