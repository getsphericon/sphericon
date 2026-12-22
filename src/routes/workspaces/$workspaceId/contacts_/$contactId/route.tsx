import { createFileRoute } from '@tanstack/react-router'

import { getSiteContactsGetQueryOptions } from '../../../../../generated/site-orval/site-contacts/site-contacts.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts_/$contactId')({
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      getSiteContactsGetQueryOptions(params.workspaceId, params.contactId),
    )
  },
})
