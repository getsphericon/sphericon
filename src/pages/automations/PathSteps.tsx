import { List, Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useFormat } from '../../hooks/useFormat.ts'
import { useStepKindLabel } from './stepKinds.ts'

interface PathStep {
  stepId: string
  kind: string
  reachedAt: string
  dueAt?: string
  wentOn?: string
  pathId?: string
  branchOutcomes?: Record<string, string>
}

export function PathSteps<S extends PathStep>({
  steps,
  details,
}: {
  steps: readonly S[]
  details: (step: S) => ReactNode
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatZonedDateTime } = useFormat()
  const kindLabel = useStepKindLabel()
  if (steps.length === 0) {
    return <Text c="dimmed">{t(($) => $.automations.timelineEmpty)}</Text>
  }
  return (
    <List type="ordered" spacing="md">
      {steps.map((step) => (
        <List.Item key={step.stepId}>
          <Stack gap={4}>
            <Text variant="strong" size="sm">
              {kindLabel(step.kind)}
            </Text>
            <Text size="sm" c="dimmed">
              {formatDateTime(step.reachedAt)}
            </Text>
            {step.dueAt ? (
              <Text size="sm">
                {t(($) => $.automations.waitingUntil)} {formatZonedDateTime(step.dueAt)}
              </Text>
            ) : null}
            {step.wentOn ? (
              <Text size="sm">
                {t(($) => $.automations.timelineWentOn, { reason: step.wentOn })}
              </Text>
            ) : null}
            {step.pathId ? (
              <Text size="sm">{t(($) => $.automations.timelinePath, { path: step.pathId })}</Text>
            ) : null}
            {Object.entries(step.branchOutcomes ?? {}).map(([path, outcome]) => (
              <Text size="sm" key={path}>{`${path} · ${outcome}`}</Text>
            ))}
            {details(step)}
          </Stack>
        </List.Item>
      ))}
    </List>
  )
}
