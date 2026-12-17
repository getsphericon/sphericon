import { createLazyFileRoute } from '@tanstack/react-router'

import { ProviderOAuthPage } from '../../pages/oauth/provider.tsx'

export const Route = createLazyFileRoute('/oauth/provider')({ component: ProviderOAuthPage })
