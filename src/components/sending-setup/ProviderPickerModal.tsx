import { Modal } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsCatalogOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../../generated/site/types.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { ProviderPicker } from './ProviderPicker.tsx'
import {
  CONNECTED_SENDER_CHANNEL,
  sendingProviderTile,
  unsupportedSenderChannel,
} from './providerSetup.ts'

// The dialog that only picks a Provider (ADR 0299): a choice opens the Provider's page, where the
// setup is made. Opened for one Channel it shows that Channel alone; `includeInbox` adds the Test
// inbox, which has a page of its own.
export function ProviderPickerModal({
  workspaceId,
  channel,
  includeInbox,
  onClose,
}: {
  workspaceId: string
  channel?: IntegrationChannel
  includeInbox?: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal opened size="xl" onClose={onClose} title={t(($) => $.settings.integrations.create)}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <Choices
          workspaceId={workspaceId}
          channels={channel ? [channel] : zIntegrationChannel.options}
          includeInbox={includeInbox ?? false}
        />
      </QueryBoundary>
    </Modal>
  )
}

function Choices({
  workspaceId,
  channels,
  includeInbox,
}: {
  workspaceId: string
  channels: readonly IntegrationChannel[]
  includeInbox: boolean
}) {
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  // Held here, so the tab chosen stays while the dialog is open.
  const [tab, setTab] = useState<string | null>(null)
  const providers = catalog.flatMap((provider) => {
    const tile = sendingProviderTile(provider)
    const unsupported = unsupportedSenderChannel(provider)
    if (tile) {
      return [{ provider, channel: CONNECTED_SENDER_CHANNEL[tile] }]
    }
    // Shown with the reason, so that a Provider the Member knows is not missing without a word.
    return unsupported ? [{ provider, channel: unsupported }] : []
  })
  return (
    <ProviderPicker
      workspaceId={workspaceId}
      providers={providers}
      channels={channels}
      includeInbox={includeInbox}
      tab={tab}
      onTabChange={setTab}
    />
  )
}
