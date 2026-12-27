import type { MessageStep } from '../../components/conditions/branchFields.ts'
import type { IntegrationChannel } from '../../generated/site-orval/models.ts'
import { allSteps, sendsMessage, stepsBefore } from './definition.ts'
import type { FlowPath, FlowStep } from './definition.ts'

const MATCHES_OPENS: Record<IntegrationChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
  whatsapp: false,
}

export function messageSubject(step: FlowStep): string {
  if (!sendsMessage(step)) {
    return ''
  }
  switch (step.kind) {
    case 'email':
      return step.draft.subject
    case 'sms':
    case 'telegram':
    case 'whatsapp':
      break
  }
  return ''
}

// A Step's name from its kind's label, with an email's subject when it has one.
export function messageName(kind: string, step: FlowStep): string {
  const subject = messageSubject(step)
  return subject === '' ? kind : `${kind}: ${subject}`
}

// messageStepsOf are the send Steps whose message the Step of the id may test (a Branch) or await
// (a Wait for event): those an Enrollment may have passed when it reaches it (ADR 0122), each named
// by its place on the canvas, its kind (infoOf) and an email's subject. An email's message is
// opened or clicked; another Channel's is only clicked.
export function messageStepsOf(
  infoOf: (step: FlowStep) => { label: string },
  root: FlowPath,
  id: string,
): MessageStep[] {
  const places = allSteps(root).map((step) => step.id)
  return stepsBefore(root, id)
    .filter((step) => sendsMessage(step))
    .map((step) => ({
      id: step.id,
      label: `${places.indexOf(step.id) + 1}. ${messageName(infoOf(step).label, step)}`,
      opens: MATCHES_OPENS[step.kind],
    }))
}
