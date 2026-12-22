import { createFileRoute } from '@tanstack/react-router'

import { getSiteBrandKitGetQueryOptions } from '../../../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms/new')({
  // What the form reads, loaded before the dialog opens: a dialog that loads its fields after it
  // opens loses the focus of its first one.
  loader: async ({ context, params }) => {
    await preload(context.queryClient, getSiteBrandKitGetQueryOptions(params.workspaceId))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.onsiteForms.create),
    ),
})
