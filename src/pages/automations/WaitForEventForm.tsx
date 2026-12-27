import { Input, SegmentedControl, Stack } from '@mantine/core'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { awaitedPropertyFields } from '../../components/conditions/branchFields.ts'
import { ConditionField } from '../../components/conditions/ConditionField.tsx'
import { WeakOpenWarning } from '../../components/conditions/WeakOpenWarning.tsx'
import type { MatcherDraft } from '../../components/matcher/matcherDraft.ts'
import { refusalsUnder } from '../../forms/refusals.ts'
import { useBoundField } from '../../forms/useBoundField.ts'
import { useRefusals } from '../../forms/useRefusals.ts'
import {
  MessageEngagement as zMessageEngagement,
  waitForEventStepInputTimeoutSecondsMin,
} from '../../generated/site-orval/forms.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { isOneOf } from '../../utils/oneOf.ts'
import { awaitedBefore } from './awaitedNames.ts'
import { AWAITED_FORMS } from './definition.ts'
import type { AwaitedForm, FlowPath, WaitForEventDraft, WaitForEventStep } from './definition.ts'
import { MatcherListControl } from './EndEventControls.tsx'
import { messageStepsOf } from './messageSteps.ts'
import { useStepInfo } from './stepKinds.ts'
import { usePanelForm } from './stepValidator.ts'
import { useWaitForEventSchema, waitMatcherDrafts } from './waitForEventRules.ts'
import type { WaitForEventFormValues } from './waitForEventRules.ts'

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
  onEdit,
  onForm,
}: {
  root: FlowPath
  step: WaitForEventStep
  // The name the Step is stored with under its id, which is fixed; undefined before its first Save.
  storedName: string | undefined
  onEdit: (draft: WaitForEventDraft) => void
  onForm: (form: AwaitedForm) => void
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const infoOf = useStepInfo()
  const messageSteps = useMemo(() => messageStepsOf(infoOf, root, step.id), [infoOf, root, step.id])
  const awaitedFields = useMemo(
    () => awaitedPropertyFields(t, awaitedBefore(root, step.id)),
    [t, root, step.id],
  )
  const schemaOf = useWaitForEventSchema()
  const schema = useMemo(() => schemaOf(messageSteps), [schemaOf, messageSteps])
  const form = usePanelForm<WaitForEventFormValues>({
    draft: step.draft,
    schema,
    onEdit: (draft) => onEdit({ ...draft, matchers: waitMatcherDrafts.parse(draft.matchers) }),
  })
  const forms: Record<AwaitedForm, string> = {
    event: t(($) => $.automations.waitForEvent.forms.event),
    message: t(($) => $.automations.waitForEvent.forms.message),
  }
  const engagements = {
    opened: t(($) => $.automations.waitForEvent.engagements.opened),
    clicked: t(($) => $.automations.waitForEvent.engagements.clicked),
  }

  return (
    <Stack>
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
            min={waitForEventStepInputTimeoutSecondsMin}
            allowDecimal={false}
            allowNegative={false}
          />
        )}
      </form.AppField>
      <Input.Wrapper withBlockChildren label={t(($) => $.automations.waitForEvent.formLabel)}>
        <SegmentedControl
          display="flex"
          data={AWAITED_FORMS.map((awaited) => ({ value: awaited, label: forms[awaited] }))}
          // The flow's, not the form's: a removal of the unknown path that is not confirmed leaves
          // the form as it was.
          value={step.draft.form}
          onChange={(picked) => {
            if (isOneOf(AWAITED_FORMS, picked)) {
              onForm(picked)
            }
          }}
        />
      </Input.Wrapper>
      {step.draft.form === 'message' ? (
        // The open or click form's fields: the send Step whose message it awaits, picked from
        // those that can come before the wait (ADR 0122), and whether it awaits an open, which only
        // an email's message is tracked for, or a click.
        <>
          <form.AppField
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
              <field.SelectOfField<string>
                label={t(($) => $.automations.waitForEvent.messageStepLabel)}
                description={t(($) => $.automations.waitForEvent.messageStepHint)}
                data={messageSteps.map((candidate) => ({
                  value: candidate.id,
                  label: candidate.label,
                }))}
                allowDeselect={false}
                toOption={(id) =>
                  messageSteps.some((candidate) => candidate.id === id) ? id : null
                }
                fromOption={(id) => id ?? ''}
              />
            )}
          </form.AppField>
          <form.Subscribe selector={(state) => state.values.messageStep}>
            {(messageStep) => {
              const picked = messageSteps.find((candidate) => candidate.id === messageStep)
              return (
                <form.AppField name="engagement">
                  {(field) => (
                    <>
                      <field.SegmentedControlField
                        label={t(($) => $.automations.waitForEvent.engagementLabel)}
                        display="flex"
                        data={zMessageEngagement.options.map((engagement) => ({
                          value: engagement,
                          label: engagements[engagement],
                          disabled:
                            engagement === 'opened' && picked !== undefined && !picked.opens,
                        }))}
                      />
                      <WeakOpenWarning test={{ kind: 'message', engagement: field.state.value }} />
                    </>
                  )}
                </form.AppField>
              )
            }}
          </form.Subscribe>
        </>
      ) : (
        // The Event form's fields: the Events awaited, each an Event matcher offered from the
        // built-in events as the Trigger's (ADR 0180), and the optional Condition, in the
        // Condition builder of its place (ADR 0181).
        <>
          <form.AppField name="matchers">{() => <MatchersField />}</form.AppField>
          <form.AppField name="condition">
            {() => (
              <Input.Wrapper
                withBlockChildren
                label={t(($) => $.automations.waitForEvent.conditionLabel)}
                description={t(($) => $.automations.waitForEvent.conditionHint)}
              >
                <ConditionField
                  workspaceId={workspaceId}
                  label={t(($) => $.automations.waitForEvent.conditionLabel)}
                  place="waitForEvent"
                  extraFields={awaitedFields}
                />
              </Input.Wrapper>
            )}
          </form.AppField>
        </>
      )}
    </Stack>
  )
}

// The Events awaited, the matcher list bound to the form's field: each error shows at the action or
// in the filter's builder of the row it names, or else under the list.
function MatchersField() {
  const { t } = useTranslation()
  const { field } = useBoundField<MatcherDraft[]>()
  const refusals = useRefusals()
  return (
    <MatcherListControl
      use="wait"
      label={t(($) => $.automations.waitForEvent.matchersLabel)}
      itemLabel={(number) => t(($) => $.automations.waitForEvent.matcherNumbered, { number })}
      description={t(($) => $.automations.waitForEvent.matchersHint)}
      addLabel={t(($) => $.automations.waitForEvent.matcherAdd)}
      error={refusals.find(({ path }) => !/^\[\d+\]\.(selection|filter)/.test(path))?.message}
      actionErrorOf={(at) => refusalsUnder(refusals, `[${at}].selection.action`)[0]?.message}
      channelsErrorOf={(at) => refusalsUnder(refusals, `[${at}].selection.channels`)[0]?.message}
      filterErrorsOf={(_, at) => refusalsUnder(refusals, `[${at}].filter`)}
      value={field.state.value}
      onChange={field.handleChange}
    />
  )
}
