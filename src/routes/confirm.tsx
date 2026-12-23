import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../i18n.ts'
import { tokenParam } from '../searchSchemas.ts'
import { pageHead } from '../utils/pageHead.ts'

export const Route = createFileRoute('/confirm')({
  // The GET /e/confirm/{token} endpoint redirects here (ADR 0013, GET records nothing) with the
  // link's token, an expired link's too; a token that is no link of ours arrives as none.
  validateSearch: z.object({ token: tokenParam }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.confirmSubscription.title),
    ),
})
