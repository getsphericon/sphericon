import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { omit } from 'es-toolkit'
import { z } from 'zod'

import { zChannelState, zSendingSourceKind } from '../../../../generated/site/zod.gen.ts'
import { pageParam, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { contactsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/')({
  // The email search and the filters, so a filtered list is linkable (the Tags page links to a
  // Tag's contacts). Coerced because the router parses an all-digit value back to a number.
  validateSearch: z.object({
    email: z.coerce.string().optional().catch(undefined),
    tag: z.coerce.string().optional().catch(undefined),
    country: z.string().optional().catch(undefined),
    // The Channel states per Channel, any of which a Contact matches, and the Sending source an
    // email address opted out of with its Automation (ADR 0213).
    emailState: z.array(zChannelState).optional().catch(undefined),
    smsState: z.array(zChannelState).optional().catch(undefined),
    telegramState: z.array(zChannelState).optional().catch(undefined),
    emailOptedOutOf: zSendingSourceKind.optional().catch(undefined),
    emailOptedOutOfAutomationId: z.coerce.string().optional().catch(undefined),
    page: pageParam,
    importId: z.coerce.string().optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => omit(search, ['importId']),
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, contactsListQuery(params.workspaceId, deps))
  },
})
