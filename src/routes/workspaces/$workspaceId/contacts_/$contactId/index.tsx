import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteContactConsentsGetQueryOptions } from '../../../../../generated/site-orval/site-consent/site-consent.ts'
import {
  getSiteContactEnrollmentsListQueryOptions,
  getSiteContactSegmentsListQueryOptions,
} from '../../../../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../../../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { i18n } from '../../../../../i18n.ts'
import { pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { contactEnrollmentsListParams } from '../../../../../utils/listParams.ts'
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
  // The page of the Contact's Automations.
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The Channel states, the names of the custom fields, the Segments and the Automations; a failure
  // is left to the page, which shows it in its place.
  loader: async ({ context: { queryClient }, params: { workspaceId, contactId }, deps }) => {
    await Promise.all([
      preload(queryClient, getSiteContactConsentsGetQueryOptions(workspaceId, contactId)),
      preload(queryClient, getSiteCustomFieldsListQueryOptions(workspaceId)),
      preload(queryClient, getSiteContactSegmentsListQueryOptions(workspaceId, contactId)),
      preload(
        queryClient,
        getSiteContactEnrollmentsListQueryOptions(
          workspaceId,
          contactId,
          contactEnrollmentsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.contact),
    ),
})
