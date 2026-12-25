import { Flex, Input, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConditionField } from '../../components/conditions/ConditionField.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import type { SegmentCondition } from '../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { SegmentMatch } from './SegmentMatch.tsx'
import { blankSegment, segmentSchema } from './segmentSchema.ts'

interface SegmentFieldsProps {
  // The stored Condition of an edit, which the match compares the edited one with.
  saved: SegmentCondition | undefined
}

const fieldsProps: SegmentFieldsProps = { saved: undefined }

// The fields of a Segment, which its create page and its edit page both render in a form of their
// own: its name and its Condition, with whom the Condition matches beside them. The Condition is
// held as the builder's draft, the builder's own shape (src/components/conditions/condition.ts): a
// count or a day can be blank while it is typed, and the form's schema refuses it until it is
// complete.
export const SegmentFields = withForm({
  defaultValues: blankSegment,
  validators: { onDynamic: segmentSchema, onSubmitAsync: submitRefusals },
  props: fieldsProps,
  render: function Render({ form, saved }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()

    return (
      // The Condition's field holds both columns: its builder and its match read the same draft.
      <form.AppField name="condition">
        {() => (
          <Flex direction={{ base: 'column', lg: 'row' }} align={{ lg: 'flex-start' }} gap="md">
            <Stack flex={{ base: 'none', lg: 1 }} miw={0}>
              <form.AppField name="name">
                {(field) => <field.TextField label={t(($) => $.segments.nameLabel)} withAsterisk />}
              </form.AppField>
              <Input.Wrapper
                withBlockChildren
                label={t(($) => $.segments.conditionLabel)}
                description={t(($) => $.segments.conditionHint)}
                // The hint is about the whole Condition, so it stands under the label, over the
                // builder, as Mantine places a description by default (as the Rule form's Actions do).
                inputWrapperOrder={['label', 'description', 'input', 'error']}
              >
                <ConditionField
                  workspaceId={workspaceId}
                  label={t(($) => $.segments.conditionLabel)}
                  place="segment"
                />
              </Input.Wrapper>
            </Stack>
            <SegmentMatch workspaceId={workspaceId} saved={saved} />
          </Flex>
        )}
      </form.AppField>
    )
  },
})
