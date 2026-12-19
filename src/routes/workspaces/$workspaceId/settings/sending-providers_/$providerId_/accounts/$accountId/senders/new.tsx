// PROTOTYPE (throwaway): adding a sender to an account, a modal over the account's page.
import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { prototypeVariant } from '../../../../../sending-providers.tsx'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new',
)({
  validateSearch: z.object({ variant: prototypeVariant }),
  search: { middlewares: [stripSearchParams({ variant: 'A' })] },
})
