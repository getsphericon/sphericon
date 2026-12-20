import { createLazyFileRoute } from '@tanstack/react-router'

import { SecondFactorPage } from '../../pages/auth/second-factor.tsx'

export const Route = createLazyFileRoute('/sign-in_/second-factor')({ component: SecondFactorPage })
