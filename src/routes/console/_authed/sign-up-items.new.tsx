import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'

export const Route = createFileRoute('/console/_authed/sign-up-items/new')({
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.console.signupItems.add.title),
    ),
})
