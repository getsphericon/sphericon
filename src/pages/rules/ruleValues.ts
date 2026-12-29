import type * as z from 'zod'

import { emptyGroup } from '../../components/conditions/condition.ts'
import type { SiteUpdateRuleInput as zSiteUpdateRuleInput } from '../../generated/site-orval/forms.ts'
import {
  SiteCreateRuleInput as zSiteCreateRuleInput,
  SiteRuleActionInput as zSiteRuleActionInput,
} from '../../generated/site-orval/forms.ts'
import { RuleActionType } from '../../generated/site-orval/models.ts'

// The Rule the form edits is the /ui Rule as it is (ADR 0203, ADR 0206): an edit starts from the
// read Rule, whose Trigger events, Condition and Actions are the version an edit starts from, and a
// create from the create model's defaults. Save sends the values as they are; the server ignores
// the read's members the form does not edit and the fields of an Action's other kinds.

// What the form holds is the update's input, which its schema checks: every field of an Action
// given as a read gives them, and the Condition as the query builder holds it (a widget's own shape,
// ADR 0206: a count or a property's key is blank while it is typed). The generated recursive
// schemas accept unknown inputs, so TanStack Form does not have to compute field names inside
// the tree. The Condition builders bind those fields and edit the draft.
export type RuleValues = z.input<typeof zSiteUpdateRuleInput>

// A new Rule and a new Action start from the create model's defaults, as the contract declares
// them: no Trigger event and no Action yet, and a tag Action with no tag. The contract declares no
// default Condition (its server generator implements none for an object) and reads a new Rule's
// left out as the empty group, which matches every Contact: the builder starts from that group.
export const blankRule: RuleValues = { ...zSiteCreateRuleInput.parse({}), condition: emptyGroup }
export const newAction = () => zSiteRuleActionInput.parse({ type: RuleActionType.apply_tag })

// The Action of the form an Action's fields are for, by its place in the form's Actions.
export const firstAction: { index: number } = { index: 0 }
