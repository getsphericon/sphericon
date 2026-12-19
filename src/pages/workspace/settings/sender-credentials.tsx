import { Alert, Stack, Text } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsGetOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route as providersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as credentialsRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/credentials.tsx'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { SenderSettingsForm } from '../SenderSettingsForm.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function RepairSenderCredentialsPage() {
  return <SenderTaskPage {...credentialsRoute.useParams()} repair />
}

export function EditSenderSettingsPage() {
  return <SenderTaskPage {...editRoute.useParams()} repair={false} />
}

interface SenderTask {
  workspaceId: string
  senderId: string
  repair: boolean
}

function SenderTaskPage(props: SenderTask) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) =>
        hasErrorStatus(error, [404]) ? (
          <Stack>
            <NotFoundPage />
            <ButtonLink
              to={providersRoute.to}
              params={{ workspaceId: props.workspaceId }}
              variant="default"
              w="fit-content"
              replace
            >
              {t(($) => $.actions.close)}
            </ButtonLink>
          </Stack>
        ) : undefined
      }
    >
      <SenderTaskDetails key={`${props.workspaceId}:${props.senderId}`} {...props} />
    </QueryBoundary>
  )
}

function SenderTaskDetails({ workspaceId, senderId, repair }: SenderTask) {
  const { t } = useTranslation()
  const router = useRouter()
  const { data: sender } = useSuspenseQuery(
    siteIntegrationsGetOptions({ path: { workspaceId, id: senderId } }),
  )
  const params = { workspaceId, senderId }
  const close = () => void router.navigate({ to: senderRoute.to, params, replace: true })
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.credentials.senderTitle, { name: sender.name })}
    >
      {(workspace) => {
        let content
        if (sender.discardedAt) {
          content = <Unavailable />
        } else if (can(workspace, 'integrations:manage')) {
          content = (
            <SenderTaskForm
              workspaceId={workspaceId}
              sender={sender}
              repair={repair}
              close={close}
            />
          )
        } else {
          content = <Alert>{t(($) => $.settings.integrations.credentials.forbidden)}</Alert>
        }
        return (
          <Stack>
            <AnchorLink to={senderRoute.to} params={params} replace>
              {t(($) => $.actions.close)}
            </AnchorLink>
            {content}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}

// PROTOTYPE: exported for the prototype's sender modal.
export function SenderTaskForm({
  workspaceId,
  sender,
  repair,
  close,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  repair: boolean
  close: () => void
}) {
  const { t } = useTranslation()
  if (repair && 'connectionId' in sender.config) {
    const connectionId = sender.config.connectionId
    return (
      <AccountRepair
        key={connectionId}
        workspaceId={workspaceId}
        connectionId={connectionId}
        close={close}
      />
    )
  }
  if (sender.attachmentSettings) {
    return (
      <>
        <Text>{t(($) => $.settings.integrations.credentials.attachAccount)}</Text>
        <SenderSettingsForm
          workspaceId={workspaceId}
          sender={sender}
          values={{ config: { ...sender.attachmentSettings, connectionId: '' } }}
          onClose={close}
        />
      </>
    )
  }
  if (sender.editableSettings) {
    return (
      <SenderSettingsForm
        workspaceId={workspaceId}
        sender={sender}
        values={sender.editableSettings}
        onClose={close}
      />
    )
  }
  return <Unavailable />
}

function AccountRepair({
  workspaceId,
  connectionId,
  close,
}: {
  workspaceId: string
  connectionId: string
  close: () => void
}) {
  const [{ data: connection }, { data: catalog }] = useSuspenseQueries({
    queries: [
      siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
      siteConnectionsCatalogOptions({ path: { workspaceId } }),
    ],
  })
  const provider = catalog.find((item) => item.providerId === connection.providerId)
  const form =
    provider && usesConnectionSettings(provider.setup) ? provider.accountSchema : undefined
  return (
    <Stack>
      <AnchorLink to={accountRoute.to} params={{ workspaceId, connectionId }}>
        {connection.name}
      </AnchorLink>
      {connection.canChangeAuthorization && form ? (
        <ConnectionForm
          workspaceId={workspaceId}
          record={connection}
          accountSchema={form}
          onDone={close}
          onCancel={close}
        />
      ) : (
        <Unavailable />
      )}
    </Stack>
  )
}

function Unavailable() {
  const { t } = useTranslation()
  return <Alert>{t(($) => $.settings.integrations.credentials.unavailable)}</Alert>
}
