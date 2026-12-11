// What the config kinds of an Integration share (ADR 0234): a provider is several kinds, and each
// family is asked here, once, whether it is a form's values or a read's config.

interface Kinded {
  kind: string
}

const SES_KINDS = ['ses', 'sesCompatible'] as const
const TWILIO_KINDS = ['twilioApiKey', 'twilioAuthToken'] as const

export type TwilioKind = (typeof TWILIO_KINDS)[number]

// An SES config: Amazon SES or an SES-compatible service.
export function isSesKind(kind: string): kind is (typeof SES_KINDS)[number] {
  return SES_KINDS.some((k) => k === kind)
}

export function isSes<T extends Kinded>(
  config: T,
): config is Extract<T, { kind: (typeof SES_KINDS)[number] }> {
  return isSesKind(config.kind)
}

// A Twilio config: it sends with an API key or with the account's Auth Token.
export function isTwilioKind(kind: string): kind is TwilioKind {
  return TWILIO_KINDS.some((k) => k === kind)
}

export function isTwilio<T extends Kinded>(config: T): config is Extract<T, { kind: TwilioKind }> {
  return isTwilioKind(config.kind)
}
