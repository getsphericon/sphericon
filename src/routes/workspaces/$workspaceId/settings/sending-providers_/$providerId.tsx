// PROTOTYPE (throwaway): the page of one sending Provider, its accounts in a table.
import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { prototypeVariant } from '../sending-providers.tsx'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId',
)({
  validateSearch: z.object({ variant: prototypeVariant }),
  search: { middlewares: [stripSearchParams({ variant: 'A' })] },
})
