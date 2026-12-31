import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  ChannelState as zChannelState,
  ChannelStateChannel as zChannelStateChannel,
} from '../../../../../generated/site-orval/forms.ts'
import { getSiteAdAudiencesListQueryOptions } from '../../../../../generated/site-orval/site-ad-audiences/site-ad-audiences.ts'
import {
  getSiteSegmentContactsListQueryOptions,
  getSiteSegmentsGetQueryOptions,
  getSiteSegmentVersionsListQueryOptions,
} from '../../../../../generated/site-orval/site-segments/site-segments.ts'
import { i18n } from '../../../../../i18n.ts'
import {
  listTextSearch,
  PAGED_DEFAULTS,
  pageParam,
  pagedSearch,
} from '../../../../../searchSchemas.ts'
import {
  segmentContactsListParams,
  segmentVersionsListParams,
} from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

// The tab the page shows, in the route's search so that a reload or a shared link opens the same tab.
export const TABS = ['overview', 'contacts', 'uses', 'versions', 'ads'] as const
const tabParam = z.enum(TABS).default('overview').catch('overview')

export const Route = createFileRoute('/workspaces/$workspaceId/segments/$segmentId/')({
  // The tab, the Contacts' text search, filter and page, and the versions' page, a key of its own so that
  // each tab keeps its page.
  validateSearch: listTextSearch.extend(pagedSearch.shape).extend({
    tab: tabParam,
    // The Contacts tab's filter by Channel state, as the Contacts list's: a Broadcast's review links
    // to those it leaves out.
    channel: zChannelStateChannel.optional().catch(undefined),
    channelState: z.array(zChannelState).optional().catch(undefined),
    versionsPage: pageParam,
  }),
  search: {
    middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, versionsPage: 1, tab: 'overview' })],
  },
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loaderDeps: ({ search }) => search,
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteSegmentsGetQueryOptions(params.workspaceId, params.segmentId),
      ),
      deps.tab === 'contacts' &&
        preload(
          context.queryClient,
          getSiteSegmentContactsListQueryOptions(
            params.workspaceId,
            params.segmentId,
            segmentContactsListParams(deps),
          ),
        ),
      deps.tab === 'ads' &&
        preload(
          context.queryClient,
          getSiteAdAudiencesListQueryOptions(params.workspaceId, params.segmentId),
        ),
      deps.tab === 'versions' &&
        preload(
          context.queryClient,
          getSiteSegmentVersionsListQueryOptions(
            params.workspaceId,
            params.segmentId,
            segmentVersionsListParams(deps.versionsPage),
          ),
        ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.segment),
    ),
})
