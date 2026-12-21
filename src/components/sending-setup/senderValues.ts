import type * as z from 'zod'

import type {
  FirstSenderInput as zFirstSenderInput,
  SiteCreateIntegrationInput as zSiteCreateIntegrationInput,
} from '../../generated/site-orval/forms.ts'

// The new sender as a form holds it.
export type SenderValues = z.input<typeof zSiteCreateIntegrationInput>
export type FirstSenderValues = z.input<typeof zFirstSenderInput>
