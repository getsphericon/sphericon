import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zSiteTransactionalEmailStatus } from '../../../../generated/site/zod.gen.ts'
import { pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/transactional-emails/')({
  validateSearch: pagedSearch.extend({
    destination: z.coerce.string().optional().catch(undefined),
    status: zSiteTransactionalEmailStatus.optional().catch(undefined),
  }),
})
