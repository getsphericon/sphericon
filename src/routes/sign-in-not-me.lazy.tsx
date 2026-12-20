import { createLazyFileRoute } from '@tanstack/react-router'

import { SigninNotMePage } from '../pages/auth/signin-not-me.tsx'

export const Route = createLazyFileRoute('/sign-in-not-me')({
  component: SigninNotMePage,
})
