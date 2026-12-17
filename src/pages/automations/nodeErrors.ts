import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { allSteps, definitionOf } from './definition.ts'
import type {
  DateDraft,
  Flow,
  FlowPath,
  FlowStep,
  StepDrafts,
  TimeOfDayDraft,
  WaitForEventDraft,
} from './definition.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { CONVERSION_WINDOW, forkError } from './forkRules.ts'
import type { ForkError } from './forkRules.ts'
import { messageStepsOf } from './messageSteps.ts'
import { namesDate, timeOfDaySchema, useDateSchema, useDatetimeFields } from './momentRules.ts'
import { useStepInfo } from './stepKinds.ts'
import { stepSchemas } from './stepSchemas.ts'
import type { CheckedKind } from './stepSchemas.ts'
import { useWaitForEventSchema } from './waitForEventRules.ts'

// What is wrong with a node of the canvas by the rules of its panel's form, which a Save checks
// before it sends anything: the Trigger's date or filters, a fork's paths, a Wait until's moment, a
// Wait's delay, a Tag Step's tag, an HTTP step's name or URL, or what a Wait for event awaits, a
// send Step it names among them, which must come before it. These are the rules of the panels'
// forms, so a Save checks every node, its panel open or not; the node shows its error once its
// panel's form changed or a Save was tried (AutomationBuilder.tsx), and its panel shows each under
// its field. What the server refuses of a node, which these rules cannot know, is the node's
// refusal (refusedNodes.ts) and shows beside it.
export interface NodeError {
  id: string
  message: string
}

// useNodeErrors is the check of every node of a flow, the Trigger first, then the Steps in the
// canvas's order. The Workspace's catalogue, which a date's Custom field must be a datetime field
// of, is read while `flow` names a date.
export function useNodeErrors(flow: Flow): (flow: Flow) => NodeError[] {
  const { t } = useTranslation()
  const dateSchema = useDateSchema(useDatetimeFields(namesDate(flow)))
  const waitForEventSchema = useWaitForEventSchema()
  const infoOf = useStepInfo()
  const labels: Record<keyof DateDraft | keyof TimeOfDayDraft, string> = {
    field: t(($) => $.automations.date.fieldLabel),
    recurrence: t(($) => $.automations.date.recurrenceLabel),
    days: t(($) => $.automations.date.daysLabel),
    sign: t(($) => $.automations.date.directionLabel),
    localTime: t(($) => $.automations.localTimeLabel),
    weekdays: t(($) => $.automations.weekdaysLabel),
  }

  const waitForEventLabels: Record<'name' | 'timeoutSeconds' | 'messageStep', string> = {
    name: t(($) => $.automations.waitForEvent.nameLabel),
    timeoutSeconds: t(($) => $.automations.waitForEvent.timeoutLabel),
    messageStep: t(($) => $.automations.waitForEvent.messageStepLabel),
  }

  const stepLabels: Record<
    | 'name'
    | 'url'
    | 'seconds'
    | 'tag'
    | 'automationId'
    | 'topicId'
    | 'field'
    | 'literal'
    | 'key'
    | 'membershipIds',
    string
  > = {
    automationId: t(($) => $.automations.enrollAutomationLabel),
    topicId: t(($) => $.rules.recordOptOut.topicLabel),
    field: t(($) => $.automations.setField.fieldLabel),
    literal: t(($) => $.rules.setField.literalLabel),
    key: t(($) => $.automations.setField.propertyKeyLabel),
    membershipIds: t(($) => $.automations.notify.membersLabel),
    name: t(($) => $.automations.httpNameLabel),
    url: t(($) => $.automations.httpUrlLabel),
    seconds: t(($) => $.automations.waitSecondsLabel),
    tag: t(($) => $.automations.tagNameLabel),
  }

  // The first thing wrong with a draft: a part left blank by its label, else the rule's own words.
  const draftError = <
    T extends DateDraft | TimeOfDayDraft | WaitForEventDraft | StepDrafts[CheckedKind],
  >(
    schema: z.ZodType<unknown, T>,
    draft: T,
    named: Record<string, string>,
  ): string | null => {
    const [issue] = schema.safeParse(draft).error?.issues ?? []
    if (issue === undefined) {
      return null
    }
    const [part] = issue.path
    if (typeof part === 'string' && Object.hasOwn(named, part)) {
      const value: unknown = Reflect.get(draft, part)
      if (
        value === '' ||
        value === null ||
        value === undefined ||
        (Array.isArray(value) && value.length === 0)
      ) {
        return t(($) => $.automations.fieldRequired, { field: Reflect.get(named, part) })
      }
    }
    return issue.message
  }

  const forkErrorText = (error: ForkError): string => {
    switch (error.kind) {
      case 'condition':
        return t(($) => $.automations.forkConditionError, { number: error.index + 1 })
      case 'weight':
        return t(($) => $.automations.forkWeightError, { number: error.index + 1 })
      case 'window':
        return t(($) => $.automations.forkWindowError, {
          min: CONVERSION_WINDOW.min,
          max: CONVERSION_WINDOW.max,
        })
      case 'sum':
      default:
        return t(($) => $.automations.weightSumError, { sum: error.sum })
    }
  }

  const momentError = <T extends DateDraft | TimeOfDayDraft>(
    schema: z.ZodType<unknown, T>,
    draft: T,
  ): string | null => draftError(schema, draft, labels)

  const stepError = (root: FlowPath, step: FlowStep): string | null => {
    switch (step.kind) {
      case 'wait_for_event':
        return draftError(
          waitForEventSchema(messageStepsOf(infoOf, root, step.id)),
          step.draft,
          waitForEventLabels,
        )
      case 'http':
        return draftError(stepSchemas.http, step.draft, stepLabels)
      case 'wait':
        return draftError(stepSchemas.wait, step.draft, stepLabels)
      case 'apply_tag':
      case 'remove_tag':
        return draftError(stepSchemas[step.kind], step.draft, stepLabels)
      case 'enroll':
        return draftError(stepSchemas.enroll, step.draft, stepLabels)
      case 'set_field':
        return draftError(stepSchemas.set_field, step.draft, stepLabels)
      case 'notify':
        return draftError(stepSchemas.notify, step.draft, stepLabels)
      case 'record_opt_out':
        return draftError(stepSchemas.record_opt_out, step.draft, stepLabels)
      case 'branch':
      case 'split': {
        const error = forkError(step)
        return error === null ? null : forkErrorText(error)
      }
      case 'wait_until':
        return step.draft.form === 'date'
          ? momentError(dateSchema, step.draft.date)
          : momentError(timeOfDaySchema, step.draft.timeOfDay)
      // A send Step's panel has no rule of its own (StepForms.tsx); an End and a kept Step have no
      // panel to edit.
      case 'email':
      case 'telegram':
      case 'sms':
      case 'end':
      case 'kept':
        break
    }
    return null
  }

  return (current) => {
    // A filter of the Trigger, an exit or the goal still being typed is the Trigger node's: its
    // controls say which test lacks what (useFilterErrors).
    const triggerError =
      (current.trigger.kind === 'date' ? momentError(dateSchema, current.trigger.date) : null) ??
      (definitionOf(current).filterIncomplete
        ? t(($) => $.automations.triggerFilterIncomplete)
        : null)
    return [
      ...(triggerError === null ? [] : [{ id: TRIGGER_NODE_ID, message: triggerError }]),
      ...allSteps(current.path).flatMap((step) => {
        const message = stepError(current.path, step)
        return message === null ? [] : [{ id: step.id, message }]
      }),
    ]
  }
}
