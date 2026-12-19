// PROTOTYPE (throwaway): adding an account to a sending Provider, a page of its own.
import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { prototypeVariant } from '../../../sending-providers.tsx'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new',
)({
  validateSearch: z.object({ variant: prototypeVariant }),
  search: { middlewares: [stripSearchParams({ variant: 'A' })] },
})
