import { Alert, Badge, Button, Group, Stack, Text } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { TestInboxLogo } from '../../../components/sending-setup/ProviderHeader.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import {
  siteIntegrationsCreateMutation,
  siteIntegrationsListOptions,
  siteIntegrationsUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as capturedMessagesRoute } from '../../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// The Test inbox has no Connection and no form: the page says what it is, turns it on and, once it
// is on, says where its messages are read. One address serves both states (ADR 0299).
// PROTOTYPE: the page's actions (Captured messages, Set as default, Turn on) sit in its header,
// and the status line says whether the inbox is the default for email.
export function TestInboxPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  const kind = useResourceKind('sendingProvider')
  const { data } = useQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  const inbox = data?.find((record) => record.config.kind === 'inbox')
  const turnOn = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
  })
  const makeDefault = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.defaultChanged),
    errorTitle: t(($) => $.settings.integrations.defaultError),
  })
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.providers.inbox)}
      kind={kind}
      logo={<TestInboxLogo />}
      renderAdd={(workspace) =>
        data && (
          <Group gap="xs">
            {inbox && (
              <ButtonLink to={capturedMessagesRoute.to} params={{ workspaceId }} variant="default">
                {t(($) => $.nav.capturedMessages)}
              </ButtonLink>
            )}
            {inbox && can(workspace, 'integrations:manage') && !inbox.isDefault && (
              <Button
                variant="default"
                loading={makeDefault.isPending}
                onClick={() =>
                  makeDefault.mutate({
                    path: { workspaceId, id: inbox.id },
                    body: { isDefault: true },
                  })
                }
              >
                {t(($) => $.settings.integrations.makeDefault)}
              </Button>
            )}
            {!inbox && can(workspace, 'integrations:manage') && (
              <Button
                loading={turnOn.isPending}
                onClick={() =>
                  turnOn.mutate({ path: { workspaceId }, body: { config: { kind: 'inbox' } } })
                }
              >
                {t(($) => $.settings.integrations.testInbox.turnOn)}
              </Button>
            )}
          </Group>
        )
      }
    >
      {(workspace) => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <TestInbox workspaceId={workspaceId} canManage={can(workspace, 'integrations:manage')} />
        </QueryBoundary>
      )}
    </SettingsFrame>
  )
}

function TestInbox({ workspaceId, canManage }: { workspaceId: string; canManage: boolean }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  const inbox = data.find((record) => record.config.kind === 'inbox')
  return (
    <Stack>
      <StatusLine
        status={
          <Badge variant="light" color={inbox ? 'green' : 'gray'}>
            {inbox
              ? t(($) => $.settings.integrations.testInbox.statusOn)
              : t(($) => $.settings.integrations.testInbox.statusOff)}
          </Badge>
        }
      >
        <Text size="sm">
          {inbox
            ? t(($) => $.settings.integrations.testInbox.statusOnDetail)
            : t(($) => $.settings.integrations.testInbox.statusOffDetail)}
        </Text>
        {inbox && (
          <Badge variant="light" color={inbox.isDefault ? 'blue' : 'gray'}>
            {inbox.isDefault ? 'Default for email' : 'Not the default'}
          </Badge>
        )}
      </StatusLine>
      <Text variant="description">{t(($) => $.settings.integrations.inboxExplanation)}</Text>
      <Text variant="description">{t(($) => $.settings.integrations.testInbox.purpose)}</Text>
      <Text variant="description">{t(($) => $.settings.integrations.testInbox.routing)}</Text>
      {inbox?.isDefault && (
        <Alert
          color="yellow"
          title={t(($) => $.settings.integrations.testInbox.defaultWarningTitle)}
        >
          {t(($) => $.settings.integrations.testInbox.defaultWarningBody)}
        </Alert>
      )}
      {inbox && canManage && !inbox.isDefault && (
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.settings.integrations.testInbox.defaultHint)}
        </Text>
      )}
      {!inbox && !canManage && (
        <Text c="dimmed">{t(($) => $.settings.integrations.testInbox.off)}</Text>
      )}
    </Stack>
  )
}
