import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { siteConnectionsCatalogOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../../utils/preload.ts'

// `account` is the account of this Provider a sender is being added to: the address says so, so a
// reload keeps the step (ADR 0299).
export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId',
)({
  validateSearch: z.object({
    account: z.coerce.string().optional().catch(undefined),
  }),
  loader: async ({ context: { queryClient }, params: { workspaceId } }) =>
    preload(queryClient, siteConnectionsCatalogOptions({ path: { workspaceId } })),
})
