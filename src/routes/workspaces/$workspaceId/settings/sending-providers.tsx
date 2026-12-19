import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../../../../generated/site/zod.gen.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

// PROTOTYPE: the throwaway layouts of pages/workspace/settings/sendingProvidersPrototype, kept in the
// search of every route of the prototype.
export const prototypeVariant = z.enum(['current', 'A']).default('A').catch('A')

export const Route = createFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  validateSearch: z.object({
    setup: zIntegrationChannel.optional().catch(undefined),
    variant: prototypeVariant,
  }),
  search: { middlewares: [stripSearchParams({ variant: 'A' })] },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.title),
    ),
})
