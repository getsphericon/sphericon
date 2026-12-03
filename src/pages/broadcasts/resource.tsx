import { Group } from '@mantine/core'
import { useState } from 'react'

import { PageHeader } from '../../components/PageHeader.tsx'
import { siteBroadcastsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteBroadcastsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import { defineEditPage } from '../../resources/defineResource.tsx'
import { withRevision } from '../../resources/resourceEditor.ts'
import { useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { BroadcastChecklistContext } from './broadcastChecklist.ts'
import type { SendMode } from './broadcastChecklist.ts'
import { broadcastOperations, broadcastSchema, scheduleSchema } from './broadcastEditor.ts'
import { BroadcastForm } from './BroadcastForm.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { DeliveryBlock } from './DeliveryBlock.tsx'

// A Broadcast is created by a form of its own (CreateBroadcastModal) and edited here as `/site`
// reads it (ADR 0203).
const BroadcastEditor = defineEditPage({
  schema: broadcastSchema,
  Form: BroadcastForm,
  getOptions: siteBroadcastsGetOptions,
  update: withRevision(siteBroadcastsUpdate),
  operations: broadcastOperations,
  editRoute: broadcastsEditRoute,
  idParam: 'broadcastId',
  texts: (t) => ({
    editTitle: t(($) => $.broadcasts.editTitle),
    updated: t(($) => $.notifications.broadcastUpdated),
    loadErrorTitle: t(($) => $.alerts.broadcastLoadErrorTitle),
    saveErrorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
  }),
  readOnlyTarget: (loaded, { workspaceId, id }) =>
    loaded.archivedAt
      ? { to: broadcastsReportRoute.to, params: { workspaceId, broadcastId: id } }
      : undefined,
})

// The header names the Broadcast and what it is (docs/standards/ui.md, "Page header"); its status is
// in the line under it, as on its report.
function BroadcastEditHeader({ resource: broadcast }: { resource: SiteBroadcastResource }) {
  const kind = useBroadcastKind(broadcast.channel)
  return (
    <>
      <PageHeader title={broadcast.name} kind={kind} />
      <Group gap="lg">
        <BroadcastStatusBadge status={broadcast.status} />
      </Group>
    </>
  )
}

export function BroadcastEditPage() {
  const [open, setOpen] = useState<string | null>(null)
  const [mode, setMode] = useState<SendMode>('now')
  const schedule = useSchemaForm(scheduleSchema, { scheduledAt: '' })
  const [refused, setRefused] = useState(0)
  const refuse = () => setRefused((count) => count + 1)
  return (
    <BroadcastChecklistContext value={{ open, setOpen, mode, setMode, schedule, refused, refuse }}>
      <BroadcastEditor header={BroadcastEditHeader}>
        {(broadcast, editor) => <DeliveryBlock broadcast={broadcast} editor={editor} />}
      </BroadcastEditor>
    </BroadcastChecklistContext>
  )
}
