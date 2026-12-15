import { z } from 'zod'

import { zSiteSigninError } from './generated/site/zod.gen.ts'

// A search param that carries a link the server built: an absolute http(s) URL, anything else
// (a `javascript:` or `data:` URL, plain text) is dropped so a page never renders it as an href.
export const httpUrlParam = z
  .url({ protocol: /^https?$/ })
  .optional()
  .catch(undefined)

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

// The Integration whose inbound settings (its Inbound adapter) a Channel's page opens on, so a link can open
// them directly. Absent or unreadable: none. An id of digits reads back from a typed URL as a
// number, so the value is coerced to the string it names.
export const inboundSearch = z.object({ inbound: z.coerce.string().optional().catch(undefined) })

// The search of a list of archivable resources: `archived` is the filter of its hidden column
// `archived`, whose chip lists the archived rows instead of the kept ones.
export const archivableSearch = pagedSearch.extend({ archived: toggleFilterParam })

// The search of a move to another page of a paged list.
export const withPage =
  (next: number) =>
  <TSearch extends object>(prev: TSearch) => ({ ...prev, page: next })
