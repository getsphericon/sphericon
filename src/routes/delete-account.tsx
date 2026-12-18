import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { requireUser } from '../currentUser.ts'
import { i18n } from '../i18n.ts'
import { tokenParam } from '../searchSchemas.ts'
import { pageHead } from '../utils/pageHead.ts'

// Where the mailed deletion link of a User with no password lands (User deletion, ADR 0050). It
// asks only for a signed-in User.
export const Route = createFileRoute('/delete-account')({
  validateSearch: z.object({ token: tokenParam }),
  beforeLoad: async ({ context, location }) => {
    await requireUser(context.queryClient, location.href)
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.deleteAccount),
    ),
})
