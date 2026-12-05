import { Box, Input, SegmentedControl, Select, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { FocusEvent } from 'react'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { ConditionBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { WeakOpenWarning } from '../../components/conditions/WeakOpenWarning.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { zMessageEngagement, zWaitForEventStepInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf } from '../../utils/bounds.ts'
import { AWAITED_FORMS, draftOf, filterText } from './definition.ts'
import type { AwaitedForm, FlowPath, WaitForEventDraft, WaitForEventStep } from './definition.ts'
import { MatcherListControl } from './EndEventControls.tsx'
import { messageStepsOf } from './messageSteps.ts'
import { useStepInfo } from './stepKinds.ts'
import { panelListeners, useValidator } from './stepValidator.ts'
import type { StepValidator } from './stepValidator.ts'
import { useWaitForEventSchema } from './waitForEventRules.ts'

// How long a Wait for event waits, in seconds, as the contract bounds it.
const TIMEOUT = boundsOf(zWaitForEventStepInput.shape.timeoutSeconds)

// A Wait for event's panel (ADR 0124): its name, which later Steps read the Event it arrived on by
// and which is fixed once the Step is saved (ADR 0136); how long it waits; and what it awaits, in
// one of two forms: Events with an optional Condition, or an open or click of the message a send
// Step before it sent (root is the version's Steps). Switching the form is the flow's edit
// (onForm): it adds or removes the unknown path, which may ask first. Its paths are the canvas's.
// Every other edit reaches the flow as it is made.
export function WaitForEventForm({
  root,
  step,
  storedName,
  checked,
  validatorRef,
  onEdit,
  onForm,
  onChecked,
}: {
  root: FlowPath
  step: WaitForEventStep
  // The name the Step is stored with under its id, which is fixed; undefined before its first Save.
  storedName: string | undefined
  // The Step was checked (on blur or on Save): its form opens with its errors shown.
  checked: boolean
  validatorRef: StepValidator
  onEdit: (draft: WaitForEventDraft) => void
  onForm: (form: AwaitedForm) => void
  onChecked: () => void
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const infoOf = useStepInfo()
  const messageSteps = useMemo(() => messageStepsOf(infoOf, root, step.id), [infoOf, root, step.id])
  const schemaOf = useWaitForEventSchema()
  const schema = useMemo(() => schemaOf(messageSteps), [schemaOf, messageSteps])
  const form = useAppForm({
    defaultValues: step.draft,
    validators: { onChange: schema },
    listeners: panelListeners(onEdit, checked),
  })
  useValidator(form, validatorRef)
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const forms: Record<AwaitedForm, string> = {
    event: t(($) => $.automations.waitForEvent.forms.event),
    message: t(($) => $.automations.waitForEvent.forms.message),
  }
  const engagements = {
    opened: t(($) => $.automations.waitForEvent.engagements.opened),
    clicked: t(($) => $.automations.waitForEvent.engagements.clicked),
  }

  return (
    <Stack onBlur={onChecked}>
      <form.AppField name="name">
        {(field) => {
          // A name typed while the first Save was pending is no stored one: it stays editable, so
          // it can be put back.
          const locked = storedName !== undefined && field.state.value === storedName
          return (
            <field.TextField
              label={t(($) => $.automations.waitForEvent.nameLabel)}
              description={
                locked
                  ? t(($) => $.automations.waitForEvent.nameLocked)
                  : t(($) => $.automations.waitForEvent.nameHint)
              }
              disabled={locked}
            />
          )
        }}
      </form.AppField>
      <form.AppField name="timeoutSeconds">
        {(field) => (
          <field.NumberField
            label={t(($) => $.automations.waitForEvent.timeoutLabel)}
            description={t(($) => $.automations.waitForEvent.timeoutHint)}
            min={TIMEOUT.min}
            allowDecimal={false}
            allowNegative={false}
          />
        )}
      </form.AppField>
      <Input.Wrapper label={t(($) => $.automations.waitForEvent.formLabel)}>
        <SegmentedControl
          display="flex"
          data={AWAITED_FORMS.map((awaited) => ({ value: awaited, label: forms[awaited] }))}
          // The flow's, not the form's: a removal of the unknown path that is not confirmed leaves
          // the form as it was.
          value={step.draft.form}
          onChange={(picked) => {
            const awaited = AWAITED_FORMS.find((candidate) => candidate === picked)
            if (awaited !== undefined) {
              onForm(awaited)
            }
          }}
        />
      </Input.Wrapper>
      {step.draft.form === 'message' ? (
        // The open or click form's fields: the send Step whose message it awaits, picked from
        // those that can come before the wait (ADR 0122), and whether it awaits an open, which only
        // an email's message is tracked for, or a click.
        <>
          <form.Field
            name="messageStep"
            listeners={{
              // Only an email's opens are tracked: another Channel's message is awaited clicked.
              onChange: ({ value }) => {
                const picked = messageSteps.find((candidate) => candidate.id === value)
                if (picked !== undefined && !picked.opens) {
                  form.setFieldValue('engagement', 'clicked')
                }
              },
            }}
          >
            {(field) => (
              <Select
                label={t(($) => $.automations.waitForEvent.messageStepLabel)}
                description={t(($) => $.automations.waitForEvent.messageStepHint)}
                data={messageSteps.map((candidate) => ({
                  value: candidate.id,
                  label: candidate.label,
                }))}
                allowDeselect={false}
                name={field.name}
                value={
                  messageSteps.some((candidate) => candidate.id === field.state.value)
                    ? field.state.value
                    : null
                }
                onChange={(id) => field.handleChange(id ?? '')}
                onBlur={field.handleBlur}
                error={shownError(field.state.meta, submitted)}
              />
            )}
          </form.Field>
          <form.Subscribe selector={(state) => state.values.messageStep}>
            {(messageStep) => {
              const picked = messageSteps.find((candidate) => candidate.id === messageStep)
              return (
                <form.Field name="engagement">
                  {(field) => (
                    <>
                      <Input.Wrapper
                        label={t(($) => $.automations.waitForEvent.engagementLabel)}
                        error={shownError(field.state.meta, submitted)}
                      >
                        <SegmentedControl
                          display="flex"
                          data={zMessageEngagement.options.map((engagement) => ({
                            value: engagement,
                            label: engagements[engagement],
                            disabled:
                              engagement === 'opened' && picked !== undefined && !picked.opens,
                          }))}
                          value={field.state.value}
                          onChange={(value) => {
                            const parsed = zMessageEngagement.safeParse(value)
                            if (parsed.success) {
                              field.handleChange(parsed.data)
                            }
                          }}
                        />
                      </Input.Wrapper>
                      <WeakOpenWarning test={{ kind: 'message', engagement: field.state.value }} />
                    </>
                  )}
                </form.Field>
              )
            }}
          </form.Subscribe>
        </>
      ) : (
        // The Event form's fields: the Events awaited, each an Event matcher offered from the
        // built-in events as the Trigger's (ADR 0180), and the optional Condition, in the
        // Condition builder of its place (ADR 0181). Each is edited over several inputs, so it is
        // left (blurred) once focus leaves it.
        <>
          <form.Field name="matchers">
            {(field) => (
              <Box onBlur={leaving(field.handleBlur)}>
                <MatcherListControl
                  label={t(($) => $.automations.waitForEvent.matchersLabel)}
                  itemLabel={(number) =>
                    t(($) => $.automations.waitForEvent.matcherNumbered, { number })
                  }
                  description={t(($) => $.automations.waitForEvent.matchersHint)}
                  addLabel={t(($) => $.automations.waitForEvent.matcherAdd)}
                  error={shownError(field.state.meta, submitted)}
                  value={field.state.value}
                  onChange={field.handleChange}
                />
              </Box>
            )}
          </form.Field>
          <form.Field name="conditionText">
            {(field) => (
              <Input.Wrapper
                label={t(($) => $.automations.waitForEvent.conditionLabel)}
                description={t(($) => $.automations.waitForEvent.conditionHint)}
                error={shownError(field.state.meta, submitted)}
              >
                <Box mt="xs" onBlur={leaving(field.handleBlur)}>
                  <ConditionBuilder
                    workspaceId={workspaceId}
                    label={t(($) => $.automations.waitForEvent.conditionLabel)}
                    place="waitForEvent"
                    value={draftOf(field.state.value)}
                    onChange={(condition) => field.handleChange(filterText(condition))}
                  />
                </Box>
              </Input.Wrapper>
            )}
          </form.Field>
        </>
      )}
    </Stack>
  )
}

// The blur of a part edited over several inputs: it runs once focus leaves the part, not as it
// moves between the part's own inputs.
function leaving(onLeave: () => void) {
  return (event: FocusEvent) => {
    if (!event.currentTarget.contains(event.relatedTarget)) {
      onLeave()
    }
  }
}
