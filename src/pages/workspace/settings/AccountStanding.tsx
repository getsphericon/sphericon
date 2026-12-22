import { Alert, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { ConnectionResource } from '../../../generated/site-orval/models.ts'

// What holds the account or warns of it: settings the app cannot use (ADR 0349) and what its provider
// says (ADR 0327). A stopped account or refused credentials hold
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
  const faults = {
    unreadable: t(($) => $.settings.sendingProviders.account.standing.settings.unreadable),
    unsupportedVersion: t(
      ($) => $.settings.sendingProviders.account.standing.settings.unsupportedVersion,
    ),
    invalid: t(($) => $.settings.sendingProviders.account.standing.settings.invalid),
    notOffered: t(($) => $.settings.sendingProviders.account.standing.settings.notOffered),
  }
  const unusable =
    standing.settingsFault === null
      ? []
      : [
          {
            color: 'red',
            title: t(($) => $.settings.sendingProviders.account.standing.settings.title),
            body: `${faults[standing.settingsFault]} ${t(($) => $.settings.sendingProviders.account.standing.settings.remedy)}`,
          },
        ]
  const items = [
    ...unusable,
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
