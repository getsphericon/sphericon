// PROTOTYPE (throwaway): what the pages of the Sending providers prototype share.
import { Badge, Menu } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconKey, IconPlayerPause, IconPlus, IconStar, IconTrash } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'

import { RowActionsMenu } from '../../../../components/RowActionsMenu.tsx'
import { senderSetupOptions } from '../../../../components/sending-setup/senderSetup.ts'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteIntegrationResource,
  SiteSetupSender,
} from '../../../../generated/site/types.gen.ts'
import type { Account } from './model.ts'
import { leftToSetUp, providerGroups, senderNeedsAttention, testInboxes } from './model.ts'

export const stub = (what: string) => () =>
  notifications.show({ title: 'Prototype', message: `${what} is not wired in the prototype` })

export function usePrototypeData(workspaceId: string) {
  const path = { workspaceId }
  const [{ data: connections }, { data: catalog }, { data: senders }, { data: setup }] =
    useSuspenseQueries({
      queries: [
        siteConnectionsListOptions({ path }),
        siteConnectionsCatalogOptions({ path }),
        siteIntegrationsListOptions({ path }),
        senderSetupOptions(workspaceId),
      ],
    })
  return {
    catalog,
    connections,
    groups: providerGroups(connections, catalog, senders),
    inboxes: testInboxes(senders),
    readiness: (id: string) => setup.senders.find((sender) => sender.id === id),
  }
}
export type PrototypeData = ReturnType<typeof usePrototypeData>

export function AccountStatus({ account }: { account: Account }) {
  if (account.senders.some((s) => s.authorizationRefused)) {
    return (
      <Badge variant="light" color="red">
        Access refused
      </Badge>
    )
  }
  if (account.connection.paused) {
    return (
      <Badge variant="light" color="yellow">
        Paused
      </Badge>
    )
  }
  if (account.attention) {
    return (
      <Badge variant="light" color="orange">
        Needs attention
      </Badge>
    )
  }
  return (
    <Badge variant="light" color="green">
      Access works
    </Badge>
  )
}

export function SenderStatus({
  sender,
  readiness,
}: {
  sender: SiteIntegrationResource
  readiness: SiteSetupSender | undefined
}) {
  const left = leftToSetUp(readiness).filter((l) => !l.startsWith('Transactional'))
  if (senderNeedsAttention(sender)) {
    return (
      <Badge variant="light" color="orange">
        Needs attention
      </Badge>
    )
  }
  if (left.length > 0) {
    return (
      <Badge variant="light" color="blue">
        {left.length} left to set up
      </Badge>
    )
  }
  return (
    <Badge variant="light" color={sender.enabled ? 'green' : 'gray'}>
      {sender.enabled ? 'Ready' : 'Disabled'}
    </Badge>
  )
}

export function AccountMenu({ telegram, paused }: { telegram: boolean; paused: boolean }) {
  return (
    <RowActionsMenu>
      {!telegram && (
        <Menu.Item leftSection={<IconPlus size={16} />} onClick={stub('Add sender')}>
          Add sender
        </Menu.Item>
      )}
      <Menu.Item leftSection={<IconKey size={16} />} onClick={stub('Edit credentials')}>
        {telegram ? 'Replace token' : 'Edit credentials'}
      </Menu.Item>
      <Menu.Item leftSection={<IconPlayerPause size={16} />} onClick={stub('Pause')}>
        {paused ? 'Resume' : 'Pause'}
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item leftSection={<IconTrash size={16} />} onClick={stub('Delete')}>
        Delete
      </Menu.Item>
    </RowActionsMenu>
  )
}

export function SenderMenu() {
  return (
    <RowActionsMenu>
      <Menu.Item leftSection={<IconStar size={16} />} onClick={stub('Make default')}>
        Make default
      </Menu.Item>
      <Menu.Item leftSection={<IconKey size={16} />} onClick={stub('Edit sender')}>
        Edit sender
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item leftSection={<IconTrash size={16} />} onClick={stub('Delete sender')}>
        Delete
      </Menu.Item>
    </RowActionsMenu>
  )
}
