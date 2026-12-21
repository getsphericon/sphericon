import { EventFilterBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { WeakOpenWarning } from '../../components/conditions/WeakOpenWarning.tsx'
import type { Refusal } from '../../forms/refusals.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import type { EventFilterDraft } from './definition.ts'

// The filter of an Event matcher on the action (ADR 0133), edited with the builder of an Event
// filter: property tests, and on a message's System event what sent it, under and, or and not. It
// shows the filter as the panel holds it, complete or still being typed, and hands back each edit.
export function EventFilterField({
  label,
  action,
  channels,
  value,
  onChange,
  errors,
}: {
  // The filter's name to assistive technology, the label its form shows above it.
  label: string
  action: string
  channels?: ChannelStateChannel[] | undefined
  value: EventFilterDraft
  onChange: (filter: EventFilterDraft) => void
  // What is wrong with the filter, each at its path below it.
  errors: readonly Refusal[]
}) {
  const { workspaceId } = workspaceRoute.useParams()

  return (
    <>
      <WeakOpenWarning test={{ action }} />
      <EventFilterBuilder
        workspaceId={workspaceId}
        label={label}
        action={action}
        {...(channels ? { channels } : {})}
        value={value}
        onChange={onChange}
        errors={errors}
      />
    </>
  )
}
