import { Input, SegmentedControl, Stack } from '@mantine/core'
import { useContext } from 'react'
import { useTranslation } from 'react-i18next'

import {
  DateTriggerInput as zDateTriggerInput,
  EventTriggerInput as zEventTriggerInput,
  SegmentTriggerInput as zSegmentTriggerInput,
} from '../../generated/site-orval/forms.ts'
import type {
  AutomationStructuralWarning,
  AutomationTriggerInput,
} from '../../generated/site-orval/models.ts'
import type { TriggerDraft } from './definition.ts'
import { ExitEventsControl, GoalEventControl } from './EndEventControls.tsx'
import { CooldownControl, EnrollmentKeyControl, EntryPolicyControl } from './EntryControls.tsx'
import { DateOccurrenceForm } from './MomentForms.tsx'
import { SegmentTriggerControl } from './SegmentTriggerControl.tsx'
import { PanelNode } from './stepValidator.ts'
import { StructuralWarnings } from './StructuralWarnings.tsx'
import { TriggerControl } from './TriggerControl.tsx'
import { TriggerFilterControl } from './TriggerFilterControl.tsx'
import { useControlError } from './useFilterErrors.ts'

// The kinds of Trigger, in the contract's order.
const TRIGGER_KINDS = [
  ...zEventTriggerInput.shape.kind.options,
  ...zDateTriggerInput.shape.kind.options,
  ...zSegmentTriggerInput.shape.kind.options,
]

// The Trigger node's panel: what enrolls a contact, an Event or a date. An Event Trigger has the
// event and its filter (ADR 0133), the Entry policy and its cooldown (ADR 0127) and the Enrollment
// key (ADR 0165); a date Trigger (ADR 0126) has the date form, the Wait until's, and none of those.
// Either has the exit and goal events (#751). Each control writes its part of the Trigger into the
// flow as it changes, and says so (PanelNode's `edited`) so that the part's refusal goes; each
// takes the refusal of its own part by the name the body holds it under (useControlError). The date
// form is a form, and takes the refusals of its own fields: not the exit and goal events', which
// are the controls'.
export function TriggerPanel({
  trigger,
  structuralWarnings,
  onEdit,
}: {
  trigger: TriggerDraft
  structuralWarnings?: AutomationStructuralWarning[] | undefined
  onEdit: (patch: Partial<TriggerDraft>) => void
}) {
  const { t } = useTranslation()
  const panel = useContext(PanelNode)
  const errorOf = useControlError()
  // A control's edit: the part of the body it is about, and what it writes.
  const change = (part: string | null, patch: Partial<TriggerDraft>) => {
    panel.edited(part)
    onEdit(patch)
  }
  const dateRefusals = Object.fromEntries(
    Object.entries(panel.refusals).filter(([name]) => !/^(exitEvents|goalEvent)\b/.test(name)),
  )
  const kinds: Record<AutomationTriggerInput['kind'], string> = {
    event: t(($) => $.automations.triggerKind.event),
    date: t(($) => $.automations.triggerKind.date),
    segment: t(($) => $.automations.triggerKind.segment),
  }

  return (
    <Stack>
      <Input.Wrapper withBlockChildren label={t(($) => $.automations.triggerKindLabel)}>
        <SegmentedControl
          display="flex"
          data={TRIGGER_KINDS.map((kind) => ({ value: kind, label: kinds[kind] }))}
          value={trigger.kind}
          onChange={(picked) => {
            const kind = TRIGGER_KINDS.find((candidate) => candidate === picked)
            if (kind !== undefined) {
              change(null, { kind })
            }
          }}
        />
      </Input.Wrapper>
      {trigger.kind === 'date' && (
        <PanelNode value={{ ...panel, refusals: dateRefusals }}>
          <DateOccurrenceForm value={trigger.date} onChange={(date) => onEdit({ date })} />
        </PanelNode>
      )}
      {trigger.kind === 'segment' && (
        <SegmentTriggerControl
          segment={trigger.segment}
          live={trigger.liveSegment}
          onChange={(segment) =>
            change('segmentId', segment ? { segment } : { segment: undefined })
          }
        />
      )}
      {trigger.kind === 'event' && (
        <>
          <TriggerControl
            value={trigger.action}
            channels={trigger.channels}
            channelsError={errorOf('selection.channels')}
            error={errorOf('selection.action')}
            onChange={(action) => change('selection', { action, channels: undefined })}
            onChannelsChange={(channels) =>
              change('selection', { channels: channels.length > 0 ? channels : undefined })
            }
          />
          <TriggerFilterControl
            action={trigger.action}
            channels={trigger.channels}
            value={trigger.filter}
            onChange={(filter) => change('filter', { filter })}
          />
        </>
      )}
      {trigger.kind !== 'date' && (
        <>
          <EntryPolicyControl
            value={trigger.entryPolicy}
            error={errorOf('entryPolicy')}
            onChange={(entryPolicy) => change('entryPolicy', { entryPolicy })}
          />
          {/* The cooldown applies under `again` alone (ADR 0127). */}
          {trigger.entryPolicy === 'again' && (
            <CooldownControl
              value={trigger.cooldownHours}
              error={errorOf('cooldownHours')}
              onChange={(cooldownHours) => change('cooldownHours', { cooldownHours })}
            />
          )}
        </>
      )}
      {trigger.kind === 'event' && (
        <>
          <EnrollmentKeyControl
            action={trigger.action}
            value={trigger.enrollmentKey}
            error={errorOf('enrollmentKey')}
            onChange={(enrollmentKey) => change('enrollmentKey', { enrollmentKey })}
          />
          <StructuralWarnings
            warnings={structuralWarnings?.filter(({ setting }) => setting === 'entryPolicy')}
          />
        </>
      )}
      <StructuralWarnings
        warnings={structuralWarnings?.filter(({ setting }) => setting === 'exitEvents')}
      />
      <ExitEventsControl
        value={trigger.exits}
        onChange={(exits) => change('exitEvents', { exits })}
      />
      <GoalEventControl value={trigger.goal} onChange={(goal) => change('goalEvent', { goal })} />
    </Stack>
  )
}
