import { Alert, Button, Group, Loader, Modal, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionCheck, ConnectionResource } from '../../../generated/site/types.gen.ts'
import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'

export function ConnectionCheckModal({
  record,
  report,
  pending,
  failed,
  onClose,
  onRetry,
  onEdit,
  onReauthorize,
}: {
  record: ConnectionResource
  report: ConnectionCheck | undefined
  pending: boolean
  failed: boolean
  onClose: () => void
  onRetry: () => void
  onEdit: ((record: ConnectionResource) => void) | undefined
  onReauthorize?: (() => void) | undefined
}) {
  const { t } = useTranslation()
  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.connections.test)}>
      <Stack>
        <Text fw={500}>{record.name}</Text>
        {pending && <Loader aria-label={t(($) => $.settings.connections.checking)} />}
        {failed && (
          <Alert color="red" role="alert">
            {t(($) => $.settings.connections.checkError)}
          </Alert>
        )}
        {report && <ConnectionCheckReport report={report} />}
        {record.providerId === 'shopify' && report?.issue === 'permissionDenied' && (
          <Text size="sm">{t(($) => $.settings.connectionOAuth.fixedScopes)}</Text>
        )}
        {!pending && (
          <Group justify="end">
            <Button variant="default" onClick={onRetry}>
              {t(($) => $.settings.connections.testAgain)}
            </Button>
            {onEdit && record.canChangeAuthorization && report?.issue === 'invalidCredentials' && (
              <Button
                onClick={() => {
                  onClose()
                  if (record.providerId === 'shopify') {
                    onReauthorize?.()
                  } else {
                    onEdit(record)
                  }
                }}
              >
                {record.providerId === 'shopify'
                  ? t(($) => $.settings.connectionOAuth.reauthorize)
                  : t(($) => $.settings.connections.replaceCredentials)}
              </Button>
            )}
          </Group>
        )}
      </Stack>
    </Modal>
  )
}

export function EditConnectionForm({
  workspaceId,
  record,
  onDone,
}: {
  workspaceId: string
  record: ConnectionResource
  onDone: () => void
}) {
  const catalog = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  const entry = catalog.data?.find((provider) => provider.providerId === record.providerId)
  return (
    <ConnectionForm
      workspaceId={workspaceId}
      record={record}
      accountSchema={
        record.canChangeAuthorization && entry && usesConnectionSettings(entry.setup)
          ? entry.accountSchema
          : undefined
      }
      onDone={onDone}
    />
  )
}
