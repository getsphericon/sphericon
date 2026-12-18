import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

declare module '@tanstack/react-router' {
  interface HistoryState {
    signUpEmail?: string
  }
}

export const Route = createFileRoute('/sign-up/')({
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.signUp.title),
    ),
})
