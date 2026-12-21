import { createFileRoute } from '@tanstack/react-router'

import { siteOnsiteFormsGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit')({
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      siteOnsiteFormsGetOptions({
        path: { workspaceId: params.workspaceId, onsiteFormId: params.onsiteFormId },
      }),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.onsiteForms.editDesign),
    ),
})
