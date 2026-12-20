import { Input, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConditionField } from '../../components/conditions/ConditionField.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { SegmentPreview } from './SegmentPreview.tsx'
import { blankSegment, segmentSchema } from './segmentSchema.ts'

// The fields of a Segment, which its create page and its edit page both render in a form of their
// own: its name and its Condition. The Condition is held as the builder's draft, the builder's own
// shape (src/components/conditions/condition.ts): a count or a day can be blank while it is typed,
// and the form's schema refuses it until it is complete.
export const SegmentFields = withForm({
  defaultValues: blankSegment,
  validators: { onDynamic: segmentSchema, onSubmitAsync: submitRefusals },
  render: function Render({ form }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()

    return (
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.segments.nameLabel)} withAsterisk />}
        </form.AppField>
        <form.AppField name="condition">
          {(field) => (
            <Input.Wrapper
              withBlockChildren
              label={t(($) => $.segments.conditionLabel)}
              description={t(($) => $.segments.conditionHint)}
              // The hint is about the whole Condition, so it stands under the label, over the
              // builder, as Mantine places a description by default (as the Rule form's Actions do).
              inputWrapperOrder={['label', 'description', 'input', 'error']}
            >
              <Stack gap="xs">
                <ConditionField
                  workspaceId={workspaceId}
                  label={t(($) => $.segments.conditionLabel)}
                  place="segment"
                />
                <SegmentPreview workspaceId={workspaceId} draft={field.state.value} />
              </Stack>
            </Input.Wrapper>
          )}
        </form.AppField>
      </Stack>
    )
  },
})
