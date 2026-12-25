import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { EntityId as zEntityId } from '../../../../generated/site-orval/forms.ts'
import { getSiteBrandKitGetQueryOptions } from '../../../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { getSiteIntegrationsListQueryOptions } from '../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSegmentsGetQueryOptions } from '../../../../generated/site-orval/site-segments/site-segments.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/new')({
  // The audience the draft starts with, given by a Segment's page; none leaves it to the editor.
  validateSearch: z.object({ segmentId: zEntityId.optional().catch(undefined) }),
  loaderDeps: ({ search: { segmentId } }) => ({ segmentId }),
  // What the form reads, loaded before the dialog opens: a dialog that loads its fields after it
  // opens loses the focus of its first one.
  loader: async ({ context, params, deps: { segmentId } }) => {
    await Promise.all([
      preload(context.queryClient, getSiteIntegrationsListQueryOptions(params.workspaceId)),
      preload(context.queryClient, getSiteBrandKitGetQueryOptions(params.workspaceId)),
      segmentId !== undefined &&
        preload(context.queryClient, getSiteSegmentsGetQueryOptions(params.workspaceId, segmentId)),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.broadcasts.createTitle),
    ),
})
