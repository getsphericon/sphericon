import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../i18n.ts'
import { tokenParam } from '../searchSchemas.ts'
import { pageHead } from '../utils/pageHead.ts'

export const Route = createFileRoute('/preferences')({
  // A page a recipient reaches from a message.
  staticData: { recipient: true },
  validateSearch: z.object({ token: tokenParam }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.preferences.title),
    ),
})
