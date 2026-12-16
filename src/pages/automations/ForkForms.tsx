import { ActionIcon, Box, Button, Fieldset, Group, Stack, Text } from '@mantine/core'
import type { ActionIconProps } from '@mantine/core'
import { IconArrowDown, IconArrowUp, IconPlus, IconTrash } from '@tabler/icons-react'
import { useContext, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { messageFields, propertySourceFields } from '../../components/conditions/branchFields.ts'
import { awaitedFieldId, httpFieldId } from '../../components/conditions/condition.ts'
import { ConditionField } from '../../components/conditions/ConditionField.tsx'
import { zSplitPathInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf } from '../../utils/bounds.ts'
import { awaitedBefore, httpBefore } from './awaitedNames.ts'
import type { BranchStep, FlowPath, ListedFork, SplitStep } from './definition.ts'
import type { PathPatch } from './flowEdits.ts'
import {
  CONVERSION_WINDOW,
  canAddPath,
  canRemovePath,
  forkError,
  forkSchemas,
  weightSum,
} from './forkRules.ts'
import { messageStepsOf } from './messageSteps.ts'
import { useStepInfo } from './stepKinds.ts'
import { PanelNode, usePanelForm } from './stepValidator.ts'

// The range of a Split path's weight, as the contract bounds it.
const WEIGHT = boundsOf(zSplitPathInput.shape.weight)

// What a fork's panel does to the flow: it sets its paths' Conditions or weights by path id, and
// adds, removes and (on a Branch) moves a path. The Steps the paths hold are the canvas's.
export interface ForkFormProps<S extends ListedFork> {
  step: S
  onPaths: (patches: PathPatch[]) => void
  onConversionWindow: (days: number | null) => void
  onAddPath: () => void
  onRemovePath: (pathId: string) => void
  onMovePath: (pathId: string, by: -1 | 1) => void
}

// The buttons beside a path: move it up or down the order (a Branch's), and remove it. `size` is
// the buttons', the input's (`input-sm`) when they stand beside one.
function PathActions({
  canRemove,
  onRemove,
  move,
  size = 'md',
}: {
  canRemove: boolean
  onRemove: () => void
  size?: NonNullable<ActionIconProps['size']>
  // A Branch's path moves: where it stands, and the move.
  move?: { onMove: (by: -1 | 1) => void; first: boolean; last: boolean }
}) {
  const { t } = useTranslation()
  return (
    <Group gap={4} wrap="nowrap">
      {move && (
        <>
          <ActionIcon
            variant="subtle"
            color="gray"
            size={size}
            aria-label={t(($) => $.automations.movePathUp)}
            disabled={move.first}
            onClick={() => move.onMove(-1)}
          >
            <IconArrowUp size={16} />
          </ActionIcon>
          <ActionIcon
            variant="subtle"
            color="gray"
            size={size}
            aria-label={t(($) => $.automations.movePathDown)}
            disabled={move.last}
            onClick={() => move.onMove(1)}
          >
            <IconArrowDown size={16} />
          </ActionIcon>
        </>
      )}
      <ActionIcon
        variant="subtle"
        color="gray"
        size={size}
        aria-label={t(($) => $.automations.removePath)}
        disabled={!canRemove}
        onClick={onRemove}
      >
        <IconTrash size={16} />
      </ActionIcon>
    </Group>
  )
}

function AddPathButton({ step, onAddPath }: { step: ListedFork; onAddPath: () => void }) {
  const { t } = useTranslation()
  return (
    <Group>
      <Button
        variant="light"
        size="compact-sm"
        leftSection={<IconPlus size={14} />}
        disabled={!canAddPath(step)}
        onClick={onAddPath}
      >
        {t(($) => $.automations.addPath)}
      </Button>
    </Group>
  )
}

// A Branch's panel: each listed path's Condition, in the Condition builder of the Branch path's
// place (ADR 0181), which tests the Contact and the Event the Enrollment began with, in the order
// they are tested, the messages of the send Steps before it (root is the version's Steps) and the
// Events the Wait for events before it arrived on (ADR 0136); then `otherwise` and, while a
// Condition can be unknown, the unknown path.
export function BranchForm({
  root,
  step,
  onPaths,
  onAddPath,
  onRemovePath,
  onMovePath,
}: ForkFormProps<BranchStep> & { root: FlowPath }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const infoOf = useStepInfo()
  // What the Enrollment met before the Branch, in this order: its messages, the Events its Wait for
  // events arrived on and the responses its HTTP steps kept.
  const extraFields = useMemo(
    () => [
      ...messageFields(t, messageStepsOf(infoOf, root, step.id)),
      ...propertySourceFields(t, awaitedBefore(root, step.id), {
        idOf: awaitedFieldId,
        event: true,
        labelOf: (name) => t(($) => $.conditions.awaitedProperty, { name }),
      }),
      ...propertySourceFields(t, httpBefore(root, step.id), {
        idOf: httpFieldId,
        labelOf: (name) => t(($) => $.conditions.httpProperty, { name }),
      }),
    ],
    [t, infoOf, root, step.id],
  )
  const form = usePanelForm({
    draft: { paths: step.paths.map(({ id, condition }) => ({ id, condition })) },
    schema: forkSchemas.branch,
    onEdit: (values) => onPaths(values.paths),
  })

  return (
    <Stack>
      {step.paths.map((path, i) => {
        const name = t(($) => $.automations.pathNumbered, { number: i + 1 })
        return (
          // A path is a fieldset named as it heads it, so its buttons and its builder are told
          // apart from the other paths'.
          <Fieldset key={path.id} variant="unstyled" m={0} aria-label={name}>
            <Stack gap="xs">
              <Group justify="space-between" wrap="nowrap">
                <Text fw={500}>{name}</Text>
                <PathActions
                  canRemove={canRemovePath(step)}
                  onRemove={() => onRemovePath(path.id)}
                  move={{
                    onMove: (by) => onMovePath(path.id, by),
                    first: i === 0,
                    last: i === step.paths.length - 1,
                  }}
                />
              </Group>
              <form.AppField name={`paths[${i}].condition`}>
                {() => (
                  <ConditionField
                    workspaceId={workspaceId}
                    label={t(($) => $.automations.pathConditionLabel)}
                    place="branch"
                    extraFields={extraFields}
                  />
                )}
              </form.AppField>
            </Stack>
          </Fieldset>
        )
      })}
      <AddPathButton step={step} onAddPath={onAddPath} />
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.pathOtherwiseHint)}
      </Text>
      {step.unknown && (
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.pathUnknownHint)}
        </Text>
      )}
    </Stack>
  )
}

// A Split's panel: each path's weight, a whole percentage, with their sum, which must be 100. The
// first path is the one the others are compared with (ADR 0192), so the paths keep their order.
export function SplitForm({
  step,
  onPaths,
  onConversionWindow,
  onAddPath,
  onRemovePath,
}: ForkFormProps<SplitStep>) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: {
      conversionWindowDays: step.conversionWindowDays,
      paths: step.paths.map(({ id, weight }) => ({ id, weight })),
    },
    schema: forkSchemas.split,
    onEdit: (values) => {
      // Each change is one edit of the flow: the window's or the paths'.
      if (values.conversionWindowDays === step.conversionWindowDays) {
        onPaths(values.paths)
      } else {
        onConversionWindow(values.conversionWindowDays)
      }
    },
  })
  const { shown } = useContext(PanelNode)
  const error = forkError(step)
  const sum = weightSum(step.paths)

  return (
    <Stack>
      <form.AppField name="conversionWindowDays">
        {(field) => (
          <field.NumberField
            label={t(($) => $.automations.conversionWindowLabel)}
            description={t(($) => $.automations.conversionWindowHint)}
            suffix={t(($) => $.automations.conversionWindowSuffix)}
            min={CONVERSION_WINDOW.min}
            max={CONVERSION_WINDOW.max}
            // A value outside the range stays as typed, so the node says so (the default clamps on blur).
            clampBehavior="none"
            allowDecimal={false}
            allowNegative={false}
          />
        )}
      </form.AppField>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.splitControlHint)}
      </Text>
      {step.paths.map((path, i) => (
        <Fieldset
          key={path.id}
          variant="unstyled"
          m={0}
          aria-label={t(($) => $.automations.pathNumbered, { number: i + 1 })}
        >
          <form.AppField name={`paths[${i}].weight`}>
            {(field) => (
              <field.NumberField
                label={t(($) => $.automations.pathWeightLabel, { number: i + 1 })}
                suffix="%"
                min={WEIGHT.min}
                allowDecimal={false}
                allowNegative={false}
                inputContainer={(input) => (
                  <Group gap="xs" wrap="nowrap">
                    <Box flex={1}>{input}</Box>
                    <PathActions
                      size="input-sm"
                      canRemove={canRemovePath(step)}
                      onRemove={() => onRemovePath(path.id)}
                    />
                  </Group>
                )}
              />
            )}
          </form.AppField>
        </Fieldset>
      ))}
      <Text size="sm" {...(error?.kind === 'sum' && { c: 'red' })}>
        {t(($) => $.automations.weightSum, { sum })}
      </Text>
      {/* The sum is the Split's rule, of no one field: it shows as its node shows its error. */}
      {shown && error?.kind === 'sum' && (
        <Text size="sm" c="red">
          {t(($) => $.automations.weightSumError, { sum })}
        </Text>
      )}
      <AddPathButton step={step} onAddPath={onAddPath} />
    </Stack>
  )
}
