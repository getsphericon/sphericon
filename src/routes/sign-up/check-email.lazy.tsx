import { createLazyFileRoute } from '@tanstack/react-router'

import { CheckEmailPage } from '../../pages/auth/check-email.tsx'

export const Route = createLazyFileRoute('/sign-up/check-email')({
  component: CheckEmailPage,
})
