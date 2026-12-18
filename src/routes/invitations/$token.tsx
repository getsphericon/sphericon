import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../i18n.ts'
import { signinErrorParam } from '../../searchSchemas.ts'
import { pageHead } from '../../utils/pageHead.ts'

export const Route = createFileRoute('/invitations/$token')({
  validateSearch: z.object({
    // Why a provider sign-in did not accept the invitation (set by the server's callback).
    error: signinErrorParam,
  }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.acceptInvitation.title),
    ),
})
