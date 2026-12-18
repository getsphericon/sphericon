import { Alert, Button, Group, Loader, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import type { AccountAccess } from './useAccountAccess.ts'

// The details of the account's access: the report of the connection check and a button to run it
// again, for a manager of integrations; for another reader, what the senders say. The state itself
// is said in the page's status line.
export function SendingAccountAccess({
  access,
  canManage,
  refused,
}: {
  access: AccountAccess
  canManage: boolean
  refused: boolean
}) {
  const { t } = useTranslation()
  const { state, report, checking } = access
  const unchecked = refused
    ? t(($) => $.settings.sendingProviders.account.accessRefusedStored)
    : t(($) => $.settings.sendingProviders.account.accessConfigured)
  return (
    <SendingAccountSection title={t(($) => $.settings.sendingProviders.account.accessHeading)}>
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
