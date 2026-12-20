import type * as z from 'zod'

import type {
  zFirstSenderInput,
  zSiteCreateIntegrationInput,
} from '../../generated/site/zod.gen.ts'

// The new sender as a form holds it.
export type SenderValues = z.input<typeof zSiteCreateIntegrationInput>
export type FirstSenderValues = z.input<typeof zFirstSenderInput>
