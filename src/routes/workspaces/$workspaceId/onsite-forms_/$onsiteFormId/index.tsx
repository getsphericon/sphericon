import { createFileRoute } from '@tanstack/react-router'

import {
  getSiteOnsiteFormReportsGetQueryOptions,
  getSiteOnsiteFormsGetQueryOptions,
} from '../../../../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/')({
  loader: async ({ context, params }) => {
    // The page's report, started beside the form and not waited for: it has its own skeleton.
    void preload(
      context.queryClient,
      getSiteOnsiteFormReportsGetQueryOptions(params.workspaceId, params.onsiteFormId),
    )
    await preload(
      context.queryClient,
      getSiteOnsiteFormsGetQueryOptions(params.workspaceId, params.onsiteFormId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.onsiteForms.resourceName),
    ),
})
