import { Alert, Button, DataList, Group, Loader, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { ConnectionForm } from '../../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type {
  ConnectionCheck,
  ConnectionResource,
  SiteIntegrationResource,
} from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { useProviderEntry } from '../../../../hooks/useProviderEntry.ts'
import { catalogEntry } from '../../../../utils/catalogEntry.ts'
import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import { useConnectionCheck } from './useAccountAccess.ts'

function hasDeniedPermission(report: ConnectionCheck | undefined) {
  return (
    report?.issue === 'permissionDenied' ||
    report?.permissions.some(({ availability }) => availability === 'unavailable') ||
    report?.features.some(({ issue }) => issue === 'permissionDenied')
  )
}

export function ConnectionCheckModal({
  workspaceId,
  record,
  senders,
  onClose,
  onEdit,
  onReauthorize,
}: {
  workspaceId: string
  record: ConnectionResource
  senders: SiteIntegrationResource[] | undefined
  onClose: () => void
  onEdit: () => void
  onReauthorize?: (() => void) | undefined
}) {
  const { t } = useTranslation()
  const entry = useProviderEntry(workspaceId, record.providerId)
  const {
    report,
    failed,
    checking: pending,
    recheck,
  } = useConnectionCheck({ workspaceId, connection: record, senders, runs: 'always' })
  const permissionDenied = hasDeniedPermission(report)
  const invalidCredentials = report?.issue === 'invalidCredentials'
  let repair: (() => void) | undefined
  if (onReauthorize && (permissionDenied || invalidCredentials)) {
    repair = onReauthorize
  } else if (invalidCredentials) {
    repair = onEdit
  }
  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.connections.test)}>
      <Stack>
        <Text variant="strong">{record.name}</Text>
        {pending && <Loader aria-label={t(($) => $.settings.connections.checking)} />}
        {failed && (
          <Alert color="red" role="alert">
            {t(($) => $.settings.connections.checkError)}
          </Alert>
        )}
        {report && (
          <DataList aria-live="polite">
            <ConnectionCheckReport report={report} source={entry?.dataSource} />
          </DataList>
        )}
        {entry?.setup === ProviderSetup.oauth && permissionDenied && (
          <Text size="sm">
            {t(($) => $.settings.connectionOAuth.fixedScopes, { provider: entry.displayName })}
          </Text>
        )}
        {!pending && (
          <Group justify="end">
            <Button variant="default" onClick={() => void recheck()}>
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
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const entry = catalogEntry(catalog, record.providerId)
  return (
    <ConnectionForm
      workspaceId={workspaceId}
      record={record}
      accountSchema={entry && usesConnectionSettings(entry.setup) ? entry.accountSchema : undefined}
      onDone={onDone}
    />
  )
}
