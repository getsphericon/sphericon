import { createLazyFileRoute } from '@tanstack/react-router'

import { SigninConfirmPage } from '../../pages/auth/signin-confirm.tsx'

export const Route = createLazyFileRoute('/sign-in_/confirm')({ component: SigninConfirmPage })
