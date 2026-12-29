import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  ChannelState as zChannelState,
  ChannelStateChannel as zChannelStateChannel,
  CountryCode as zCountryCode,
  SiteContactsSort as zSiteContactsSort,
  SortDirection as zSortDirection,
} from '../../../generated/site-orval/forms.ts'
import { SiteContactsSort } from '../../../generated/site-orval/models.ts'
import { getSiteContactsListQueryOptions } from '../../../generated/site-orval/site-contacts/site-contacts.ts'
import { i18n } from '../../../i18n.ts'
import { instantParam, listTextSearch, pageParam, PAGED_DEFAULTS } from '../../../searchSchemas.ts'
import { contactsListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts')({
  // The list's grid state: its text search and each column's filter under the column's id, the
  // query of the list as it is, so a filtered list is linkable (the Tags page links to a Tag's
  // contacts). Coerced because the router parses an all-digit value back to a number. Absent, the
  // order is the newest first.
  validateSearch: z.object({
    ...listTextSearch.shape,
    tags: z.array(z.coerce.string()).optional().catch(undefined),
    country: z.array(zCountryCode).optional().catch(undefined),
    channel: zChannelStateChannel.optional().catch(undefined),
    channelState: z.array(zChannelState).optional().catch(undefined),
    leftTopic: z.array(z.coerce.string()).optional().catch(undefined),
    createdAfter: instantParam,
    updatedAfter: instantParam,
    sort: zSiteContactsSort.default(SiteContactsSort.createdAt).catch(SiteContactsSort.createdAt),
    direction: zSortDirection.optional().catch(undefined),
    page: pageParam,
  }),
  search: {
    middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, sort: SiteContactsSort.createdAt })],
  },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteContactsListQueryOptions(params.workspaceId, contactsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.contacts),
    ),
})
