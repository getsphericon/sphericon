import { ContactImportConsentChannel as zContactImportConsentChannel } from '../../generated/site-orval/forms.ts'

// The columns of a CSV import that bring the old platform's refusals and the consent a Workspace
// collected, each with the time it occurred (ADR 0138): their kinds, as the value of a column's
// type control.
export const refusal = 'refusal'
export const consent = 'consent'
export const engagementTracking = 'engagementTracking'
export const time = 'time'

// The column that says whether each row's email address is verified (ADR 0428): no fact a time
// column may time.
export const emailVerified = 'emailVerified'

// Whether a column of kind states a fact a time column may time.
export function timesFacts(kind: string): boolean {
  return kind === refusal || kind === consent || kind === engagementTracking
}

// The Channels a consent or tracking column may be on: email and sms, not Telegram, which has
// neither (a Binding is its opt-in).
export const consentChannels = zContactImportConsentChannel.options
