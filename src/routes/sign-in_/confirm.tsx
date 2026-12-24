import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

// Where a provider sign-in waits for the link mailed to the address (ADR 0048), and where that link
// lands.
export const Route = createFileRoute('/sign-in_/confirm')({
  staticData: { providesMain: true },
  // The signed token of the mailed link; none on the screen the provider's callback redirects to.
  validateSearch: z.object({ token: z.string().optional().catch(undefined) }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.signinConfirm.title),
    ),
})
