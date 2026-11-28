import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { allSteps } from './definition.ts'
import type { Flow } from './definition.ts'
import { useStepInfo } from './stepKinds.ts'
import { namedStepWarnings } from './stepWarnings.ts'

// PublishReview lists the warnings of the email steps Publish arms, each step's under its name,
// with Publish and Cancel.
export function PublishReview({
  flow,
  warnings,
  onCancel,
  onConfirm,
}: {
  flow: Flow
  warnings: AutomationStepWarnings[]
  onCancel: () => void
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  const info = useStepInfo()
  const named = namedStepWarnings(allSteps(flow.path), warnings, {
    kind: (step) => info(step).label,
    fallback: t(($) => $.automations.stepEmail),
  })

  return (
    <Stack>
      <Text size="sm">{t(($) => $.automations.publishReview.description)}</Text>
      {named.map((entry) => (
        <LintWarnings key={entry.stepId} title={entry.label} warnings={entry.warnings} />
      ))}
      <Group justify="flex-end">
        <Button variant="default" onClick={onCancel}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button onClick={onConfirm}>{t(($) => $.draft.publish)}</Button>
      </Group>
    </Stack>
  )
}
