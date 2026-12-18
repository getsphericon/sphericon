import { createFileRoute } from '@tanstack/react-router'

import { siteOnsiteFormsGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit')({
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      siteOnsiteFormsGetOptions({
        path: { workspaceId: params.workspaceId, id: params.onsiteFormId },
      }),
    )
  },
})
