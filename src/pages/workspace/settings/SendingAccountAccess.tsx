import { Button, DataList, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../../components/headerControl.ts'
import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { IntegrationProvider } from '../../../generated/site/types.gen.ts'
import { useNotify } from '../../../hooks/useNotify.ts'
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
  const notify = useNotify()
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
  // The check's outcome is a toast (ui.md "Errors"): the report changes in place and says little.
  const onCheck = async () => {
    const found = await access.recheck()
    const outcomes = {
      working: {
        outcome: 'success',
        message: t(($) => $.settings.sendingProviders.account.accessWorks),
      },
      refused: {
        outcome: 'error',
        message: t(($) => $.settings.sendingProviders.account.accessRefused),
      },
      unconfirmed: {
        outcome: 'warning',
        message: t(($) => $.settings.sendingProviders.account.accessUnconfirmed),
      },
      unchecked: { outcome: 'info', message: unchecked },
    } as const
    notify(outcomes[found])
  }
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.accessHeading)}
      actions={
        canManage && (
          <Button {...headerControl} loading={checking} onClick={() => void onCheck()}>
            {t(($) => $.settings.sendingProviders.account.checkAgain)}
          </Button>
        )
      }
    >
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
                  void access.recheck()
                }}
              />
            )}
          />
        )}
      </DataList>
      {/* A check under way keeps the last report on screen (ui.md "Loading": a refresh keeps the
          current data); its button spins. */}
      {state === 'unchecked' && !report && <Text size="sm">{unchecked}</Text>}
      {report && <ConnectionCheckReport report={report} separateWebhook />}
    </SendingAccountSection>
  )
}
