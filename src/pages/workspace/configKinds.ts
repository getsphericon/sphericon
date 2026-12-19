// What the config kinds of an Integration share (ADR 0234): a provider is several kinds, and each
// family is asked here, once, whether it is a form's values or a read's config.

interface Kinded {
  kind: string
}

const SES_KINDS = ['ses', 'sesCompatible'] as const

// An SES config: Amazon SES or an SES-compatible service.
export function isSes<T extends Kinded>(
  config: T,
): config is Extract<T, { kind: (typeof SES_KINDS)[number] }> {
  return SES_KINDS.some((kind) => kind === config.kind)
}
