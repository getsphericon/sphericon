import { z } from 'zod'

import {
  ChannelStateChannel as zChannelStateChannel,
  MessageDeliveryState as zMessageDeliveryState,
  MessageKind as zMessageKind,
  SiteSigninError as zSiteSigninError,
} from './generated/site-orval/forms.ts'

// The token of a mailed link the page sends on. An absent or unreadable one stays out of the URL;
// the page sends it as empty, which the server refuses as it does a spent link.
export const tokenParam = z.string().optional().catch(undefined)

// Why a sign-in or a link with a provider did not succeed, set by the server's callback; a value
// the contract does not name is dropped.
export const signinErrorParam = zSiteSigninError.optional().catch(undefined)

// The page of a paged list (PagedTable), so a page is linkable and Back returns to it. Anything
// unreadable is the first page.
export const pageParam = z.coerce.number().int().min(1).default(1).catch(1)

// The search of a paged list page.
export const pagedSearch = z.object({ page: pageParam })

// A route's search params at their defaults are left out of its URLs: the route strips them from
// every link and navigation (`search: { middlewares: [stripSearchParams(DEFAULTS)] }`), so a page
// opened plainly keeps a bare URL.
export const PAGED_DEFAULTS = { page: 1 }

export const listTextSearch = z.object({ search: z.coerce.string().optional().catch(undefined) })

// The filter of a grid's DataGrid.ToggleFilter chip, which sets its column's filter to true and
// clears it: absent is the list without it, and anything but true is dropped, so the grid never
// holds a filter its chip does not show.
export const toggleFilterParam = z.literal(true).optional().catch(undefined)

// An instant a list's date filter holds (`createdAfter`), as the list's query takes it; anything
// else is dropped.
export const instantParam = z.iso.datetime().optional().catch(undefined)

// The page and the filters of a list of messages: the Messages page's and a Contact's.
export const messagesSearch = pagedSearch.extend({
  kind: z.array(zMessageKind).optional().catch(undefined),
  channel: z.array(zChannelStateChannel).optional().catch(undefined),
  deliveryState: z.array(zMessageDeliveryState).optional().catch(undefined),
  createdAfter: instantParam,
  createdBefore: instantParam,
})

// The search of a list of archivable resources: `archived` is the filter of its hidden column
// `archived`, whose chip lists the archived rows instead of the kept ones.
export const archivableSearch = pagedSearch.extend({ archived: toggleFilterParam })

// The search of a move to another page of a paged list.
export const withPage =
  (next: number) =>
  <TSearch extends object>(prev: TSearch) => ({ ...prev, page: next })
