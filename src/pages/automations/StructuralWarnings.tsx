import { Alert, Button } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import type {
  AutomationStructuralWarning,
  AutomationWarningSetting,
} from '../../generated/site-orval/models.ts'
import type { FlowStep } from './definition.ts'
import { messageSubject } from './messageSteps.ts'
import { useStepInfo } from './stepKinds.ts'

export function StructuralWarnings({
  warnings,
  steps,
  onOpenStep,
}: {
  warnings: readonly AutomationStructuralWarning[] | undefined
  steps?: readonly FlowStep[]
  onOpenStep?: (id: string) => void
}) {
  const { t } = useTranslation()
  const stepInfo = useStepInfo()
  const messages: Record<AutomationStructuralWarning['code'], string> = {
    purchase_ending_missing: t(($) => $.automations.purchaseEndingWarning.message),
    send_before_wait: t(($) => $.automations.sendBeforeWaitWarning.message),
    repeat_order_skipped: t(($) => $.automations.repeatOrderWarning.message),
  }
  const titles: Record<AutomationWarningSetting, string | undefined> = {
    exitEvents: undefined,
    entryPolicy: t(($) => $.automations.repeatOrderWarning.title),
  }
  return warnings?.map(({ code, setting, stepId }) => {
    const index = steps?.findIndex((step) => step.id === stepId) ?? -1
    const step = steps?.[index]
    if (onOpenStep !== undefined && stepId !== undefined && step === undefined) {
      return null
    }
    const subject = step === undefined ? '' : messageSubject(step)
    const label =
      step === undefined
        ? undefined
        : `${index + 1}. ${stepInfo(step).label}${subject === '' ? '' : `: ${subject}`}`
    const title = setting === undefined ? label : titles[setting]
    return (
      <Alert
        key={stepId === undefined ? code : `${code}:${stepId}`}
        color="yellow"
        icon={<Icon icon={IconAlertTriangle} />}
        title={title}
      >
        {messages[code]}
        {label !== undefined && stepId !== undefined && onOpenStep !== undefined && (
          <Button mt="xs" variant="default" onClick={() => onOpenStep(stepId)}>
            {t(($) => $.automations.sendBeforeWaitWarning.reviewStep, { step: label })}
          </Button>
        )}
      </Alert>
    )
  })
}

export function StructuralWarningsNotice({
  warnings,
  settingsOpen,
  onOpenSettings,
}: {
  warnings: readonly AutomationStructuralWarning[]
  settingsOpen: boolean
  onOpenSettings: () => void
}) {
  const { t } = useTranslation()
  const setting = warnings.find((warning) => warning.setting !== undefined)?.setting
  if (settingsOpen || setting === undefined) {
    return null
  }
  const actions: Record<AutomationWarningSetting, string> = {
    exitEvents: t(($) => $.automations.purchaseEndingWarning.reviewSettings),
    entryPolicy: t(($) => $.automations.repeatOrderWarning.reviewSettings),
  }
  return (
    <>
      <StructuralWarnings warnings={warnings} />
      <Button variant="default" onClick={onOpenSettings}>
        {actions[setting]}
      </Button>
    </>
  )
}
