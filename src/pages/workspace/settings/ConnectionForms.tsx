import { Alert, Button, Group, Loader, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionCheck, ConnectionResource } from '../../../generated/site/types.gen.ts'
import { SHOPIFY_PROVIDER_ID } from '../../../utils/providerIds.ts'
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
  const missingPermissions = report?.permissions.some(
    ({ availability }) => availability === 'unavailable',
  )
  const permissionDenied = missingPermissions || report?.issue === 'permissionDenied'
  const invalidCredentials = report?.issue === 'invalidCredentials'
  let repair: (() => void) | undefined
  if (onReauthorize && (permissionDenied || invalidCredentials)) {
    repair = onReauthorize
  } else if (invalidCredentials && onEdit) {
    repair = () => onEdit(record)
  }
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
        {record.providerId === SHOPIFY_PROVIDER_ID && permissionDenied && (
          <Text size="sm">{t(($) => $.settings.connectionOAuth.fixedScopes)}</Text>
        )}
        {!pending && (
          <Group justify="end">
            <Button variant="default" onClick={onRetry}>
              {t(($) => $.settings.connections.testAgain)}
            </Button>
            {record.canChangeAuthorization && repair && (
              <Button
                onClick={() => {
                  onClose()
                  repair()
                }}
              >
                {onReauthorize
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

interface EditConnectionFormProps {
  workspaceId: string
  record: ConnectionResource
  onDone: () => void
}

export function EditConnectionForm(props: EditConnectionFormProps) {
  const { t } = useTranslation()
  return props.record.canChangeAuthorization ? (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <EditAuthorizedConnectionForm {...props} />
    </QueryBoundary>
  ) : (
    <ConnectionForm {...props} accountSchema={undefined} />
  )
}

function EditAuthorizedConnectionForm({ workspaceId, record, onDone }: EditConnectionFormProps) {
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  const entry = catalog.find((provider) => provider.providerId === record.providerId)
  return (
    <ConnectionForm
      workspaceId={workspaceId}
      record={record}
      accountSchema={entry && usesConnectionSettings(entry.setup) ? entry.accountSchema : undefined}
      onDone={onDone}
    />
  )
}
