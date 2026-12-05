import { ActionIcon, Box, Button, Fieldset, Group, Stack, Text } from '@mantine/core'
import { IconArrowDown, IconArrowUp, IconPlus, IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { messageFields, propertySourceFields } from '../../components/conditions/branchFields.ts'
import { awaitedFieldId, httpFieldId } from '../../components/conditions/condition.ts'
import { ConditionBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { zSplitPathInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf } from '../../utils/bounds.ts'
import { awaitedBefore, httpBefore } from './awaitedNames.ts'
import { draftOf, filterText } from './definition.ts'
import type { BranchStep, FlowPath, ListedFork, SplitStep } from './definition.ts'
import type { PathPatch } from './flowEdits.ts'
import { canAddPath, canRemovePath, forkError, forkSchemas, weightSum } from './forkRules.ts'
import { messageStepsOf } from './messageSteps.ts'
import { useStepInfo } from './stepKinds.ts'
import { panelListeners, useValidator } from './stepValidator.ts'
import type { StepValidator } from './stepValidator.ts'

// The range of a Split path's weight, as the contract bounds it.
const WEIGHT = boundsOf(zSplitPathInput.shape.weight)

// What a fork's panel does to the flow: it sets its paths' Conditions or weights by path id, and
// adds, removes and (on a Branch) moves a path. The Steps the paths hold are the canvas's.
export interface ForkFormProps<S extends ListedFork> {
  step: S
  // The fork was checked (on blur or on Save): its form opens with its errors shown.
  checked: boolean
  validatorRef: StepValidator
  onPaths: (patches: PathPatch[]) => void
  onChecked: () => void
  onAddPath: () => void
  onRemovePath: (pathId: string) => void
  onMovePath: (pathId: string, by: -1 | 1) => void
}

// The buttons beside a path: move it up or down the order (a Branch's), and remove it.
function PathActions({
  canRemove,
  onRemove,
  move,
}: {
  canRemove: boolean
  onRemove: () => void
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
            aria-label={t(($) => $.automations.movePathUp)}
            disabled={move.first}
            onClick={() => move.onMove(-1)}
          >
            <IconArrowUp size={16} />
          </ActionIcon>
          <ActionIcon
            variant="subtle"
            color="gray"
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
  checked,
  validatorRef,
  onPaths,
  onChecked,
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
        labelOf: (name) => t(($) => $.conditions.awaitedProperty, { name }),
      }),
      ...propertySourceFields(t, httpBefore(root, step.id), {
        idOf: httpFieldId,
        labelOf: (name) => t(($) => $.conditions.httpProperty, { name }),
      }),
    ],
    [t, infoOf, root, step.id],
  )
  const form = useAppForm({
    defaultValues: { paths: step.paths.map(({ id, conditionText }) => ({ id, conditionText })) },
    validators: { onChange: forkSchemas.branch },
    listeners: panelListeners((values: { paths: PathPatch[] }) => onPaths(values.paths), checked),
  })
  useValidator(form, validatorRef)
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)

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
              <form.Field name={`paths[${i}].conditionText`}>
                {(field) => {
                  const error = shownError(field.state.meta, submitted)
                  return (
                    <>
                      {/* The node is checked once focus leaves the builder, which is several
                          inputs. */}
                      <Box
                        onBlur={(event) => {
                          if (!event.currentTarget.contains(event.relatedTarget)) {
                            field.handleBlur()
                            onChecked()
                          }
                        }}
                      >
                        <ConditionBuilder
                          workspaceId={workspaceId}
                          label={t(($) => $.automations.pathConditionLabel)}
                          place="branch"
                          extraFields={extraFields}
                          value={draftOf(field.state.value)}
                          onChange={(draft) => field.handleChange(filterText(draft))}
                        />
                      </Box>
                      {error && (
                        <Text size="sm" c="red">
                          {error}
                        </Text>
                      )}
                    </>
                  )
                }}
              </form.Field>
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
  checked,
  validatorRef,
  onPaths,
  onChecked,
  onAddPath,
  onRemovePath,
}: ForkFormProps<SplitStep>) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { paths: step.paths.map(({ id, weight }) => ({ id, weight })) },
    validators: { onChange: forkSchemas.split },
    listeners: panelListeners((values: { paths: PathPatch[] }) => onPaths(values.paths), checked),
  })
  useValidator(form, validatorRef)
  const error = forkError(step)
  const sum = weightSum(step.paths)

  return (
    <Stack onBlur={onChecked}>
      {step.paths.map((path, i) => (
        <Fieldset
          key={path.id}
          variant="unstyled"
          m={0}
          aria-label={t(($) => $.automations.pathNumbered, { number: i + 1 })}
        >
          <Group align="flex-end" wrap="nowrap">
            <form.AppField name={`paths[${i}].weight`}>
              {(field) => (
                <field.NumberField
                  flex={1}
                  label={t(($) => $.automations.pathWeightLabel, { number: i + 1 })}
                  suffix="%"
                  min={WEIGHT.min}
                  allowDecimal={false}
                  allowNegative={false}
                />
              )}
            </form.AppField>
            <PathActions canRemove={canRemovePath(step)} onRemove={() => onRemovePath(path.id)} />
          </Group>
        </Fieldset>
      ))}
      <Text size="sm" {...(error?.kind === 'sum' && { c: 'red' })}>
        {t(($) => $.automations.weightSum, { sum })}
      </Text>
      {checked && error?.kind === 'sum' && (
        <Text size="sm" c="red">
          {t(($) => $.automations.weightSumError, { sum })}
        </Text>
      )}
      <AddPathButton step={step} onAddPath={onAddPath} />
    </Stack>
  )
}
