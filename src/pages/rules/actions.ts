import { RuleActionType } from '../../generated/site/types.gen.ts'

// Every kind of Action the editor offers. An Action holds the fields of every kind, and the form
// shows those of its own: a write reads them and ignores the rest (ADR 0206). A new kind is one more
// value of the contract's enum, with its own fields rendered by RuleFields.
export const ruleActionKinds = Object.values(RuleActionType)

export function takesAutomation(type: RuleActionType): boolean {
  return type === RuleActionType.ENROLL
}
