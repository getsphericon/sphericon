// PROTOTYPE (throwaway): an account of a sending Provider, its page (show).
import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { prototypeVariant } from '../../../sending-providers.tsx'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId',
)({
  validateSearch: z.object({ variant: prototypeVariant }),
  search: { middlewares: [stripSearchParams({ variant: 'A' })] },
})
