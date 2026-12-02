import { createFileRoute, notFound } from '@tanstack/react-router'

import { zBroadcastChannel } from '../../../../../generated/site/zod.gen.ts'

// A new Broadcast of one Channel (ADR 0080). The Channel is in the path: Back returns to the
// choice of Channel, and a link can lead straight to one Channel's form.
export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/new_/$channel')({
  params: {
    parse: ({ channel }) => {
      const parsed = zBroadcastChannel.safeParse(channel)
      if (!parsed.success) {
        throw notFound()
      }
      return { channel: parsed.data }
    },
    stringify: ({ channel }) => ({ channel }),
  },
})
