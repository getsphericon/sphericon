import { toCondition } from '../../components/conditions/condition.ts'
import type { ConditionDraft } from '../../components/conditions/condition.ts'
import { ConditionPreview } from '../../components/conditions/ConditionPreview.tsx'
import { useBoundField } from '../../forms/useBoundField.ts'

// SegmentPreview counts the active Contacts the Segment's Condition being edited matches, on
// request; a draft the builder has not finished (a blank count, day or key) is not sent.
export function SegmentPreview({ workspaceId }: { workspaceId: string }) {
  const { field } = useBoundField<ConditionDraft>()
  return (
    <ConditionPreview
      workspaceId={workspaceId}
      condition={toCondition(field.state.value, 'segment')}
    />
  )
}
