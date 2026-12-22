import { createFileRoute } from '@tanstack/react-router'

import { getSiteOnsiteFormsGetQueryOptions } from '../../../../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit')({
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      getSiteOnsiteFormsGetQueryOptions(params.workspaceId, params.onsiteFormId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.onsiteForms.editDesign),
    ),
})
