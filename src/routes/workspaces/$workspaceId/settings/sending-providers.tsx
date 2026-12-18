import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../../../../generated/site/zod.gen.ts'
import { i18n } from '../../../../i18n.ts'
import { inboundSearch } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  validateSearch: inboundSearch.extend({
    sender: z.coerce.string().optional().catch(undefined),
    credentials: z.coerce.string().optional().catch(undefined),
    setup: zIntegrationChannel.optional().catch(undefined),
  }),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.title),
    ),
})
