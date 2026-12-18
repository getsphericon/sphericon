import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

declare module '@tanstack/react-router' {
  interface HistoryState {
    // Bound to this login attempt and kept across refresh of its history entry.
    loginVerification?: {
      email: string
      redirect?: string | undefined
    }
  }
}

export const Route = createFileRoute('/sign-up/check-email')({
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.signUp.checkEmailTitle),
    ),
})
