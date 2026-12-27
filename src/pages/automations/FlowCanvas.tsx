import {
  ActionIcon,
  Box,
  Group,
  Menu,
  Paper,
  Text,
  ThemeIcon,
  UnstyledButton,
  useComputedColorScheme,
} from '@mantine/core'
import { IconAlertCircle, IconAlertTriangle, IconPlus, IconTrash } from '@tabler/icons-react'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import { Background, Handle, Position, ReactFlow } from '@xyflow/react'
import type { NodeProps } from '@xyflow/react'
import { createContext, use, useMemo } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PathComparisonMark } from '../../components/PathComparisonFigure.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { keptWarnings } from './awaitedNames.ts'
import type { CanvasFigures } from './canvasFigures.ts'
import { sendsMessage } from './definition.ts'
import type { Flow, FlowStep, InsertedKind } from './definition.ts'
import type { Place } from './flowEdits.ts'
import { layoutFlow, TRIGGER_NODE_ID } from './flowLayout.ts'
import type { InsertNode, PathNode, PathRole, StepNode } from './flowLayout.ts'
import { canAddPath } from './forkRules.ts'
import { insertableKinds, TRIGGER_ICON, useStepInfo, useStepKinds } from './stepKinds.ts'

// What the nodes of the canvas do: they select what the side panel edits, insert a Step at their
// place, remove theirs and add a path to a fork. Nothing on the canvas edits the flow but through
// these. `errorOf` is the error a node shows once its panel's form changed or a Save was tried.
// `figures` are the report's, null until it is read: the nodes show none then.
interface CanvasControls {
  flow: Flow
  editable: boolean
  selected: string | null
  select: (id: string) => void
  insert: (place: Place, kind: InsertedKind) => void
  remove: (id: string) => void
  addPath: (forkId: string) => void
  errorOf: (id: string) => string | null
  figures: CanvasFigures | null
}

// What the nodes read beside the controls: by Step id, the names of the Wait for events a Step reads
// that not every path before it passes (keptWarnings).
type CanvasContext = CanvasControls & { warnings: Map<string, string[]> }

const Controls = createContext<CanvasContext | null>(null)

function useControls(): CanvasContext {
  const controls = use(Controls)
  if (controls === null) {
    throw new Error('A canvas node is rendered outside the canvas')
  }
  return controls
}

// A node's edges attach at its top and bottom; none is drawn or connected by hand.
function Handles() {
  return (
    <>
      <Handle type="target" position={Position.Top} isConnectable={false} />
      <Handle type="source" position={Position.Bottom} isConnectable={false} />
    </>
  )
}

// The line under a node's kind: what is wrong with it, else what it should be warned of, else its
// detail.
function StatusLine({
  error,
  warning,
  detail,
}: {
  error: string | null
  warning: string | null
  detail: string
}) {
  if (error !== null) {
    return (
      <Group gap={4} wrap="nowrap">
        <Icon icon={IconAlertCircle} color="var(--mantine-color-error)" />
        <Text size="xs" c="red" truncate>
          {error}
        </Text>
      </Group>
    )
  }
  if (warning !== null) {
    return (
      <Group gap={4} wrap="nowrap">
        <Icon icon={IconAlertTriangle} color="var(--mantine-color-orange-filled)" />
        <Text size="xs" c="orange" truncate>
          {warning}
        </Text>
      </Group>
    )
  }
  return detail === '' ? null : (
    <Text size="xs" c="dimmed" truncate>
      {detail}
    </Text>
  )
}

// The box of the Trigger and of a Step: its icon, its kind, what it says beside it and its figures
// from the report. A click opens it in the side panel.
function NodeBox({
  id,
  icon: NodeIcon,
  label,
  detail,
  error = null,
  warning = null,
  figures = null,
  children,
}: {
  id: string
  icon: TablerIcon
  label: string
  detail: string
  // What is wrong with it, shown in place of the detail; else what it should be warned of, which
  // refuses nothing.
  error?: string | null
  warning?: string | null
  figures?: string | null
  children?: ReactNode
}) {
  const { selected, select } = useControls()
  return (
    <Paper
      withBorder
      shadow={selected === id ? 'md' : 'xs'}
      w="100%"
      h="100%"
      px="sm"
      bd={selected === id ? '2px solid var(--mantine-primary-color-filled)' : undefined}
    >
      <Group h="100%" wrap="nowrap" gap="xs">
        <UnstyledButton flex={1} miw={0} h="100%" onClick={() => select(id)}>
          <Group wrap="nowrap" gap="sm">
            <ThemeIcon variant="light" size="lg">
              <Icon icon={NodeIcon} size={20} />
            </ThemeIcon>
            <Box miw={0}>
              <Text size="sm" variant="strong" truncate>
                {label}
              </Text>
              <StatusLine error={error} warning={warning} detail={detail} />
              {figures !== null && (
                <Text size="xs" c="dimmed" truncate>
                  {figures}
                </Text>
              )}
            </Box>
          </Group>
        </UnstyledButton>
        {children}
      </Group>
    </Paper>
  )
}

// What the Trigger node says beside its kind: the event, or the date it enrolls on.
function useTriggerDetail(): string {
  const { t } = useTranslation()
  const { flow } = useControls()
  const { trigger } = flow
  if (trigger.kind === 'event') {
    return trigger.action
  }
  const { field } = trigger.date
  if (field === null) {
    return ''
  }
  return field.kind === 'birthday' ? t(($) => $.automations.date.birthday) : field.key
}

function TriggerNodeView() {
  const { t } = useTranslation()
  const { errorOf } = useControls()
  return (
    <>
      <NodeBox
        id={TRIGGER_NODE_ID}
        icon={TRIGGER_ICON}
        label={t(($) => $.automations.stepTrigger)}
        detail={useTriggerDetail()}
        error={errorOf(TRIGGER_NODE_ID)}
      />
      <Handle type="source" position={Position.Bottom} isConnectable={false} />
    </>
  )
}

// What a Step's node says beside its kind: an email's subject, a tag step's Tag, a Split's
// weights, the local time a Wait until waits for, a Wait for event's name.
function stepDetail(step: FlowStep): string {
  switch (step.kind) {
    case 'email':
      return step.draft.subject
    case 'apply_tag':
    case 'remove_tag':
      return step.draft.tag
    case 'telegram':
    case 'sms':
    case 'notify':
      return step.draft.text
    case 'whatsapp':
      return step.draft.content.templateName
    case 'set_field':
      return step.draft.field
    case 'split':
      return step.paths.map((path) => `${path.weight ?? '?'}%`).join(' / ')
    case 'wait_until':
      return step.draft.form === 'date' ? step.draft.date.localTime : step.draft.timeOfDay.localTime
    case 'wait_for_event':
      return step.draft.name
    case 'http':
    case 'enroll':
    case 'record_opt_out':
    case 'wait':
    case 'branch':
    case 'end':
    case 'kept':
      break
  }
  return ''
}

// What a send Step sent and skipped, and what a Step that sends nothing did and skipped, by its id
// over every version that had it; nothing for the other Steps, or before the report is read.
function useStepFigures(step: FlowStep): string | null {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { figures } = useControls()
  if (figures === null) {
    return null
  }
  if (sendsMessage(step)) {
    const { sent, skipped } = figures.step(step.id, step.kind)
    return t(($) => $.automations.nodeFigures, {
      sent: formatNumber(sent),
      skipped: formatNumber(skipped),
    })
  }
  switch (step.kind) {
    case 'set_field':
    case 'notify':
    case 'enroll':
    case 'record_opt_out': {
      const { done, skipped } = figures.effect(step.id)
      return t(($) => $.automations.nodeEffectFigures, {
        done: formatNumber(done),
        skipped: formatNumber(skipped),
      })
    }
    case 'apply_tag':
    case 'branch':
    case 'end':
    case 'http':
    case 'kept':
    case 'remove_tag':
    case 'split':
    case 'wait':
    case 'wait_for_event':
    case 'wait_until':
      return null
  }
  throw new Error('Unexpected Step', { cause: step satisfies never })
}

function StepNodeView({ data: { step } }: NodeProps<StepNode>) {
  const { t } = useTranslation()
  const { editable, remove, addPath, errorOf, warnings } = useControls()
  const unpassed = warnings.get(step.id)
  const info = useStepInfo()(step)
  const figures = useStepFigures(step)
  // A person adds paths to a Branch and a Split; a Wait for event's paths are its own.
  const fork = step.kind === 'branch' || step.kind === 'split' ? step : null
  return (
    <>
      <Handles />
      <NodeBox
        id={step.id}
        icon={info.icon}
        label={info.label}
        detail={stepDetail(step)}
        error={errorOf(step.id)}
        warning={
          unpassed === undefined
            ? null
            : t(($) => $.automations.awaitedWarning.node, { names: unpassed })
        }
        figures={figures}
      >
        {editable && fork !== null && (
          <ActionIcon
            variant="subtle"
            color="gray"
            aria-label={t(($) => $.automations.addPath)}
            disabled={!canAddPath(fork)}
            onClick={(event) => {
              event.stopPropagation()
              addPath(fork.id)
            }}
          >
            <Icon icon={IconPlus} />
          </ActionIcon>
        )}
        {/* Removing a single Step needs no confirmation (docs/standards/ui.md): it is quickly
            made again. A fork whose paths hold Steps asks first (remove). */}
        {editable && step.kind !== 'kept' && (
          <ActionIcon
            variant="subtle"
            color="gray"
            aria-label={t(($) => $.automations.removeStep)}
            onClick={(event) => {
              // The node's own click opens it; removing it must not.
              event.stopPropagation()
              remove(step.id)
            }}
          >
            <Icon icon={IconTrash} />
          </ActionIcon>
        )}
      </NodeBox>
    </>
  )
}

// What heads a path of a fork: its place among the Branch's Conditions, `otherwise`, the unknown
// path, a Split's path and its weight, or a Wait for event's `arrived` or `timedOut`.
function usePathLabel(): (role: PathRole) => string {
  const { t } = useTranslation()
  return (role) => {
    switch (role.kind) {
      case 'condition':
        return t(($) => $.automations.pathNumbered, { number: role.index + 1 })
      case 'otherwise':
        return t(($) => $.automations.pathOtherwise)
      case 'unknown':
        return t(($) => $.automations.pathUnknown)
      case 'arrived':
        return t(($) => $.automations.pathArrived)
      case 'timedOut':
        return t(($) => $.automations.pathTimedOut)
      case 'weight':
      default:
        return t(($) => $.automations.pathWeighted, {
          number: role.index + 1,
          weight: role.weight ?? '?',
        })
    }
  }
}

// The head of a fork's path, under the fork: what heads it and, once the report is read, the
// Enrollments that took it and those among them that reached the goal. A click opens the fork in
// the side panel.
function PathNodeView({ data: { fork, pathId, role } }: NodeProps<PathNode>) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { select, figures } = useControls()
  const label = usePathLabel()(role)
  const counts = figures?.path(fork.id, pathId) ?? null
  return (
    <>
      <Handles />
      <Paper withBorder radius="xl" w="100%" h="100%" px="sm">
        <UnstyledButton w="100%" h="100%" onClick={() => select(fork.id)}>
          <Group gap={4} justify="center" wrap="nowrap">
            <Text size="xs" variant="strong" ta="center" truncate>
              {label}
            </Text>
            {counts?.comparison ? <PathComparisonMark comparison={counts.comparison} /> : null}
          </Group>
          {counts !== null && (
            <Text size="xs" c="dimmed" ta="center" truncate>
              {t(($) => $.automations.pathFigures, {
                enrollments: formatNumber(counts.enrollments),
                goalReached: formatNumber(counts.goalReached),
              })}
            </Text>
          )}
        </UnstyledButton>
      </Paper>
    </>
  )
}

// An insertion point on an edge or in an empty path: it offers each kind of Step, and puts the one
// chosen there. An End is offered only at the end of a path. It is named by its place: before the
// Step it precedes, or at the end of its path.
function InsertNodeView({ data: { path, at, end, before, head } }: NodeProps<InsertNode>) {
  const { t } = useTranslation()
  const { editable, insert } = useControls()
  const kinds = insertableKinds(useStepKinds(), end)
  const infoOf = useStepInfo()
  const pathLabel = usePathLabel()
  let name: string = t(($) => $.automations.insertStepAtEnd)
  if (before !== null) {
    name = t(($) => $.automations.insertStepBefore, { step: infoOf(before).label })
  } else if (head !== null) {
    name = t(($) => $.automations.insertStepAtEndOf, { path: pathLabel(head.role) })
  }
  return (
    <>
      <Handles />
      {editable && (
        <Menu position="right-start">
          <Menu.Target>
            <ActionIcon variant="default" radius="xl" aria-label={name}>
              <Icon icon={IconPlus} />
            </ActionIcon>
          </Menu.Target>
          <Menu.Dropdown>
            {kinds.map(({ kind, label, icon: KindIcon }) => (
              <Menu.Item
                key={kind}
                leftSection={<Icon icon={KindIcon} />}
                onClick={() => insert({ path, at }, kind)}
              >
                {label}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      )}
    </>
  )
}

// Stable references: the canvas re-registers its node kinds when this object changes.
const nodeTypes = {
  trigger: TriggerNodeView,
  step: StepNodeView,
  path: PathNodeView,
  insert: InsertNodeView,
}

// FlowCanvas draws the flow top to bottom, laid out anew on every change (flowLayout.ts). Its nodes
// are neither dragged nor connected: the canvas cannot hold a shape the server would refuse.
export function FlowCanvas(controls: CanvasControls) {
  const { flow } = controls
  const infoOf = useStepInfo()
  const { nodes: drawn, edges } = useMemo(() => layoutFlow(flow), [flow])
  // A Step's node is a group named as it reads, so its buttons (Remove step) are told apart from
  // the other nodes'. The canvas gives a node no role while nodes are not focusable.
  const nodes = useMemo(
    () =>
      drawn.map((node) =>
        node.type === 'step'
          ? { ...node, ariaRole: 'group' as const, ariaLabel: infoOf(node.data.step).label }
          : node,
      ),
    [drawn, infoOf],
  )
  const warnings = useMemo(() => keptWarnings(flow.path), [flow])
  const scheme = useComputedColorScheme('light', { getInitialValueInEffect: true })

  return (
    <Controls value={{ ...controls, warnings }}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        forceColorMode={scheme}
        nodesDraggable={false}
        nodesConnectable={false}
        nodesFocusable={false}
        edgesFocusable={false}
        elementsSelectable={false}
        deleteKeyCode={null}
        // A click on the Trigger or a Step opens it in the side panel, one on a path's head its
        // fork; an insertion point is no node to open.
        onNodeClick={(_, node) => {
          if (node.type === 'path') {
            controls.select(node.data.fork.id)
          } else if (node.type !== 'insert') {
            controls.select(node.id)
          }
        }}
        fitView
        fitViewOptions={{ maxZoom: 1 }}
      >
        <Background />
      </ReactFlow>
    </Controls>
  )
}
