import { Autocomplete } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { EventActionOption } from '../../components/EventActionName.tsx'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'
import { useTriggerEventGroups } from './triggerEvents.ts'

// The Trigger's action is any Event action a Workspace records, so the field takes free text and
// offers the built-in events and the Workspace's own as suggestions.
export function TriggerControl({
  value,
  onChange,
  error,
}: {
  value: string
  onChange: (action: string) => void
  // What the server refused of the event.
  error?: string | undefined
}) {
  const { t } = useTranslation()
  const actionFilter = useEventActionFilter()
  const events = useTriggerEventGroups()

  return (
    <Autocomplete
      label={t(($) => $.automations.triggerLabel)}
      description={t(($) => $.automations.triggerHint)}
      data={events}
      renderOption={({ option }) => <EventActionOption action={option.value} />}
      filter={actionFilter}
      value={value}
      error={error}
      onChange={(action) => onChange(action.trim())}
    />
  )
}
