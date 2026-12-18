import { Alert, Button, Group, Loader, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import { EditConnectionForm } from './ConnectionForms.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import type { AccountAccess } from './useAccountAccess.ts'

// The details of the account's access: the report of the connection check and a button to run it
// again, for a manager of integrations; for another reader, what the senders say. The state itself
// is said in the page's status line.
export function SendingAccountAccess({
  access,
  canManage,
  connection,
  workspace,
  refused,
}: SendingAccountSectionProps & {
  access: AccountAccess
  refused: boolean
}) {
  const { t } = useTranslation()
  const { state, report, checking } = access
  const [editing, edit] = useDisclosure()
  const changeToken = connection.providerId === 'telegram' && connection.canChangeAuthorization
  const editLabel = changeToken
    ? t(($) => $.settings.sendingProviders.account.changeToken)
    : t(($) => $.settings.connections.edit)
  const unchecked = refused
    ? t(($) => $.settings.sendingProviders.account.accessRefusedStored)
    : t(($) => $.settings.sendingProviders.account.accessConfigured)
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.accessHeading)}
      actions={
        canManage && (
          <Button variant="default" onClick={edit.open}>
            {editLabel}
          </Button>
        )
      }
    >
      {editing && canManage && (
        <Modal opened onClose={edit.close} title={editLabel}>
          <EditConnectionForm
            workspaceId={workspace.id}
            record={connection}
            onDone={() => {
              edit.close()
              access.recheck()
            }}
          />
        </Modal>
      )}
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
        {!checking && report && <ConnectionCheckReport report={report} />}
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
