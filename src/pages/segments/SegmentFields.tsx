import { Input, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConditionBuilder } from '../../components/conditions/ConditionBuilder.tsx'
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
  validators: { onChange: segmentSchema },
  // The builder keeps its own state and reads the Condition it starts from once
  // (ConditionBuilder): a page that gives the form a Condition from elsewhere (the server's answer
  // to a Save) counts it here, and the builder starts again from the form's.
  props: { loads: 0 },
  render: function Render({ form, loads }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()

    return (
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.segments.nameLabel)} withAsterisk />}
        </form.AppField>
        <form.Field name="condition">
          {(field) => (
            <Input.Wrapper
              label={t(($) => $.segments.conditionLabel)}
              description={t(($) => $.segments.conditionHint)}
            >
              <Stack gap="xs">
                <ConditionBuilder
                  key={loads}
                  workspaceId={workspaceId}
                  label={t(($) => $.segments.conditionLabel)}
                  place="segment"
                  initialValue={field.state.value}
                  onChange={field.handleChange}
                />
                <SegmentPreview workspaceId={workspaceId} draft={field.state.value} />
              </Stack>
            </Input.Wrapper>
          )}
        </form.Field>
      </Stack>
    )
  },
})
