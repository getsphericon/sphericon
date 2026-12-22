import { createFileRoute, notFound } from '@tanstack/react-router'

import { IntegrationChannel as zIntegrationChannel } from '../../../../../generated/site-orval/forms.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers/new_/$channel',
)({
  beforeLoad: ({ params }) => {
    if (!zIntegrationChannel.safeParse(params.channel).success) {
      throw notFound()
    }
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.addProvider),
    ),
})
