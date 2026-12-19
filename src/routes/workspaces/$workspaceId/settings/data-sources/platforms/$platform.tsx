import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zEntityId } from '../../../../../../generated/site/zod.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/platforms/$platform',
)({
  validateSearch: z.object({ inputId: zEntityId.optional(), connectionId: zEntityId.optional() }),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.eventSources.pageTitle),
    ),
})
