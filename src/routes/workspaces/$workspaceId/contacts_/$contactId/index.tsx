import { createFileRoute } from '@tanstack/react-router'

import { getSiteContactConsentsGetQueryOptions } from '../../../../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../../../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

declare module '@tanstack/react-router' {
  interface HistoryState {
    // The likely typo a Contact's create found (ADR 0238), carried to the page the create opens.
    // `email` is the address it was found in: of any other address there is nothing to ask.
    emailTypo?: { email: string; suggestion: string } | undefined
  }
}

export const Route = createFileRoute('/workspaces/$workspaceId/contacts_/$contactId/')({
  // The Channel states at the top of the page and the names of the custom fields; a failure is left to the page, which shows it there.
  loader: async ({ context, params }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteContactConsentsGetQueryOptions(params.workspaceId, params.contactId),
      ),
      preload(context.queryClient, getSiteCustomFieldsListQueryOptions(params.workspaceId)),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.contact),
    ),
})
