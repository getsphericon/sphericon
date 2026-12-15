import { RuleActionType } from '../../generated/site/types.gen.ts'

// Every kind of Action the editor offers. An Action holds the fields of every kind, and the form
// shows those of its own: a write reads them and ignores the rest (ADR 0206). A new kind is one more
// value of the contract's enum, with its own fields rendered by RuleFields.
export const ruleActionKinds = Object.values(RuleActionType)

export function takesTag(type: RuleActionType): boolean {
  return type === RuleActionType.APPLY_TAG || type === RuleActionType.REMOVE_TAG
}

export function takesAutomation(type: RuleActionType): boolean {
  return type === RuleActionType.ENROLL
}

export function takesCall(type: RuleActionType): boolean {
  return type === RuleActionType.HTTP
}

export function takesNotify(type: RuleActionType): boolean {
  return type === RuleActionType.NOTIFY
}

export function takesSetField(type: RuleActionType): boolean {
  return type === RuleActionType.SET_FIELD
}
