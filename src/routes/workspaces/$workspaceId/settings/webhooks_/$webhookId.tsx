import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { WebhookAttemptOutcome as zWebhookAttemptOutcome } from '../../../../../generated/site-orval/forms.ts'
import {
  getSiteWebhookAttemptsListQueryOptions,
  getSiteWebhooksGetQueryOptions,
} from '../../../../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { i18n } from '../../../../../i18n.ts'
import { pageParam, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { webhookAttemptsListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/webhooks_/$webhookId')({
  // The endpoint's attempts: their page and the outcome picked.
  validateSearch: z.object({
    page: pageParam,
    outcome: zWebhookAttemptOutcome.optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  loader: async ({ context: { queryClient }, params: { workspaceId, webhookId }, deps }) => {
    await Promise.all([
      preload(queryClient, getSiteWebhooksGetQueryOptions(workspaceId, webhookId)),
      preload(
        queryClient,
        getSiteWebhookAttemptsListQueryOptions(
          workspaceId,
          webhookId,
          webhookAttemptsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.webhooks.recentDeliveries),
    ),
})
