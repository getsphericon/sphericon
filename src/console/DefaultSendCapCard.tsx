import { Alert, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { StaffDefaultSendCap } from '../generated/staff-orval/models.ts'
import {
  getStaffInstanceClearDefaultSendCapMutationOptions,
  getStaffInstanceSetDefaultSendCapMutationOptions,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { SendCapCard } from './SendCapCard.tsx'

// The warning the Instance page shows while no default Send cap is set: every new Workspace then
// starts uncapped.
export function NoDefaultSendCapAlert() {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.console.instance.defaultSendCap.missingTitle)}>
      <Text size="sm">{t(($) => $.console.instance.defaultSendCap.missing)}</Text>
    </Alert>
  )
}

// The default Send cap (ADR 0067): what every Workspace created from now on starts with. A Staff
// member sets, changes or removes it; existing Workspaces keep their own. The page shows this card
// only on an Instance that has Send caps.
export function DefaultSendCapCard({
  defaultSendCap,
  readOnly,
}: {
  defaultSendCap?: StaffDefaultSendCap
  readOnly: boolean
}) {
  const { t } = useTranslation()
  const perDay = defaultSendCap?.perDay
  let summary
  if (perDay === null) {
    summary = t(($) => $.console.instance.defaultSendCap.none)
  } else if (perDay !== undefined) {
    summary = t(($) => $.console.instance.defaultSendCap.value, { perDay })
  }

  return (
    <SendCapCard
      perDay={perDay}
      readOnly={readOnly}
      copy={{
        title: t(($) => $.console.instance.defaultSendCap.title),
        summary,
        description: t(($) => $.console.instance.defaultSendCap.description),
        set: t(($) => $.console.instance.defaultSendCap.set),
        change: t(($) => $.console.instance.defaultSendCap.change),
        remove: t(($) => $.console.instance.defaultSendCap.remove),
        removeTitle: t(($) => $.console.instance.defaultSendCap.removeTitle),
        removeDescription: t(($) => $.console.instance.defaultSendCap.removeDescription),
        formTitle: t(($) => $.console.instance.defaultSendCap.formTitle),
        formDescription: t(($) => $.console.instance.defaultSendCap.formDescription),
        saved: t(($) => $.console.instance.defaultSendCap.saved),
        removed: t(($) => $.console.instance.defaultSendCap.removed),
        unchanged: t(($) => $.console.instance.defaultSendCap.unchanged),
        error: t(($) => $.console.instance.defaultSendCap.error),
      }}
      save={getStaffInstanceSetDefaultSendCapMutationOptions()}
      saveVariables={(data) => ({ data })}
      clear={getStaffInstanceClearDefaultSendCapMutationOptions()}
      clearVariables={undefined}
    />
  )
}
