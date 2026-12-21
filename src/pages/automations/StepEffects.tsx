import { Text } from '@mantine/core'
import { compact } from 'es-toolkit'

import { CodeBlock } from '../../components/CodeBlock.tsx'

interface EffectStep {
  field?: string
  fieldValue?: Record<string, unknown>
  targetAutomationId?: string
  entryVerdict?: string
  recipientIds?: string[]
  notification?: string
}

export function StepEffects({ step }: { step: EffectStep }) {
  return (
    <>
      {step.field ? (
        <Text size="sm">
          {step.fieldValue ? `${step.field}: ${JSON.stringify(step.fieldValue.value)}` : step.field}
        </Text>
      ) : null}
      {step.targetAutomationId ? (
        <Text size="sm">{compact([step.targetAutomationId, step.entryVerdict]).join(' · ')}</Text>
      ) : null}
      {step.recipientIds?.length ? <Text size="sm">{step.recipientIds.join(', ')}</Text> : null}
      {step.notification ? <CodeBlock>{step.notification}</CodeBlock> : null}
    </>
  )
}
