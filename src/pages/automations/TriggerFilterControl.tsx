import { Input } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { EventFilterField } from '../../components/matcher/EventFilterField.tsx'
import type { EventFilterDraft } from '../../components/matcher/matcherDraft.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { useFilterErrors } from './useFilterErrors.ts'

// The Trigger's filter on the Event's own properties (ADR 0133), edited with the Event filter field.
// The flow holds it as the builder leaves it: a filter still being typed shows as it was left when
// the panel opens again, and is refused at the Save until it is complete.
export function TriggerFilterControl({
  action,
  channels,
  value,
  onChange,
}: {
  action: string
  channels?: ChannelStateChannel[] | undefined
  value: EventFilterDraft
  onChange: (filter: EventFilterDraft) => void
}) {
  const { t } = useTranslation()
  const errorsOf = useFilterErrors()

  return (
    <Input.Wrapper
      withBlockChildren
      label={t(($) => $.automations.triggerFilterLabel)}
      description={t(($) => $.automations.triggerFilterHint)}
    >
      <EventFilterField
        label={t(($) => $.automations.triggerFilterLabel)}
        action={action}
        channels={channels}
        value={value}
        onChange={onChange}
        errors={errorsOf({ action, filter: value }, 'filter')}
      />
    </Input.Wrapper>
  )
}
