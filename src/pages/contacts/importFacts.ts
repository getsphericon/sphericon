import { ContactImportConsentChannel as zContactImportConsentChannel } from '../../generated/site-orval/forms.ts'
import type { ContactImportRefusalChannel } from '../../generated/site-orval/models.ts'

// The columns of a CSV import that bring the old platform's refusals and the consent a Workspace
// collected, each with the time it occurred (ADR 0138): their kinds, as the value of a column's
// type control.
export const refusal = 'refusal'
export const consent = 'consent'
export const engagementTracking = 'engagementTracking'
export const time = 'time'

// Whether a column of kind states a fact a time column may time.
export function timesFacts(kind: string): boolean {
  return kind === refusal || kind === consent || kind === engagementTracking
}

// The Channels a consent or tracking column may be on: email and sms, not Telegram, which has
// neither (a Binding is its opt-in).
export const consentChannels = zContactImportConsentChannel.options

// Whether an opt-out of broadcasts is kept on each Channel: on email and Telegram; on SMS a person
// stops everything.
export const keepsBroadcasts: Record<ContactImportRefusalChannel, boolean> = {
  email: true,
  sms: false,
  telegram: true,
}
