import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSignupItemModal } from '../../../console/signupItems.tsx'

export const Route = createLazyFileRoute('/console/_authed/sign-up-items/new')({
  component: NewSignupItemModal,
})
