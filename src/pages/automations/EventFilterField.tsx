import { EventFilterBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { WeakOpenWarning } from '../../components/conditions/WeakOpenWarning.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { draftOf, filterText } from './definition.ts'

// The filter of an Event matcher on the action (ADR 0133), edited with the builder of an Event
// filter: property tests, and on a message's System event what sent it, under and, or and not. It
// shows the filter its text holds, complete or still being typed (draftOf), and hands back the text
// of each edit (filterText).
export function EventFilterField({
  label,
  action,
  text,
  onChange,
}: {
  // The filter's name to assistive technology, the label its form shows above it.
  label: string
  action: string
  text: string
  onChange: (text: string) => void
}) {
  const { workspaceId } = workspaceRoute.useParams()

  return (
    <>
      <WeakOpenWarning test={{ action }} />
      <EventFilterBuilder
        workspaceId={workspaceId}
        label={label}
        action={action}
        value={draftOf(text)}
        onChange={(draft) => onChange(filterText(draft))}
      />
    </>
  )
}
