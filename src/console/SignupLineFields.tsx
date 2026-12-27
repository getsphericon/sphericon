import { Card, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { SignupLine } from '../components/SignupLine.tsx'
import { withFieldGroup } from '../forms/useAppForm.ts'

// The line of a Sign-up item (ADR 0407), of a new one and of one being changed, with the line under
// it as people will see it.
export const SignupLineFields = withFieldGroup({
  defaultValues: { line: '' },
  render: function Render({ group }) {
    const { t } = useTranslation()
    const line = useSelector(group.store, (state) => state.values.line)
    return (
      <>
        <group.AppField name="line">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.console.signupItems.line.label)}
              description={t(($) => $.console.signupItems.line.description)}
              autosize
              minRows={2}
            />
          )}
        </group.AppField>
        {line.trim() === '' ? null : (
          <Card withBorder>
            <Text size="xs" c="dimmed" mb="xs">
              {t(($) => $.console.signupItems.line.preview)}
            </Text>
            <Text size="sm">
              <SignupLine line={line} />
            </Text>
          </Card>
        )}
      </>
    )
  },
})
