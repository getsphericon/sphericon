import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../i18n.ts'
import { tokenParam } from '../../searchSchemas.ts'
import { pageHead } from '../../utils/pageHead.ts'
import { zReturnPath } from '../../utils/returnPath.ts'

// The screen a Sign-in provider's sign-up lands on while the Instance asks Sign-up items (ADR
// 0062), set by the server's callback.
export const Route = createFileRoute('/sign-up/pending')({
  staticData: { providesMain: true },

  validateSearch: z.object({
    // The signed reference of the pending sign-up.
    token: tokenParam,
    // Where the provider sign-in began, to go on to once the sign-up is complete.
    redirect: zReturnPath,
  }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.signinPending.title),
    ),
})
