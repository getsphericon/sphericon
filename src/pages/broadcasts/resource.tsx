import { Group } from '@mantine/core'
import { useState } from 'react'

import { PageHeader } from '../../components/PageHeader.tsx'
import {
  siteBroadcastsCreateMutation,
  siteBroadcastsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteBroadcastsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import { defineResource } from '../../resources/defineResource.tsx'
import { withRevision } from '../../resources/resourceEditor.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { BroadcastChecklistContext } from './broadcastChecklist.ts'
import type { SendTime } from './broadcastChecklist.ts'
import { broadcastOperations, broadcastSchema } from './broadcastEditor.ts'
import { BroadcastForm } from './BroadcastForm.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { DeliveryBlock } from './DeliveryBlock.tsx'

const broadcastResource = defineResource({
  schema: broadcastSchema,
  Form: BroadcastForm,
  getOptions: siteBroadcastsGetOptions,
  createMutation: siteBroadcastsCreateMutation,
  update: withRevision(siteBroadcastsUpdate),
  operations: broadcastOperations,
  editRoute: broadcastsEditRoute,
  idParam: 'broadcastId',
  texts: (t) => ({
    createTitle: t(($) => $.broadcasts.createTitle),
    editTitle: t(($) => $.broadcasts.editTitle),
    created: t(($) => $.notifications.broadcastCreated),
    updated: t(($) => $.notifications.broadcastUpdated),
    loadErrorTitle: t(($) => $.alerts.broadcastLoadErrorTitle),
    saveErrorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
  }),
  editTarget: (created, { workspaceId }) => ({
    to: broadcastsEditRoute.to,
    params: { workspaceId, broadcastId: created.id },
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
  const [time, setTime] = useState<SendTime>({ mode: 'now', at: '' })
  const [timeMissing, setTimeMissing] = useState(false)
  const [audienceMissing, setAudienceMissing] = useState(false)
  const [refused, setRefused] = useState(0)
  const refuse = () => setRefused((count) => count + 1)
  return (
    <BroadcastChecklistContext
      value={{
        open,
        setOpen,
        time,
        setTime,
        timeMissing,
        setTimeMissing,
        audienceMissing,
        setAudienceMissing,
        refused,
        refuse,
      }}
    >
      <broadcastResource.EditPage header={BroadcastEditHeader}>
        {(broadcast, editor) => <DeliveryBlock broadcast={broadcast} editor={editor} />}
      </broadcastResource.EditPage>
    </BroadcastChecklistContext>
  )
}
