import { Alert, Button, DataList, Group, Loader, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { IntegrationProvider } from '../../../generated/site/types.gen.ts'
import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import { Setting } from './Setting.tsx'
import type { AccountAccess } from './useAccountAccess.ts'

// The details of the account's access: the report of the connection check and a button to run it
// again, for a manager of integrations; for another reader, what the senders say. The state itself
// is said in the page's status line.
export function SendingAccountAccess({
  access,
  canManage,
  connection,
  provider,
  workspace,
  refused,
}: SendingAccountSectionProps & {
  access: AccountAccess
  refused: boolean
}) {
  const { t } = useTranslation()
  const { state, report, checking } = access
  const errorTitle = t(($) => $.settings.connections.loadError)
  const schema =
    provider && usesConnectionSettings(provider.setup) ? provider.accountSchema : undefined
  const changeToken =
    connection.providerId === IntegrationProvider.TELEGRAM && connection.canChangeAuthorization
  const editLabel = changeToken
    ? t(($) => $.settings.sendingProviders.account.changeToken)
    : t(($) => $.settings.connections.replaceCredentials)
  const unchecked = refused
    ? t(($) => $.settings.sendingProviders.account.accessRefusedStored)
    : t(($) => $.settings.sendingProviders.account.accessConfigured)
  return (
    <SendingAccountSection title={t(($) => $.settings.sendingProviders.account.accessHeading)}>
      <DataList>
        <Setting
          label={t(($) => $.settings.connections.name)}
          value={connection.name}
          editLabel={canManage ? t(($) => $.settings.sendingProviders.account.editName) : undefined}
          errorTitle={errorTitle}
          renderForm={(close) => (
            <ConnectionForm
              workspaceId={workspace.id}
              accountSchema={undefined}
              record={connection}
              onDone={close}
              onCancel={close}
            />
          )}
        />
        {schema && connection.canChangeAuthorization && (
          <Setting
            label={
              changeToken
                ? t(($) => $.settings.sendingProviders.account.botToken)
                : t(($) => $.settings.sendingProviders.account.credentials)
            }
            title={editLabel}
            value={t(($) => $.settings.sendingProviders.account.masked)}
            editLabel={canManage ? editLabel : undefined}
            errorTitle={errorTitle}
            renderForm={(close) => (
              <ConnectionForm
                credentialsOnly
                workspaceId={workspace.id}
                accountSchema={schema}
                record={connection}
                onCancel={close}
                onDone={() => {
                  close()
                  access.recheck()
                }}
              />
            )}
          />
        )}
      </DataList>
      <Stack gap="xs" aria-live="polite">
        {checking && (
          <Group gap="xs">
            <Loader size="sm" />
            <Text>{t(($) => $.settings.sendingProviders.account.checking)}</Text>
          </Group>
        )}
        {!checking && state === 'unchecked' && <Text>{unchecked}</Text>}
        {!checking && state === 'unconfirmed' && (
          <Alert color="yellow">
            {t(($) => $.settings.sendingProviders.account.accessUnconfirmedHint)}
          </Alert>
        )}
        {!checking && report && <ConnectionCheckReport report={report} separateWebhook />}
      </Stack>
      {canManage && (
        <Group>
          <Button variant="default" loading={checking} onClick={access.recheck}>
            {t(($) => $.settings.sendingProviders.account.checkAgain)}
          </Button>
        </Group>
      )}
    </SendingAccountSection>
  )
}
