import {
  ActionIcon,
  Badge,
  Button,
  Group,
  Menu,
  Paper,
  Progress,
  Stack,
  Text,
  Title,
} from '@mantine/core'
import { IconChevronDown, IconX } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { AnchorLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { ContinueSetupLink } from '../../components/sending-setup/ContinueSetupLink.tsx'
import { ProviderCatalogModal } from '../../components/sending-setup/ProviderCatalogModal.tsx'
import { senderPageLink } from '../../components/sending-setup/senderLink.ts'
import { hasSetupAfterReady } from '../../components/sending-setup/senderSetup.ts'
import {
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
  siteSetupChecklistDismissMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteSetupProgress,
  SiteSetupSender,
} from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as apiAccessRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

function FirstMessageMenu({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const params = { workspaceId }
  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <Button
          {...headerControl}
          variant="default"
          rightSection={<IconChevronDown size={14} aria-hidden />}
        >
          {t(($) => $.setupChecklist.chooseMessage)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <MenuItemLink to={broadcastsRoute.to} params={params}>
          {t(($) => $.broadcasts.addBroadcast)}
        </MenuItemLink>
        <MenuItemLink to={automationsRoute.to} params={params}>
          {t(($) => $.automations.addAutomation)}
        </MenuItemLink>
        <MenuItemLink to={apiAccessRoute.to} params={params}>
          {t(($) => $.setupChecklist.transactionalEmail)}
        </MenuItemLink>
      </Menu.Dropdown>
    </Menu>
  )
}

interface ChecklistProps {
  workspaceId: string
  checklist: SiteSetupProgress
}

// A manager of integrations is sent on from a sender to its account's page, so the senders are
// read before the block shows: a link that first led to the list would change under the cursor.
export function SetupChecklist(props: ChecklistProps) {
  const { data: workspace } = useSuspenseQuery(workspaceOptions(props.workspaceId))
  return can(workspace, 'integrations:manage') ? (
    <ManagerChecklist {...props} />
  ) : (
    <ChecklistBlock {...props} canManage={false} senders={[]} connections={[]} />
  )
}

function ManagerChecklist(props: ChecklistProps) {
  const { data: records } = useSuspenseQuery(
    siteIntegrationsListOptions({ path: { workspaceId: props.workspaceId } }),
  )
  const { data: connections } = useSuspenseQuery(
    siteConnectionsListOptions({ path: { workspaceId: props.workspaceId } }),
  )
  return <ChecklistBlock {...props} canManage senders={records} connections={connections} />
}

// Where a sender of the checklist is looked after: its account's page, as manage when it cannot
// send, as continue or test otherwise.
function SenderLink({
  workspaceId,
  sender,
  connections,
  status,
  channel,
}: {
  workspaceId: string
  sender: SiteIntegrationResource | undefined
  connections: ConnectionResource[]
  status: SiteSetupSender['status']
  channel: SiteSetupSender['channel']
}) {
  const { t } = useTranslation()
  if (sender === undefined) {
    return null
  }
  if (status === 'unavailable') {
    return (
      <AnchorLink {...senderPageLink(workspaceId, sender, connections)} size="sm">
        {t(($) => $.setupChecklist.manageSender)}
      </AnchorLink>
    )
  }
  if (status === 'ready' && !hasSetupAfterReady(channel)) {
    return null
  }
  return (
    <ContinueSetupLink
      {...headerControl}
      variant="default"
      workspaceId={workspaceId}
      sender={sender}
      connections={connections}
    >
      {status === 'ready'
        ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)
        : t(($) => $.settings.sendingProviders.continueSetup)}
    </ContinueSetupLink>
  )
}

function ChecklistBlock({
  workspaceId,
  checklist,
  canManage,
  senders,
  connections,
}: ChecklistProps & {
  canManage: boolean
  senders: SiteIntegrationResource[]
  connections: ConnectionResource[]
}) {
  const { t } = useTranslation()
  const [picking, setPicking] = useState(false)
  const dismiss = useResourceMutation({
    mutation: siteSetupChecklistDismissMutation(),
    errorTitle: t(($) => $.setupChecklist.dismissError),
  })
  const ready = checklist.senders.some(
    ({ status, transactionalReady }) => status === 'ready' || transactionalReady,
  )
  const progress = t(($) => $.setupChecklist.progress, { completed: Number(ready), total: 2 })
  const dismissLabel = t(($) => $.setupChecklist.dismiss)
  const params = { workspaceId }

  return (
    <Paper component="section" withBorder radius="md" p={{ base: 'md', sm: 'lg' }}>
      <Stack gap="lg">
        <Stack gap="xs">
          <Group justify="space-between" gap="xs" wrap="nowrap">
            <Title order={3}>{t(($) => $.setupChecklist.title)}</Title>
            <Group gap="xs" wrap="nowrap">
              <Text size="sm" c="dimmed" aria-hidden>
                {progress}
              </Text>
              <ActionIcon
                variant="subtle"
                color="gray"
                aria-label={dismissLabel}
                title={dismissLabel}
                loading={dismiss.isPending}
                onClick={() => dismiss.mutate({ path: params })}
              >
                <IconX size={16} aria-hidden />
              </ActionIcon>
            </Group>
          </Group>
          <Progress
            aria-label={t(($) => $.setupChecklist.progressLabel)}
            aria-valuetext={progress}
            value={ready ? 50 : 0}
            color="teal"
            size="sm"
          />
        </Stack>
        <Stack gap="xs">
          <Group justify="space-between" align="start">
            <Stack gap={2}>
              <Group gap="xs">
                <Text size="sm" fw={500}>
                  {t(($) => $.setupChecklist.steps.sending.title)}
                </Text>
                {ready && (
                  <Badge variant="light" color="teal">
                    {t(($) => $.setupChecklist.done)}
                  </Badge>
                )}
              </Group>
              {checklist.senders.length === 0 && (
                <Text size="sm" c="dimmed">
                  {t(($) => $.setupChecklist.steps.sending.description)}
                </Text>
              )}
            </Stack>
            {canManage && (
              <Button {...headerControl} onClick={() => setPicking(true)}>
                {checklist.senders.length > 0
                  ? t(($) => $.settings.sendingProviders.addSender)
                  : t(($) => $.setupChecklist.start)}
              </Button>
            )}
          </Group>
          {checklist.senders.map(({ id, name, channel, status, transactionalReady }) => (
            <Group key={id} justify="space-between">
              <Stack gap={2}>
                <Text size="sm">
                  {name}
                  {' · '}
                  {t(($) => $.settings.integrations.channels[channel])}
                </Text>
                <Text size="sm" c="dimmed">
                  {t(($) => $.setupChecklist.senderStatus[status])}{' '}
                  {transactionalReady && t(($) => $.setupChecklist.transactionalReady)}
                </Text>
              </Stack>
              {canManage && (
                <SenderLink
                  workspaceId={workspaceId}
                  sender={senders.find((sender) => sender.id === id)}
                  connections={connections}
                  status={status}
                  channel={channel}
                />
              )}
            </Group>
          ))}
        </Stack>
        <Group justify="space-between" align="start">
          <Stack gap={2}>
            <Text size="sm" fw={500}>
              {t(($) => $.setupChecklist.steps.firstMessage.title)}
            </Text>
            <Text size="sm" c="dimmed">
              {t(($) => $.setupChecklist.steps.firstMessage.description)}
            </Text>
          </Stack>
          <FirstMessageMenu workspaceId={workspaceId} />
        </Group>
      </Stack>
      {picking && canManage && (
        <ProviderCatalogModal workspaceId={workspaceId} onClose={() => setPicking(false)} />
      )}
    </Paper>
  )
}
