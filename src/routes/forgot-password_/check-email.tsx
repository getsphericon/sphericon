import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

export const Route = createFileRoute('/forgot-password_/check-email')({
  staticData: { providesMain: true },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.forgotPassword.successTitle),
    ),
})
