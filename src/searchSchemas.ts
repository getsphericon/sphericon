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

// The search of a list with an archived view (ArchiveViewControl): the archived rows are shown
// while `archived` is set.
export const archivableSearch = pagedSearch.extend({
  archived: z.boolean().default(false).catch(false),
})

export const ARCHIVABLE_DEFAULTS = { ...PAGED_DEFAULTS, archived: false }

// The search of a move to another page of a paged list.
export const withPage =
  (next: number) =>
  <TSearch extends object>(prev: TSearch) => ({ ...prev, page: next })
