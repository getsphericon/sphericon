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
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { AnchorLink, ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { ProviderPickerModal } from '../../components/sending-setup/ProviderPickerModal.tsx'
import { SenderSetupModal } from '../../components/sending-setup/SenderSetupModal.tsx'
import {
  siteIntegrationsListOptions,
  siteSetupChecklistDismissMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSetupProgress } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as apiAccessRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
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

function ContinueSetup({
  workspaceId,
  connectionId,
  label,
  onClick,
}: {
  workspaceId: string
  connectionId: string | undefined
  label: string
  onClick: () => void
}) {
  if (connectionId === undefined) {
    return (
      <Button {...headerControl} variant="default" onClick={onClick}>
        {label}
      </Button>
    )
  }
  return (
    <ButtonLink
      {...headerControl}
      variant="default"
      to={accountRoute.to}
      params={{ workspaceId, connectionId }}
    >
      {label}
    </ButtonLink>
  )
}

export function SetupChecklist({
  workspaceId,
  checklist,
}: {
  workspaceId: string
  checklist: SiteSetupProgress
}) {
  const { t } = useTranslation()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const canManage = can(workspace, 'integrations:manage')
  const [setup, setSetup] = useState<{ senderId?: string }>()
  // A sender on an account is finished on the account's page; one with no Connection has none, so
  // it keeps the setup dialog.
  const { data: records } = useQuery({
    ...siteIntegrationsListOptions({ path: { workspaceId } }),
    enabled: canManage,
  })
  const connectionOf = (senderId: string) => {
    const config = records?.find(({ id }) => id === senderId)?.config
    return config && 'connectionId' in config ? config.connectionId : undefined
  }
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
              <Button {...headerControl} onClick={() => setSetup({})}>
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
              {canManage &&
                (status === 'unavailable' ? (
                  <AnchorLink
                    to={sendingProvidersRoute.to}
                    params={params}
                    search={{ sender: id }}
                    size="sm"
                  >
                    {t(($) => $.setupChecklist.manageSender)}
                  </AnchorLink>
                ) : (
                  (status !== 'ready' || channel === 'email') && (
                    <ContinueSetup
                      workspaceId={workspaceId}
                      connectionId={connectionOf(id)}
                      label={
                        status === 'ready'
                          ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)
                          : t(($) => $.settings.sendingProviders.continueSetup)
                      }
                      onClick={() => setSetup({ senderId: id })}
                    />
                  )
                ))}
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
      {/* Choosing a Provider opens its page; the setup of a sender already saved goes on here. */}
      {setup &&
        canManage &&
        (setup.senderId ? (
          <SenderSetupModal
            workspaceId={workspaceId}
            {...setup}
            onClose={() => setSetup(undefined)}
          />
        ) : (
          <ProviderPickerModal workspaceId={workspaceId} onClose={() => setSetup(undefined)} />
        ))}
    </Paper>
  )
}
