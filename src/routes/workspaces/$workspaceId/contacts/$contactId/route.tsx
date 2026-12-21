import { createFileRoute } from '@tanstack/react-router'

import { siteContactsGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/$contactId')({
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      siteContactsGetOptions({
        path: { workspaceId: params.workspaceId, contactId: params.contactId },
      }),
    )
  },
})
