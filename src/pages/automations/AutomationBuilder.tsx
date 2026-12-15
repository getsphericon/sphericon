import { Alert, Box, Button, Group, Modal, Paper, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { DraftActions } from '../../components/DraftControls.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PostalAddressNotice } from '../../components/PostalAddressNotice.tsx'
import { ReportLink } from '../../components/ResourceLinks.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAutomationReportsGetOptions,
  siteAutomationsPublishMutation,
  siteAutomationsRevertMutation,
  siteAutomationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  EmailBlock,
  MessageStyle,
  SiteAutomationResource,
} from '../../generated/site/types.gen.ts'
import { zName } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useUploadRunning } from '../../hooks/useUploadRunning.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { AutomationHeader } from './AutomationHeader.tsx'
import { canvasFigures } from './canvasFigures.ts'
import { allSteps, forkPaths, holdsKept, storedNames } from './definition.ts'
import type { Flow } from './definition.ts'
import { FailedEnrollments } from './FailedEnrollments.tsx'
import { FlowCanvas } from './FlowCanvas.tsx'
import {
  addPath,
  copyStep,
  insertStep,
  movePath,
  nestedSteps,
  newStep,
  removePath,
  removeStep,
  setAwaitedForm,
  setConversionWindow,
  setUnknownPath,
  updateFork,
  updateStep,
  updateTrigger,
  updateWaitForEvent,
} from './flowEdits.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { useNodeErrors } from './nodeErrors.ts'
import { refusalFields, refusalMessage, refusedNodes } from './refusedNodes.ts'
import type { NodeRefusal } from './refusedNodes.ts'
import { useStepInfo } from './stepKinds.ts'
import { StepPanel } from './StepPanel.tsx'
import type { ForkControls } from './StepPanel.tsx'
import { PanelNode } from './stepValidator.ts'
import { automationSubmission, editedFlow, flowSnapshot, isUnsaved } from './submission.ts'
import { usePublishRefusal } from './usePublishRefusal.tsx'
import { usePublishReview } from './usePublishReview.tsx'
import { useUnknownPaths } from './useUnknownPaths.ts'

// The bar's name, checked as the Save's body checks it; a blank one is refused by the server, under
// the field.
const automationName = z.object({ name: zName })

interface AutomationBuilderProps {
  workspaceId: string
  // The Automation as read (the page's query): its draft, else live version, is what the canvas
  // starts from and a Save writes over.
  automation: SiteAutomationResource
  // The Brand kit's style, which a new email step is written in (ADR 0218), and its footer, which the
  // step starts with (ADR 0255).
  brandStyle: MessageStyle
  brandFooter: EmailBlock[]
}

// AutomationBuilder hosts the flow editor. It edits the draft, or the live version when there is
// none (ADR 0065); a Save writes the draft and leaves the live version alone. The name is edited in
// the bar over the canvas; the canvas draws the version's Step tree (FlowCanvas), and the side
// panel edits what is selected on it: the Trigger, with its exit and goal events, or a Step. Save
// sends the name and the flow together and blocks the editor until it is answered (ADR 0205); the
// Automation it answers is what the canvas holds then. Publish and Revert act on the stored version,
// so they wait while the canvas holds changes; Revert puts the live version on the canvas.
export function AutomationBuilder({
  workspaceId,
  automation,
  brandStyle,
  brandFooter,
}: AutomationBuilderProps) {
  const { t } = useTranslation()
  const path = { workspaceId, id: automation.id }
  // The flow the canvas draws and the panel edits: the canvas's own state (a widget's shape, not
  // the API's), started from the read and put back to the Automation each Save or Revert answers.
  const [flow, setFlow] = useState(() => editedFlow(automation))
  const edit = (change: (current: Flow) => Flow) => setFlow(change)
  // The node whose panel is open.
  const [selected, setSelected] = useState<string | null>(null)
  // A node shows its error once its panel's form changed or a Save was tried, as a field of a
  // TanStack form shows its own on blur or submit (ADR 0205). The canvas keeps the two
  // itself, because only the open node has a form, which unmounts with its panel: the form touches
  // its node through PanelNode (stepValidator.ts). A Save or a Revert that answers resets them, as
  // form.reset does a form's.
  const [touched, setTouched] = useState<ReadonlySet<string>>(new Set())
  const [saveTried, setSaveTried] = useState(false)
  const touch = (id: string) =>
    setTouched((current) => (current.has(id) ? current : new Set([...current, id])))
  const shown = (id: string) => saveTried || touched.has(id)
  // The submit of the open panel's form (PanelNode), which a Save runs to show its errors under its
  // fields.
  const validatorRef = useRef<(() => void) | null>(null)
  const confirm = useConfirmation()
  const stepInfo = useStepInfo()
  // The figures each node and path shows, over the Automation's whole history. They are no part of
  // what is edited: until they are read, or when they cannot be, the canvas shows none.
  const reportQuery = useQuery(
    siteAutomationReportsGetOptions({ path: { workspaceId, automationId: automation.id } }),
  )
  const report = reportQuery.data
  const figures = useMemo(() => (report === undefined ? null : canvasFigures(report)), [report])

  // The body the last Save sent, and the nodes a refusal of it is about, each with the server's
  // message: shown on the node and in its panel until the node is edited or Save is run again.
  const sent = useRef<unknown>(null)
  const [refused, setRefused] = useState<ReadonlyMap<string, NodeRefusal>>(new Map())
  // How many Saves were refused, so that the open panel opens anew to show its refusal.
  const [refusals, setRefusals] = useState(0)
  const unrefuse = (id: string) =>
    setRefused((current) => {
      if (!current.has(id)) {
        return current
      }
      const next = new Map(current)
      next.delete(id)
      return next
    })

  // The bar's name is a form of its own, whose submit is the canvas's Save.
  const form = useAppForm({
    defaultValues: { name: automation.name },
    validators: {
      onDynamic: automationName,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value.name)),
    },
  })

  // The canvas as the Automation a write answered holds it, its name with it.
  const reset = (answered: SiteAutomationResource) => {
    setFlow(editedFlow(answered))
    form.reset({ name: answered.name })
    setTouched(new Set())
    setSaveTried(false)
  }
  const update = useResourceMutation({
    mutation: siteAutomationsUpdateMutation(),
    successMessage: t(($) => $.notifications.automationUpdated),
    errorTitle: t(($) => $.alerts.automationSaveErrorTitle),
    // A refused Save whose errors are each about a node shows them there (docs/standards/ui.md,
    // Errors: under what failed), the first refused node opened; the name's shows under it, and
    // any other failure is a toast.
    handleError: (error) => {
      const nodes = refusedNodes(error, sent.current)
      if (nodes === null) {
        return false
      }
      setRefused(nodes)
      setRefusals((count) => count + 1)
      setSelected(nodes.keys().next().value ?? null)
      return true
    },
    form,
    onDone: reset,
  })
  const publish = useResourceMutation({
    mutation: siteAutomationsPublishMutation(),
    successMessage: t(($) => $.notifications.automationPublished),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    handleError: usePublishRefusal(workspaceId),
  })
  const revert = useResourceMutation({
    mutation: siteAutomationsRevertMutation(),
    successMessage: t(($) => $.notifications.automationReverted),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    onDone: reset,
  })

  const nodeErrors = useNodeErrors(flow)

  // The check a Save runs before it sends: every node is checked, its panel open or not, and shows
  // its error from then on; the open panel's form is submitted, so its fields show theirs; and
  // unless the open node is wrong itself, the first wrong node opens. False when anything is wrong.
  const checkBeforeSending = (): boolean => {
    const invalid = nodeErrors(flow)
    setSaveTried(true)
    validatorRef.current?.()
    const [first] = invalid
    if (first === undefined) {
      return true
    }
    if (!invalid.some((node) => node.id === selected)) {
      setSelected(first.id)
    }
    return false
  }

  // The Save, once the name passed its form: the flow as it stands, unless a part of it is still
  // being typed.
  async function send(name: string) {
    const submission = automationSubmission(name, flow)
    if (submission === null) {
      return
    }
    sent.current = submission.body
    await update.mutateAsync({ path, body: submission.body })
  }

  const onSave = () => {
    setRefused(new Map())
    if (checkBeforeSending()) {
      void submitForm(form)
    }
  }

  const name = useSelector(form.store, (state) => state.values.name)
  const stored = useMemo(() => editedFlow(automation), [automation])
  // Each flow is serialized when it changes: the stored one with the read, the canvas's with an
  // edit, and a keystroke in the name serializes neither.
  const storedSnapshot = useMemo(() => flowSnapshot(stored), [stored])
  const flowShown = useMemo(() => flowSnapshot(flow), [flow])
  const unsaved = isUnsaved(
    { name, snapshot: flowShown },
    { name: automation.name, snapshot: storedSnapshot },
  )
  const writing = update.isPending || publish.isPending || revert.isPending
  // A picture still uploading has no address in its step's message yet: Save and Publish wait.
  const uploading = useUploadRunning()
  const held = writing || uploading
  // A version holding a Step of a kind newer than this editor is shown read-only: no edit and no
  // save could drop it. Publish and Revert act on the stored version, which keeps it. A write in
  // flight blocks the editor until it is answered.
  const kept = holdsKept(flow)
  const editable = !kept && !writing
  const sendsEmail = allSteps(flow.path).some((step) => step.kind === 'email')
  // The Wait for event names stored under their Steps' ids, as the read Automation holds them.
  const names = useMemo(() => storedNames([automation.draft, automation.live]), [automation])
  // The lint's warnings of the saved email steps (ADR 0188): each in its step's panel, and all of
  // them in the confirmation Publish opens first, beside the review of the draft (ADR 0132).
  // Publish acts on the saved flow, which the canvas holds.
  const lint = automation.warnings ?? []
  const publishReview = usePublishReview()

  useUnknownPaths({
    workspaceId,
    flow,
    editable,
    setUnknown: (id, present) => edit((current) => setUnknownPath(current, id, present)),
    confirmRemoval: (branch) =>
      confirm({
        title: t(($) => $.automations.removeUnknownPathTitle),
        description: t(($) => $.automations.removeUnknownPathConfirm, {
          count: branch.unknown?.steps.length ?? 0,
        }),
        confirmLabel: t(($) => $.automations.removeConfirm),
        onConfirm: () => edit((current) => setUnknownPath(current, branch.id, false)),
      }),
  })

  // Removing a single Step or an empty path needs no confirmation (docs/standards/ui.md): it is
  // quickly made again. A fork or a path holding Steps asks first, naming how many go with it.
  const confirmIfSteps = (
    count: number,
    texts: { title: string; description: string },
    onConfirm: () => void,
  ) => {
    if (count === 0) {
      onConfirm()
      return
    }
    confirm({
      ...texts,
      confirmLabel: t(($) => $.automations.removeConfirm),
      onConfirm,
    })
  }
  const removeWithSteps = (count: number, label: string, onConfirm: () => void) =>
    confirmIfSteps(
      count,
      {
        title: t(($) => $.automations.removeWithStepsTitle, { label }),
        description: t(($) => $.automations.removeWithStepsConfirm, { count, label }),
      },
      onConfirm,
    )
  const errors = nodeErrors(flow)
  const errorOf = (id: string): string | null =>
    (shown(id) ? errors.find((node) => node.id === id)?.message : undefined) ??
    refusalMessage(refused.get(id)) ??
    null
  const forks: ForkControls = {
    storedName: (id) => names.get(id),
    onWaitForEvent: (id, draft) => {
      unrefuse(id)
      edit((current) => updateWaitForEvent(current, id, draft))
    },
    // The Event form is never unknown: switching to it removes the unknown path, asking first when
    // the path holds Steps, naming how many go with it.
    onAwaitedForm: (id, awaited) => {
      unrefuse(id)
      const step = allSteps(flow.path).find((s) => s.id === id)
      const unknown = step?.kind === 'wait_for_event' ? step.unknown : null
      const count = awaited === 'event' && unknown !== null ? allSteps(unknown).length : 0
      confirmIfSteps(
        count,
        {
          title: t(($) => $.automations.removeUnknownPathTitle),
          description: t(($) => $.automations.waitForEvent.removeUnknownPathConfirm, { count }),
        },
        () => edit((current) => setAwaitedForm(current, id, awaited)),
      )
    },
    onPaths: (id, patches) => edit((current) => updateFork(current, id, patches)),
    onConversionWindow: (id, days) => edit((current) => setConversionWindow(current, id, days)),
    onAddPath: (id) => edit((current) => addPath(current, id).flow),
    onRemovePath: (id, pathId) => {
      const fork = allSteps(flow.path).find((step) => step.id === id)
      const removed = fork === undefined ? undefined : forkPaths(fork).find((p) => p.id === pathId)
      removeWithSteps(
        removed === undefined ? 0 : allSteps(removed).length,
        t(($) => $.automations.pathLabel),
        () => edit((current) => removePath(current, id, pathId)),
      )
    },
    onMovePath: (id, move) => edit((current) => movePath(current, id, move)),
  }

  // The editor is a full-screen layer over the app rather than a block inside a page: the canvas
  // takes the viewport. Its focus trap is off so the menus it opens, rendered outside, stay usable.
  return (
    <Modal
      opened
      onClose={() => undefined}
      fullScreen
      padding={0}
      withCloseButton={false}
      closeOnEscape={false}
      trapFocus={false}
      transitionProps={{ duration: 0 }}
    >
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog
        dirty={unsaved && !update.isPending}
        message={t(($) => $.automations.leaveMessage)}
      />
      {publishReview.modal}
      <Stack gap={0} h="100dvh">
        <Box p="md">
          <AutomationHeader automation={automation}>
            <ReportLink
              target={{
                to: automationsReportRoute.to,
                params: { workspaceId, automationId: automation.id },
              }}
            />
          </AutomationHeader>
        </Box>
        <Box pos="relative" flex={1} mih={0}>
          <FlowCanvas
            flow={flow}
            editable={editable}
            selected={selected}
            select={setSelected}
            insert={(place, kind) => {
              const step = newStep(kind, brandStyle, brandFooter)
              setFlow(insertStep(flow, place, step))
              setSelected(step.id)
            }}
            remove={(id) => {
              const step = allSteps(flow.path).find((s) => s.id === id)
              removeWithSteps(
                step === undefined ? 0 : nestedSteps(step),
                step === undefined ? '' : stepInfo(step).label,
                () => edit((current) => removeStep(current, id)),
              )
            }}
            addPath={(id) => edit((current) => addPath(current, id).flow)}
            errorOf={errorOf}
            figures={figures}
          />
          <Paper withBorder shadow="sm" p="xs" pos="absolute" top={16} left={16} right={16}>
            <Group justify="space-between" wrap="nowrap">
              <Group wrap="nowrap" flex={1} miw={0}>
                <ButtonLink variant="default" to={automationsRoute.to} params={{ workspaceId }}>
                  {t(($) => $.actions.back)}
                </ButtonLink>
                <form.AppField name="name">
                  {(field) => (
                    <field.TextField
                      aria-label={t(($) => $.automations.nameLabel)}
                      placeholder={t(($) => $.automations.nameLabel)}
                      flex={1}
                      miw={0}
                      maw={320}
                      disabled={!editable}
                    />
                  )}
                </form.AppField>
              </Group>
              <Group wrap="nowrap" flex="none">
                <FailedEnrollments workspaceId={workspaceId} automationId={automation.id} />
                <Button loading={update.isPending} disabled={held || kept} onClick={onSave}>
                  {t(($) => $.actions.save)}
                </Button>
                {/* Publish makes the stored draft live, or resumes an inactive live version
                    (ADR 0065): it waits while the canvas holds changes or a write is pending, and
                    names the revision its review was read on (ADR 0205). */}
                <DraftActions
                  pending={automation.live !== null && automation.draft !== null}
                  publishable={
                    automation.draft !== null ||
                    (automation.live !== null && automation.activityState !== 'active')
                  }
                  publishing={publish.isPending || publishReview.reading}
                  reverting={revert.isPending}
                  disabled={unsaved || held}
                  onPublish={() => {
                    publishReview.review({
                      automationId: automation.id,
                      checks: { flow, warnings: lint },
                      publish: (revision) => publish.mutate({ path, body: { revision } }),
                    })
                  }}
                  onRevert={() => revert.mutate({ path })}
                />
              </Group>
            </Group>
          </Paper>
          {selected !== null && (
            // The open node as its panel's form sees it (stepValidator.ts).
            <PanelNode
              value={{
                shown: shown(selected),
                refusals: refusalFields(refused.get(selected)),
                touch: () => touch(selected),
                validatorRef,
              }}
            >
              <StepPanel
                // The panel's form opens anew on another node, whose form is seeded from that node
                // alone (two Steps of a kind never share its values), and after a Save or a Revert,
                // which put the Automation they answered on the canvas, and after a refused Save, which puts its
                // messages under the fields.
                key={`${selected}:${update.data?.revision}:${revert.data?.revision}:${refusals}`}
                flow={flow}
                selected={selected}
                editable={editable}
                refusal={refused.get(selected) ?? null}
                lint={lint.find((entry) => entry.stepId === selected)?.warnings}
                onTrigger={(patch) => {
                  unrefuse(TRIGGER_NODE_ID)
                  edit((current) => updateTrigger(current, { ...current.trigger, ...patch }))
                }}
                onStep={(step) => {
                  unrefuse(step.id)
                  edit((current) => updateStep(current, step))
                }}
                forks={forks}
                onCopy={(id) => {
                  const copied = copyStep(flow, id)
                  setFlow(copied.flow)
                  setSelected(copied.id)
                }}
                onClose={() => setSelected(null)}
              />
            </PanelNode>
          )}
          <Stack pos="absolute" bottom={16} left={16} maw={420} gap="xs">
            {kept && (
              <Alert color="yellow" title={t(($) => $.automations.keptReadOnlyTitle)}>
                {t(($) => $.automations.keptReadOnly)}
              </Alert>
            )}
            {/* Publish is refused until the Workspace has a postal address (ADR 0156) while the
              flow holds an email step, saved or not. */}
            {sendsEmail && <PostalAddressNotice workspaceId={workspaceId} />}
          </Stack>
        </Box>
      </Stack>
    </Modal>
  )
}
