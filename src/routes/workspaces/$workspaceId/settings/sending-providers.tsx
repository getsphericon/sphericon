import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { IntegrationChannel as zIntegrationChannel } from '../../../../generated/site-orval/forms.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  validateSearch: z.object({
    setup: zIntegrationChannel.optional().catch(undefined),
  }),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.title),
    ),
})
