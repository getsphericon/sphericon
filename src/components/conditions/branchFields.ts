import type { TFunction } from 'i18next'
import type { Field } from 'react-querybuilder'

import { MessageEngagement } from '../../generated/site-orval/models.ts'
import { awaitedFieldId, stepMessageFieldId } from './condition.ts'
import { propertyOperators } from './fieldOperators.ts'

// The fields a Branch path's Condition tests beside the Contact and the triggering Event (ADR
// 0181): what the Enrollment met on its way to the Branch. Its form builds them and hands them to
// the builder as its extra fields.

// A send Step whose message a Branch path's Condition may test (ADR 0122): one an Enrollment may
// have passed when it reaches the Branch. Its label names it on the canvas; opens tells an email's,
// whose message is opened or clicked, from another Channel's, whose message is only clicked.
export interface MessageStep {
  id: string
  label: string
  opens: boolean
}

// The fields of the tests of the Enrollment's own messages, one per send Step: whether its message
// was opened or clicked, with no value to type. "Did not open" is a negated group.
export function messageFields(t: TFunction, steps: readonly MessageStep[]): Field[] {
  return steps.map((step) => ({
    name: stepMessageFieldId(step.id),
    label: t(($) => $.conditions.stepMessage, { step: step.label }),
    operators: Object.values(MessageEngagement)
      .filter((engagement) => step.opens || engagement !== MessageEngagement.opened)
      .map((engagement) => ({
        name: engagement,
        label: t(($) => $.conditions.messageEngagements[engagement]),
        arity: 'unary' as const,
      })),
  }))
}

// The fields of the property tests of what earlier Steps of the names kept, one per Step: the Event
// a Wait for event arrived on (ADR 0136) or the body an HTTP step kept of its response (ADR 0161).
// The source's idOf names the field of a Step and its labelOf labels it; the key is typed beside it
// as the triggering Event's property.
export function propertySourceFields(
  t: TFunction,
  names: readonly string[],
  {
    idOf,
    labelOf,
    event = false,
  }: {
    idOf: (name: string) => string
    labelOf: (name: string) => string
    event?: boolean
  },
): Field[] {
  return names.map((name) => ({
    name: idOf(name),
    label: labelOf(name),
    operators: propertyOperators(t, { event }),
  }))
}

// The property fields of Events kept by earlier Wait for event steps.
export function awaitedPropertyFields(t: TFunction, names: readonly string[]): Field[] {
  return propertySourceFields(t, names, {
    idOf: awaitedFieldId,
    event: true,
    labelOf: (name) => t(($) => $.conditions.awaitedProperty, { name }),
  })
}
