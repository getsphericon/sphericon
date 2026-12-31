import { ActionIcon, Button, Group, Menu, Paper, Progress, Stack, Text, Title } from '@mantine/core'
import { IconChevronDown, IconX } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { AnchorLink, ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { ContinueSetupLink } from '../../components/sending-setup/ContinueSetupLink.tsx'
import { senderPageLink } from '../../components/sending-setup/senderLink.ts'
import { VerifiedAddressHint } from '../../components/sending-setup/VerifiedAddressHint.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type {
  SiteIntegrationResource,
  SiteSetupProgress,
  SiteSetupSender,
} from '../../generated/site-orval/models.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useSiteSetupChecklistDismiss } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as apiAccessRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newProviderRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

function FirstMessageMenu({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const params = { workspaceId }
  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <Button variant="default" rightSection={<Icon icon={IconChevronDown} />}>
          {t(($) => $.setupChecklist.chooseMessage)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <MenuItemLink to={newBroadcastRoute.to} params={params}>
          {t(($) => $.broadcasts.addBroadcast)}
        </MenuItemLink>
        <MenuItemLink to={newAutomationRoute.to} params={params}>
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

const sendingReady = ({ senders }: SiteSetupProgress) =>
  senders.some(({ status, transactionalReady }) => status === 'ready' || transactionalReady)

// A manager of integrations is sent on from a sender to its account's page, so the senders are
// read before the block shows: a link that first led to the list would change under the cursor.
export function SetupChecklist(props: ChecklistProps) {
  const { data: workspace } = useSuspenseQuery(workspaceOptions(props.workspaceId))
  // Only email needs a Verified address.
  const hint = workspace && props.checklist.senders.some(({ channel }) => channel === 'email') && (
    <VerifiedAddressHint workspace={workspace} />
  )
  const canManage = can(workspace, 'integrations:manage')
  // Only an unfinished sender's link reads the integrations.
  return canManage && !sendingReady(props.checklist) && props.checklist.senders.length > 0 ? (
    <ManagerChecklist {...props} hint={hint} />
  ) : (
    <ChecklistBlock {...props} hint={hint} canManage={canManage} senders={[]} />
  )
}

function ManagerChecklist(props: ChecklistProps & { hint: ReactNode }) {
  const { data: records } = useSuspenseQuery(
    getSiteIntegrationsListSuspenseQueryOptions(props.workspaceId),
  )
  return <ChecklistBlock {...props} canManage senders={records} />
}

// Where a sender that is not ready is looked after: its account's page, as manage when it cannot
// send, as continue otherwise.
function SenderLink({
  workspaceId,
  sender,
  status,
}: {
  workspaceId: string
  sender: SiteIntegrationResource | undefined
  status: SiteSetupSender['status']
}) {
  const { t } = useTranslation()
  if (sender === undefined) {
    return null
  }
  if (status === 'unavailable') {
    return (
      <AnchorLink {...senderPageLink(workspaceId, sender)} size="sm">
        {t(($) => $.setupChecklist.manageSender)}
      </AnchorLink>
    )
  }
  return (
    <ContinueSetupLink variant="default" workspaceId={workspaceId} sender={sender}>
      {t(($) => $.settings.sendingProviders.continueSetup)}
    </ContinueSetupLink>
  )
}

function ChecklistBlock({
  workspaceId,
  checklist,
  hint,
  canManage,
  senders,
}: ChecklistProps & {
  // What the first marketing email needs of its recipients.
  hint: ReactNode
  canManage: boolean
  senders: SiteIntegrationResource[]
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const dismiss = useSiteSetupChecklistDismiss({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.setupChecklist.dismissError),
        ),
    },
  })
  const ready = sendingReady(checklist)
  // A done step only says so: its senders are looked after in the settings.
  const unfinishedSenders = ready ? [] : checklist.senders
  const progress = t(($) => $.setupChecklist.progress, { completed: Number(ready), total: 2 })
  const dismissLabel = t(($) => $.setupChecklist.dismiss)
  const params = { workspaceId }

  return (
    <Paper component="section" withBorder radius="md" p={{ base: 'md', sm: 'lg' }}>
      <Stack gap="lg">
        <Stack gap="xs">
          <Group justify="space-between" gap="xs" wrap="nowrap">
            <Title order={2}>{t(($) => $.setupChecklist.title)}</Title>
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
                onClick={() => dismiss.mutate(params)}
              >
                <Icon icon={IconX} />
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
                <Text size="sm" variant="strong">
                  {t(($) => $.setupChecklist.steps.sending.title)}
                </Text>
                {ready && (
                  <StatusIndicator type="success">
                    {t(($) => $.setupChecklist.done)}
                  </StatusIndicator>
                )}
              </Group>
              {checklist.senders.length === 0 && (
                <Text size="sm" c="dimmed">
                  {t(($) => $.setupChecklist.steps.sending.description)}
                </Text>
              )}
            </Stack>
            {canManage && !ready && (
              <ButtonLink variant="default" to={newProviderRoute.to} params={params}>
                {checklist.senders.length > 0
                  ? t(($) => $.settings.sendingProviders.addSender)
                  : t(($) => $.setupChecklist.start)}
              </ButtonLink>
            )}
          </Group>
          {unfinishedSenders.map(({ id, name, channel, status }) => (
            <Group key={id} justify="space-between">
              <Stack gap={2}>
                <Text size="sm">
                  {name}
                  {' · '}
                  {t(($) => $.settings.integrations.channels[channel])}
                </Text>
                <Text size="sm" c="dimmed">
                  {t(($) => $.setupChecklist.senderStatus[status])}
                </Text>
              </Stack>
              {canManage && (
                <SenderLink
                  workspaceId={workspaceId}
                  sender={senders.find((sender) => sender.id === id)}
                  status={status}
                />
              )}
            </Group>
          ))}
        </Stack>
        <Group justify="space-between" align="start">
          <Stack gap={2}>
            <Text size="sm" variant="strong">
              {t(($) => $.setupChecklist.steps.firstMessage.title)}
            </Text>
            <Text size="sm" c="dimmed">
              {t(($) => $.setupChecklist.steps.firstMessage.description)}
            </Text>
            {hint}
          </Stack>
          <FirstMessageMenu workspaceId={workspaceId} />
        </Group>
      </Stack>
    </Paper>
  )
}
