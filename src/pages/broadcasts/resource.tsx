import { useTranslation } from 'react-i18next'

import {
  siteBroadcastsCreateMutation,
  siteBroadcastsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteBroadcastsUpdate } from '../../generated/site/sdk.gen.ts'
import { defineResource } from '../../resources/defineResource.tsx'
import { withRevision } from '../../resources/resourceEditor.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as broadcastsCreateRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new_/$channel.tsx'
import { broadcastOperations, broadcastSchema } from './broadcastEditor.ts'
import { BroadcastForm } from './BroadcastForm.tsx'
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

// A new Broadcast of the Channel its path names; a page per Channel, keyed by it, so another
// Channel starts a blank form.
export function BroadcastCreatePage() {
  const { t } = useTranslation()
  const { channel } = broadcastsCreateRoute.useParams()
  return (
    <broadcastResource.CreatePage
      key={channel}
      title={t(($) => $.broadcasts.createTitles[channel])}
      initial={{ channel }}
    />
  )
}

export function BroadcastEditPage() {
  return (
    <broadcastResource.EditPage>
      {(broadcast, editor) => <DeliveryBlock broadcast={broadcast} editor={editor} />}
    </broadcastResource.EditPage>
  )
}
