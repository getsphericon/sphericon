import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleSignupItemPage } from '../../../console/signupItem.tsx'

export const Route = createLazyFileRoute('/console/_authed/sign-up-items_/$itemId')({
  component: ConsoleSignupItemPage,
})
