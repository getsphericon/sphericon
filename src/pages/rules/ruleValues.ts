import type * as z from 'zod'

import { emptyGroup, placeInputSchemas } from '../../components/conditions/condition.ts'
import { RuleActionType } from '../../generated/site/types.gen.ts'
import {
  zSiteCreateRuleInput,
  zSiteRuleActionInput,
  zSiteUpdateRuleInput,
} from '../../generated/site/zod.gen.ts'

// The Rule the form edits is the /site Rule as it is (ADR 0203, ADR 0206): an edit starts from the
// read Rule, whose Trigger events, Condition and Actions are the version an edit starts from, and a
// create from the create model's defaults. Save sends the values as they are; the server ignores
// the read's members the form does not edit and the fields of an Action's other kinds.

// The update's schema checks the form's values with the place's typed Condition: the generated one
// reaches a Condition's entries through a lazy schema typed any (condition.ts, placeInputSchemas).
// The form holds the Condition as the query builder's draft (a widget's own shape: a count or a
// property's key is blank while it is typed), which the schema refuses until it is a Condition.
export const ruleUpdate = zSiteUpdateRuleInput.extend({
  condition: placeInputSchemas.rule.shape.condition,
})

// What the form holds: the update's input, every field of an Action given as a read gives them.
// The schema takes any input as a Condition and decides, so the form holds the builder's draft as an
// opaque value, and its fields never name a Condition's own.
export type RuleValues = z.input<typeof ruleUpdate>

// A new Rule and a new Action start from the create model's defaults, as the contract declares
// them: no Trigger event and no Action yet, and a tag Action with no tag. The contract declares no
// default Condition (its server generator implements none for an object) and reads a new Rule's
// left out as the empty group, which matches every Contact: the builder starts from that group.
export const blankRule: RuleValues = { ...zSiteCreateRuleInput.parse({}), condition: emptyGroup }
export const newAction = () => zSiteRuleActionInput.parse({ type: RuleActionType.APPLY_TAG })
