import { createFileRoute, notFound } from '@tanstack/react-router'

import { getSiteConnectionsCatalogQueryOptions } from '../../../../../../generated/site-orval/site-connections/site-connections.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/guides/$providerId',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, providerId } }) => {
    const options = getSiteConnectionsCatalogQueryOptions(workspaceId)
    await preload(queryClient, options)
    const catalog = queryClient.getQueryData(options.queryKey)
    const guide = catalog?.find(
      (entry) => entry.providerId === providerId && entry.setup === 'guideOnly',
    )
    if (catalog && !guide) {
      throw notFound()
    }
    return guide?.displayName
  },
  head: (context) =>
    workspacePageHead(
      context,
      context.loaderData ?? i18n.t(($) => $.settings.dataSources.workflows),
    ),
})
