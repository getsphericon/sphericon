import {
  ActionIcon,
  Alert,
  Box,
  CloseButton,
  Fieldset,
  Group,
  Paper,
  ScrollArea,
  Text,
  Title,
} from '@mantine/core'
import { IconAlertTriangle, IconCopy } from '@tabler/icons-react'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { LintWarnings } from '../../components/LintWarnings.tsx'
import type { AutomationStructuralWarning, LintFinding } from '../../generated/site/types.gen.ts'
import { automationTags } from '../../utils/mergeTags.ts'
import { awaitedBefore, httpBefore, keptWarnings } from './awaitedNames.ts'
import { allSteps, forkPaths } from './definition.ts'
import type {
  AwaitedForm,
  EditedStep,
  Flow,
  FlowPath,
  FlowStep,
  TriggerDraft,
  WaitForEventDraft,
} from './definition.ts'
import { effectBound } from './effectSources.ts'
import type { PathPatch } from './flowEdits.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { BranchForm, SplitForm } from './ForkForms.tsx'
import type { NodeRefusal } from './refusedNodes.ts'
import { StepForm } from './StepForms.tsx'
import { useStepInfo } from './stepKinds.ts'
import { StructuralWarnings } from './StructuralWarnings.tsx'
import { TriggerPanel } from './TriggerPanel.tsx'
import { WaitForEventForm } from './WaitForEventForm.tsx'

// What the panel does to a fork of the id (ForkForms.tsx, WaitForEventForm.tsx), and the name a
// Wait for event is stored with under its id, which is fixed (ADR 0136). Switching what a Wait for
// event awaits (onAwaitedForm) adds or removes its unknown path.
export interface ForkControls {
  storedName: (id: string) => string | undefined
  onWaitForEvent: (id: string, draft: WaitForEventDraft) => void
  onAwaitedForm: (id: string, form: AwaitedForm) => void
  onPaths: (id: string, patches: PathPatch[]) => void
  onConversionWindow: (id: string, days: number | null) => void
  onAddPath: (id: string) => void
  onRemovePath: (id: string, pathId: string) => void
  onMovePath: (id: string, move: { pathId: string; by: -1 | 1 }) => void
}

// The form of the selected Step: its kind's own, a fork's paths, or what an End does.
function StepBody({
  root,
  step,
  onStep,
  forks,
}: {
  root: FlowPath
  step: FlowStep
  onStep: (step: EditedStep) => void
  forks: ForkControls
}) {
  const { t } = useTranslation()
  // A fork's form opens anew when its paths change (added, removed, moved): it holds one field
  // per path, in their order.
  const key = forkPaths(step)
    .map((path) => path.id)
    .join(':')
  const forkProps = {
    onPaths: (patches: PathPatch[]) => forks.onPaths(step.id, patches),
    onConversionWindow: (days: number | null) => forks.onConversionWindow(step.id, days),
    onAddPath: () => forks.onAddPath(step.id),
    onRemovePath: (pathId: string) => forks.onRemovePath(step.id, pathId),
    onMovePath: (pathId: string, by: -1 | 1) => forks.onMovePath(step.id, { pathId, by }),
  }
  if (step.kind === 'kept') {
    return null
  }
  if (step.kind === 'end') {
    return <Text size="sm">{t(($) => $.automations.endNodeDescription)}</Text>
  }
  if (step.kind === 'branch') {
    return <BranchForm key={key} root={root} step={step} {...forkProps} />
  }
  if (step.kind === 'split') {
    return <SplitForm key={key} step={step} {...forkProps} />
  }
  if (step.kind === 'wait_for_event') {
    return (
      <WaitForEventForm
        // It opens anew when what it awaits is switched: the switch is the flow's edit, not its form's.
        key={`${key}:${step.draft.form}`}
        root={root}
        step={step}
        storedName={forks.storedName(step.id)}
        onEdit={(draft) => forks.onWaitForEvent(step.id, draft)}
        onForm={(form) => forks.onAwaitedForm(step.id, form)}
      />
    )
  }
  return (
    <StepForm
      step={step}
      onEdit={onStep}
      bound={
        // A Set field and a Notify bind what their contract admits (effectSources.ts), a message what it can.
        step.kind === 'set_field' || step.kind === 'notify'
          ? effectBound(root, step.id)
          : automationTags(awaitedBefore(root, step.id), httpBefore(root, step.id))
      }
      storedName={forks.storedName(step.id)}
    />
  )
}

// The side panel edits what is selected on the canvas: the Trigger, with its exit and goal events
// and its entry settings, or a Step, in its kind's form. Every edit reaches the flow as it is made.
// A version the editor cannot change, or one an operation is acting on, shows it disabled.
export function StepPanel({
  flow,
  selected,
  editable,
  refusal,
  lint,
  structuralWarnings,
  onTrigger,
  onStep,
  forks,
  onCopy,
  onClose,
}: {
  flow: Flow
  selected: string
  editable: boolean
  // Why the last Save was refused over what is selected: the refusal, and the server's message about
  // what is selected.
  refusal: NodeRefusal | null
  // The lint's warnings of what is selected as it was last saved (ADR 0188), when it has any.
  lint?: LintFinding[] | undefined
  structuralWarnings?: AutomationStructuralWarning[] | undefined
  onTrigger: (patch: Partial<TriggerDraft>) => void
  onStep: (step: EditedStep) => void
  forks: ForkControls
  onCopy: (id: string) => void
  onClose: () => void
}) {
  const { t } = useTranslation()
  const info = useStepInfo()
  const warnings = useMemo(() => keptWarnings(flow.path), [flow])
  const step = allSteps(flow.path).find((candidate) => candidate.id === selected)
  const unpassed = step === undefined ? undefined : warnings.get(step.id)
  if (selected !== TRIGGER_NODE_ID && step === undefined) {
    return null
  }
  const title = step === undefined ? t(($) => $.automations.stepTrigger) : info(step).label

  return (
    <Paper
      withBorder
      shadow="sm"
      pos="absolute"
      top={88}
      right={16}
      bottom={16}
      w={{ base: 'calc(100% - 32px)', sm: 420 }}
      p="md"
      component="section"
      aria-label={title}
    >
      <ScrollArea h="100%" scrollFade="y">
        <Group justify="space-between" wrap="nowrap" mb="md">
          <Title order={4}>{title}</Title>
          <Group gap="xs" wrap="nowrap">
            {/* An End is its path's last Step: a copy after it would never run. */}
            {editable && step !== undefined && step.kind !== 'kept' && step.kind !== 'end' && (
              <ActionIcon
                variant="subtle"
                color="gray"
                aria-label={t(($) => $.automations.copyStep)}
                onClick={() => onCopy(step.id)}
              >
                <IconCopy size={16} />
              </ActionIcon>
            )}
            <CloseButton aria-label={t(($) => $.automations.closePanel)} onClick={onClose} />
          </Group>
        </Group>
        {refusal !== null && refusal.message !== null && (
          <Box mb="md">
            <ApiErrorAlert
              error={refusal.error}
              title={t(($) => $.alerts.automationSaveErrorTitle)}
              message={refusal.message}
            />
          </Box>
        )}
        {/* A warning refuses nothing: the Step saves and runs, reading the name as empty where no
            copy is kept (ADR 0136). */}
        {unpassed !== undefined && (
          <Alert
            mb="md"
            color="orange"
            icon={<IconAlertTriangle size={16} />}
            title={t(($) => $.automations.awaitedWarning.title)}
          >
            {t(($) => $.automations.awaitedWarning.panel, {
              count: unpassed.length,
              names: unpassed.join(', '),
            })}
          </Alert>
        )}
        {lint !== undefined && lint.length > 0 && (
          <Box mb="md">
            <LintWarnings warnings={lint} />
          </Box>
        )}
        {step !== undefined && (
          <StructuralWarnings
            warnings={structuralWarnings?.filter(({ stepId }) => stepId === step.id)}
          />
        )}
        <Fieldset disabled={!editable} variant="unstyled" m={0} miw={0}>
          {step === undefined ? (
            <TriggerPanel
              trigger={flow.trigger}
              structuralWarnings={structuralWarnings?.filter(({ stepId }) => stepId === undefined)}
              onEdit={onTrigger}
            />
          ) : (
            <StepBody root={flow.path} step={step} onStep={onStep} forks={forks} />
          )}
        </Fieldset>
      </ScrollArea>
    </Paper>
  )
}
