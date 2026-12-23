import { Autocomplete, NumberInput, Radio, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { numberOrNull } from '../../forms/fieldState.ts'
import {
  EntryCooldownHours as zEntryCooldownHours,
  EntryPolicy as zEntryPolicy,
} from '../../generated/site-orval/forms.ts'
import type { EntryPolicy } from '../../generated/site-orval/models.ts'
import { getSiteEventsPropertyKeysQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf } from '../../utils/bounds.ts'

// The fewest and most whole hours the contract's cooldown holds.
const HOURS = boundsOf(zEntryCooldownHours)

// The Entry policy of the Event Trigger (ADR 0127): whether a contact who enrolled before enrolls
// again once that enrollment ended.
export function EntryPolicyControl({
  value,
  onChange,
  error,
}: {
  value: EntryPolicy
  onChange: (policy: EntryPolicy) => void
  // What the server refused of the policy.
  error?: string | undefined
}) {
  const { t } = useTranslation()
  const labels: Record<EntryPolicy, string> = {
    once: t(($) => $.automations.entryPolicy.once),
    again: t(($) => $.automations.entryPolicy.again),
  }

  return (
    <Radio.Group
      label={t(($) => $.automations.entryPolicyLabel)}
      description={t(($) => $.automations.entryPolicyHint)}
      withBlockChildren
      error={error}
      value={value}
      onChange={onChange}
    >
      <Stack gap="xs">
        {zEntryPolicy.options.map((policy) => (
          <Radio key={policy} value={policy} label={labels[policy]} />
        ))}
      </Stack>
    </Radio.Group>
  )
}

// The cooldown under `again`, in whole hours as the contract takes it; null while blank. The
// Trigger's panel shows it only under `again`, the one policy it applies to.
export function CooldownControl({
  value,
  onChange,
  error,
}: {
  value: number | null
  onChange: (hours: number | null) => void
  // What the server refused of the cooldown.
  error?: string | undefined
}) {
  const { t } = useTranslation()

  return (
    <NumberInput
      label={t(($) => $.automations.cooldownLabel)}
      description={t(($) => $.automations.cooldownHint)}
      error={error}
      min={HOURS.min}
      max={HOURS.max}
      allowDecimal={false}
      allowNegative={false}
      value={value ?? ''}
      onChange={(hours) => onChange(numberOrNull(hours))}
    />
  )
}

// The Enrollment key of the Event Trigger (ADR 0165): a property of the triggering Event, such as
// order_id, by whose value a contact runs one enrollment per value. Property keys have no
// catalogue, so the field takes free text and suggests the keys seen on recent events of the
// Trigger's action, a hint and not a check.
export function EnrollmentKeyControl({
  action,
  value,
  onChange,
  error,
}: {
  action: string
  value: string
  onChange: (key: string) => void
  // What the server refused of the key.
  error?: string | undefined
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const trimmed = action.trim()
  const keys = useQuery({
    ...getSiteEventsPropertyKeysQueryOptions(workspaceId, { action: trimmed }),
    enabled: trimmed !== '',
  })

  return (
    <Autocomplete
      label={t(($) => $.automations.enrollmentKeyLabel)}
      description={t(($) => $.automations.enrollmentKeyHint)}
      data={keys.data?.keys ?? []}
      error={error}
      value={value}
      onChange={onChange}
    />
  )
}
