import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../i18n.ts'
import { pageHead } from '../utils/pageHead.ts'

export const Route = createFileRoute('/preferences')({
  validateSearch: z.object({ token: z.string().optional() }),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.preferences.title),
    ),
})
