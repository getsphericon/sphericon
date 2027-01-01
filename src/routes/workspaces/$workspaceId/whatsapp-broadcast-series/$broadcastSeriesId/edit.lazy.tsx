import { createLazyFileRoute } from '@tanstack/react-router'

import { WhatsAppSeriesEditPage } from '../../../../../pages/broadcasts/whatsapp/editSeries.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/whatsapp-broadcast-series/$broadcastSeriesId/edit',
)({ component: WhatsAppSeriesEditPage })
