import { Alert, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { ConnectionResource } from '../../../generated/site-orval/models.ts'

// What the account's provider says of it (ADR 0327): a stopped account or refused credentials hold
// every sender through the Connection, the rest are warnings. It is the Connection's, shown once
// here, and not on each sender.
export function AccountStanding({ standing }: Pick<ConnectionResource, 'standing'>) {
  const { t } = useTranslation()
  const words = {
    providerStopped: {
      color: 'red',
      title: t(($) => $.settings.sendingProviders.account.standing.stopped.title),
      body: t(($) => $.settings.sendingProviders.account.standing.stopped.body),
    },
    providerProbation: {
      color: 'yellow',
      title: t(($) => $.settings.sendingProviders.account.standing.probation.title),
      body: t(($) => $.settings.sendingProviders.account.standing.probation.body),
    },
    providerSandbox: {
      color: 'yellow',
      title: t(($) => $.settings.sendingProviders.account.standing.sandbox.title),
      body: t(($) => $.settings.sendingProviders.account.standing.sandbox.body),
    },
    providerQuotaUnavailable: {
      color: 'yellow',
      title: t(($) => $.settings.sendingProviders.account.standing.quotaUnavailable.title),
      body: t(($) => $.settings.sendingProviders.account.standing.quotaUnavailable.body),
    },
  }
  const refused = {
    color: 'red',
    title: t(($) => $.settings.sendingProviders.account.standing.refused.title),
    body: t(($) => $.settings.sendingProviders.account.standing.refused.body),
  }
  const items = [
    ...(standing.refusedAt === null ? [] : [refused]),
    ...standing.warnings.map((warning) => words[warning]),
  ]
  if (items.length === 0) {
    return null
  }
  return (
    <Stack gap="xs" aria-label={t(($) => $.settings.sendingProviders.account.standing.heading)}>
      {items.map(({ color, title, body }) => (
        <Alert key={title} color={color} title={title}>
          {body}
        </Alert>
      ))}
    </Stack>
  )
}
