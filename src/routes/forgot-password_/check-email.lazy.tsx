import { createLazyFileRoute } from '@tanstack/react-router'

import { ForgotPasswordCheckEmailPage } from '../../pages/auth/forgot-password-check-email.tsx'

export const Route = createLazyFileRoute('/forgot-password_/check-email')({
  component: ForgotPasswordCheckEmailPage,
})
