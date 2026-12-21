import type { ComponentType } from 'react'

import type { Refusal } from '../../forms/refusals.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import type { AnyCondition, ConditionDraft } from './condition.ts'

// The values offered for a property's text test, by the property's key.
export type PropertyValues = Partial<Record<string, readonly string[]>>

// The editor of the filter of an event test's Events (ADR 0153): the builder of an Event filter on
// the action, which ConditionBuilder hands its value editors, since they sit below it.
export interface EventFilterEditorProps {
  workspaceId: string
  // The builder's name to assistive technology (ConditionBuilder's label).
  label: string
  action: string
  channels?: readonly ChannelStateChannel[]
  value: AnyCondition | ConditionDraft
  onChange: (filter: ConditionDraft) => void
  // The form's errors of the filter, each at its path below it (ConditionBuilder's errors).
  errors?: readonly Refusal[]
}

// The editor of the filter of an order test's lines (ADR 0162): the builder of a line filter, whose
// keys are the keys of a line.
export interface LineFilterEditorProps {
  workspaceId: string
  // The builder's name to assistive technology (ConditionBuilder's label).
  label: string
  value: AnyCondition | ConditionDraft
  onChange: (filter: ConditionDraft) => void
  // The form's errors of the filter, each at its path below it (ConditionBuilder's errors).
  errors?: readonly Refusal[]
}

// An element filter has the same editor inputs as a line filter.
export type ElementFilterEditorProps = LineFilterEditorProps

// What the builder hands its value editor through the query builder's context.
export interface ValueEditorContext {
  propertyValues?: PropertyValues
  // The keys seen on recent Events of the action a filter is about: a suggestion, not a limit.
  propertyKeys?: readonly string[]
  // Whether propertyKeys are the only keys there are, so the key is chosen from them, not typed.
  onlyPropertyKeys?: boolean
  // The Workspace and the Event filter editor, which an event test's value editor reads; absent in
  // a builder that tests no Contact.
  workspaceId?: string
  eventFilterEditor?: ComponentType<EventFilterEditorProps>
  // The line filter editor, which an order test's value editor reads; absent where no order test is.
  lineFilterEditor?: ComponentType<LineFilterEditorProps>
  elementFilterEditor?: ComponentType<ElementFilterEditorProps>
}
