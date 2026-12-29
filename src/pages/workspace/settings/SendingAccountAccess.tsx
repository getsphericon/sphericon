import { Button, DataList, Group, Loader, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { Setting, SettingItem } from '../../../components/Setting.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { ConnectionCheckReport } from './connection/ConnectionCheckReport.tsx'
import type { AccountAccess } from './connection/useAccountAccess.ts'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'

// The account's access: its name and credentials, each behind a pencil, then what the connection
// check found as rows of the same list (docs/standards/ui.md, "Settings"). Check again is in the
// section's header for a manager of integrations, where the account has a check (`canCheck`); the last
// report stays on screen while it runs and its outcome is a toast. What the check found is said here only: the page's
// status is the server's.
export function SendingAccountAccess({
  access,
  canManage,
  connection,
  provider,
  workspace,
}: SendingAccountSectionProps & {
  access: AccountAccess
}) {
  const { t } = useTranslation()
  const { report, checking } = access
  const errorTitle = t(($) => $.settings.connections.loadError)
  const schema =
    provider && usesConnectionSettings(provider.setup) ? provider.accountSchema : undefined
  const editLabel = t(($) => $.settings.connections.replaceCredentials)
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.accessHeading)}
      actions={
        canManage &&
        connection.canCheck && (
          <Button variant="default" loading={checking} onClick={access.recheck}>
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
            label={t(($) => $.settings.sendingProviders.account.credentials)}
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
        {report && <ConnectionCheckReport report={report} source={provider?.dataSource} />}
        {/* A check that did not answer, or that this Member may not run, has no report to say so. */}
        {!report &&
          !checking &&
          (access.state === 'unconfirmed' || connection.standing.refusedAt === null) && (
            <SettingItem label={t(($) => $.settings.connectionCheck.access)}>
              {access.state === 'unconfirmed' ? (
                <StatusIndicator
                  type="warning"
                  details={[t(($) => $.settings.sendingProviders.account.accessUnconfirmedHint)]}
                >
                  {t(($) => $.settings.sendingProviders.account.accessUnconfirmed)}
                </StatusIndicator>
              ) : (
                <StatusIndicator
                  type="info"
                  details={[t(($) => $.settings.sendingProviders.account.accessConfigured)]}
                >
                  {t(($) => $.settings.sendingProviders.authorizationConfigured)}
                </StatusIndicator>
              )}
            </SettingItem>
          )}
      </DataList>
      {checking && !report && (
        <Group gap="xs" aria-live="polite">
          <Loader size="sm" />
          <Text size="sm">{t(($) => $.settings.sendingProviders.account.checking)}</Text>
        </Group>
      )}
    </SendingAccountSection>
  )
}
