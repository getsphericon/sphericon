import { createFileRoute } from '@tanstack/react-router'

import { getSiteBrandKitGetQueryOptions } from '../../../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { getSiteIntegrationsListQueryOptions } from '../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/new')({
  // What the form reads, loaded before the dialog opens: a dialog that loads its fields after it
  // opens loses the focus of its first one.
  loader: async ({ context, params }) => {
    await Promise.all([
      preload(context.queryClient, getSiteIntegrationsListQueryOptions(params.workspaceId)),
      preload(context.queryClient, getSiteBrandKitGetQueryOptions(params.workspaceId)),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.broadcasts.createTitle),
    ),
})
