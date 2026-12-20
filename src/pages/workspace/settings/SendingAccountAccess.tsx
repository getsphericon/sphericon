import { Button, DataList, Group, Loader, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../../components/headerControl.ts'
import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { ConnectionCheckFindings } from './ConnectionCheckReport.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import { Setting } from './Setting.tsx'
import type { AccountAccess } from './useAccountAccess.ts'

// The account's access: its name and credentials, each behind a pencil, then what the connection
// check found as rows of the same list (docs/standards/ui.md, "Settings"). Check again is in the
// section's header for a manager of integrations; the last report stays on screen while it runs and
// its outcome is a toast. The state itself is said by the page's status.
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
        canManage && (
          <Button {...headerControl} loading={checking} onClick={access.recheck}>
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
        {report && <ConnectionCheckFindings report={report} />}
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
