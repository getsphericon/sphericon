import { createFileRoute } from '@tanstack/react-router'

import {
  siteAutomationsGetOptions,
  siteBrandKitGetOptions,
} from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations/$automationId/edit')({
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await Promise.all([
      preload(
        context.queryClient,
        siteAutomationsGetOptions({
          path: { workspaceId: params.workspaceId, id: params.automationId },
        }),
      ),
      // The Brand kit's style is what a new email step is written in (ADR 0218).
      preload(
        context.queryClient,
        siteBrandKitGetOptions({ path: { workspaceId: params.workspaceId } }),
      ),
    ])
  },
})
