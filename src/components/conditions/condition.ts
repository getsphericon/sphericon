import { omit } from 'es-toolkit'
import { isRuleGroupType } from 'react-querybuilder'
import type { RuleGroupType, RuleType } from 'react-querybuilder'
import * as z from 'zod'

import type { Refusal } from '../../forms/refusals.ts'
import { leafIssues } from '../../forms/validationIssues.ts'
import {
  AttributeTestInput as zAttributeTestInput,
  BirthdayTestInput as zBirthdayTestInput,
  BranchConditionInput as zBranchConditionInput,
  CustomFieldTestInput as zCustomFieldTestInput,
  EngagementTrackingTestInput as zEngagementTrackingTestInput,
  SourceKindTestInput as zSourceKindTestInput,
  ElementFilterInput as zElementFilterInput,
  EventFilterInput as zEventFilterInput,
  EventLeaf as zEventLeaf,
  LineFilterInput as zLineFilterInput,
  MomentTestInput as zMomentTestInput,
  OrderLastWhenInput as zOrderLastWhenInput,
  OrderRevenueTestInput as zOrderRevenueTestInput,
  PropertyTestInput as zPropertyTestInput,
  BooleanPropertyTestInput as zBooleanPropertyTestInput,
  RuleConditionInput as zRuleConditionInput,
  SegmentConditionInput as zSegmentConditionInput,
  WaitForEventConditionInput as zWaitForEventConditionInput,
} from '../../generated/site-orval/forms.ts'
import {
  ChannelState,
  ChannelStateChannel,
  ChannelStateOperator,
  ConditionCombinator,
  ContactAttribute,
  EngagementTrackingChannel,
  EventCountOperator,
  HasOperator,
  MessageEngagement,
  MessageSender,
  MomentOperator,
  NumberOperator,
  PresenceOperator,
  SourceDetail,
  SourcePosition,
  SystemEventAction,
  TextOperator,
} from '../../generated/site-orval/models.ts'
import type {
  BranchPropertySource,
  AttributeLeafInput,
  AwaitedMessageInput,
  BirthdayLeafInput,
  BranchCondition,
  BranchPropertyLeafInput,
  BranchConditionInput,
  BranchConditionNode,
  ChannelStateLeafInput,
  CustomFieldLeafInput,
  EngagementTrackingLeafInput,
  ElementFilter,
  ElementFilterInput,
  ElementFilterNode,
  EventFilter,
  EventFilterInput,
  EventFilterNode,
  EventLeaf,
  EventLeafInput,
  FilterPropertyLeafInput,
  LineFilter,
  LineFilterInput,
  LineFilterNode,
  MomentTest,
  MomentTestInput,
  NumberTestInput,
  OrderCountTestInput,
  OrderLeaf,
  OrderLeafInput,
  OrderRevenueTestInput,
  PresenceTestInput,
  RuleCondition,
  RuleConditionInput,
  SegmentCondition,
  SegmentConditionInput,
  SentByLeafInput,
  SourceDetailLeafInput,
  SourceLeafInput,
  StepMessageLeafInput,
  TagLeafInput,
  TextTestInput,
  WaitForEventCondition,
  WaitForEventConditionInput,
  WithinLastTestInput,
} from '../../generated/site-orval/models.ts'
import {
  isCountSystemEvent,
  isInstanceActivity,
  systemEventChannels,
} from '../../utils/systemEvents.ts'

// The places a Condition is edited in (ADR 0181): a Segment's tests the Contact, a Rule's also the
// Event that fired it, a Branch path's and a Wait for event's also the Event its Enrollment began
// with (ADR 0124, ADR 0180), an Event matcher's filter only the properties of the one Event it
// is about (ADR 0133), and an order test's line filter only the keys of one line of an Order (ADR 0162).
// Each place's generated schema decides what its Condition admits.
interface PlaceConditions {
  segment: SegmentConditionInput
  rule: RuleConditionInput
  branch: BranchConditionInput
  waitForEvent: WaitForEventConditionInput
  elementFilter: ElementFilterInput
  eventFilter: EventFilterInput
  lineFilter: LineFilterInput
}
export type ConditionPlace = keyof PlaceConditions

// A filter's property tests name no subject: they test the one Event or line it is about.
export function isFilterPlace(place: ConditionPlace): boolean {
  return place === 'eventFilter' || place === 'lineFilter' || place === 'elementFilter'
}

// A Condition the builder loads: a Segment's, a Rule's, a Branch path's, a Wait for event's or an
// Event filter, as read or as sent.
export type AnyCondition =
  | SegmentCondition
  | RuleCondition
  | BranchCondition
  | WaitForEventCondition
  | ElementFilter
  | EventFilter
  | LineFilter
  | SegmentConditionInput
  | RuleConditionInput
  | BranchConditionInput
  | WaitForEventConditionInput
  | ElementFilterInput
  | EventFilterInput
  | LineFilterInput

// The empty group matches every contact, in either place.
export const emptyGroup = {
  kind: 'group',
  combinator: ConditionCombinator.and,
  entries: [],
} satisfies SegmentCondition & RuleCondition

// The builder's fields, by the subject a leaf tests. A Contact attribute is its own name; the
// birthday, a Tag and the triggering Event's property are one field each (a Tag's name and a
// property's key are typed in the value); a Custom field and an event action are one field per key,
// named by kind and key so a Custom field keyed like an attribute stays apart, and so are an
// Engagement tracking consent and a Channel state, one field per Channel.
export const subjectFields = {
  birthday: 'birthday',
  tag: 'tag',
  property: 'property',
} as const
const typedPropertyPrefix = 'eventProperty:'

export function typedPropertyField(key: string): string {
  return typedPropertyPrefix + key
}

export function typedPropertyKey(field: string): string | undefined {
  return field.startsWith(typedPropertyPrefix) ? field.slice(typedPropertyPrefix.length) : undefined
}

export const elementPropertyField = 'elementProperty'
export const elementValueField = 'elementValue'
export const listOperator = 'list'

const customFieldIdPrefix = 'customField:'
const eventFieldPrefix = 'event:'
const trackingFieldPrefix = 'engagementTracking:'
const channelStateFieldPrefix = 'channelState:'
const sourceFieldPrefix = 'source:'
const sentByFieldPrefix = 'sentBy:'
const stepMessageFieldPrefix = 'stepMessage:'
const awaitedFieldPrefix = 'awaited:'
const httpFieldPrefix = 'http:'

// An order test (ADR 0162) is edited as a rule on one of three fields, by what it measures: the number
// of the Contact's Orders, whose value holds the count and the window like an event count's, their
// net revenue in a currency (the amount in its minor unit, the currency and the window), and the
// placement of the last one, which a moment test or a window places like a birthday.
export const orderFields = {
  count: 'order:count',
  revenue: 'order:revenue',
  last: 'order:last',
} as const satisfies Record<OrderLeaf['test']['measure'], string>

// The measure an order field edits, none for a field that is no order's. A new measure fails the
// build here until its field is named.
export function orderMeasureOf(field: string): OrderLeaf['test']['measure'] | undefined {
  switch (field) {
    case orderFields.count:
      return 'count'
    case orderFields.revenue:
      return 'revenue'
    case orderFields.last:
      return 'last'
  }
  return undefined
}
const orderFieldPrefix = 'order:'

// A sent-by test is edited as a rule on the field "sentBy:<sender>", whose one operator names the
// Broadcast or Automation picked as its value.
export const sentByOperator = 'is'

// eventFieldId is the field of the event test that counts the action, and eventActionOf the action
// an event field counts.
export function eventFieldId(action: string): string {
  return `${eventFieldPrefix}${action}`
}

export function eventActionOf(field: string): string {
  return field.slice(eventFieldPrefix.length)
}

// sentByFieldId is the field of the test that a sender of the kind sent the message.
export function sentByFieldId(sender: MessageSender): string {
  return `${sentByFieldPrefix}${sender}`
}

// stepMessageFieldId is the field of the test of the message the send Step of the id sent to the
// Enrollment (ADR 0122), whose operator is the engagement it asks for: opened or clicked.
export function stepMessageFieldId(stepId: string): string {
  return `${stepMessageFieldPrefix}${stepId}`
}

// awaitedFieldId is the field of a property test of the Event the Wait for event of the name arrived
// on (ADR 0136, ADR 0181): the name is the field, the property's key is typed in the value, as the
// triggering Event's.
export function awaitedFieldId(name: string): string {
  return `${awaitedFieldPrefix}${name}`
}

// httpFieldId is the field of a test of a key of the body the HTTP step of the name kept of its
// response (ADR 0161, ADR 0181): the name is the field, the key is typed in the value, as an awaited
// Event's property.
export function httpFieldId(name: string): string {
  return `${httpFieldPrefix}${name}`
}

// propertyFieldOf is the field of a property test by whose property it reads (none in a filter): an awaited Event's by
// its Wait for event's name, an HTTP step's response by the step's name, else the triggering Event's.
function propertyFieldOf(of: BranchPropertySource | undefined): string {
  if (of === undefined) {
    return subjectFields.property
  }
  let field: string
  switch (of.kind) {
    case 'awaited':
      field = awaitedFieldId(of.name)
      break
    case 'http':
      field = httpFieldId(of.name)
      break
    case 'trigger':
      field = subjectFields.property
      break
  }
  return field
}

// propertySourceOf is whose property a property test's field names, the reverse of propertyFieldOf.
function propertySourceOf(field: string): BranchPropertySource {
  if (field.startsWith(awaitedFieldPrefix)) {
    return { kind: 'awaited', name: field.slice(awaitedFieldPrefix.length) }
  }
  if (field.startsWith(httpFieldPrefix)) {
    return { kind: 'http', name: field.slice(httpFieldPrefix.length) }
  }
  return { kind: 'trigger' }
}

export function customFieldId(key: string): string {
  return `${customFieldIdPrefix}${key}`
}

// trackingFieldId is the field of the Engagement tracking consent on channel.
export function trackingFieldId(channel: EngagementTrackingChannel): string {
  return `${trackingFieldPrefix}${channel}`
}

// channelStateFieldId is the field of the Channel state on channel (ADR 0213), whose value holds the
// states it is or is not one of.
export function channelStateFieldId(channel: ChannelStateChannel): string {
  return `${channelStateFieldPrefix}${channel}`
}

// sourceFieldId is the field of a test of the Contact's first or last Source (ADR 0425): of its
// kind, or of the detail named.
export function sourceFieldId(position: SourcePosition, detail?: SourceDetail): string {
  return `${sourceFieldPrefix}${position}:${detail ?? 'kind'}`
}

// byName reads a name as a value of a generated enum, or as undefined.
function byName<T extends string>(values: Record<string, T>) {
  return new Map<string, T>(Object.values(values).map((value) => [value, value]))
}

const attributeByName = byName(ContactAttribute)
const sourcePositionByName = byName(SourcePosition)
const sourceDetailByName = byName(SourceDetail)
const trackingChannelByName = byName(EngagementTrackingChannel)
const stateChannelByName = byName(ChannelStateChannel)
const channelStateByName = byName(ChannelState)
const channelStateOperatorByName = byName(ChannelStateOperator)

// An event leaf is edited as a builder rule on the field "event:<action>" whose value holds the
// count and the window. "Performed" and "not performed" are the builder's presets over the leaf:
// at least once and at most zero times; the API knows only atLeast and atMost.
export const eventPresets = { performed: 'performed', notPerformed: 'notPerformed' } as const

const presetBounds = new Map<string, Pick<EventLeaf, 'operator' | 'times'>>([
  [eventPresets.performed, { operator: EventCountOperator.atLeast, times: 1 }],
  [eventPresets.notPerformed, { operator: EventCountOperator.atMost, times: 0 }],
])

// A Condition as the builder hands it out, complete or still being typed.
const zConditionDraft = z.custom<ConditionDraft>(
  (value) => typeof value === 'object' && value !== null && 'entries' in value,
)

// The builder rule's value of an event field: the count and the window, each blank until it is
// typed, and the filter of the Events it counts (ADR 0153) as its own builder leaves it, complete or
// still being typed. A value that does not fit is read as none of them.
const zEventCount = zEventLeaf
  .pick({ times: true, withinDays: true })
  .partial()
  .extend({
    filter: zConditionDraft.optional(),
    channels: z.array(z.enum(ChannelStateChannel)).optional(),
  })
type EventCount = z.infer<typeof zEventCount>

export function eventCount(value: unknown): EventCount {
  const parsed = zEventCount.safeParse(value)
  return parsed.success ? parsed.data : {}
}

// eventCountOf is the value of an event rule, leaving out what is blank and a filter that tests
// nothing.
export function eventCountOf({ times, withinDays, filter, channels }: EventCount): EventCount {
  return {
    ...(channels === undefined ? {} : { channels }),
    ...(times === undefined ? {} : { times }),
    ...(withinDays === undefined ? {} : { withinDays }),
    ...(filter === undefined || testsNothing(filter) ? {} : { filter }),
  }
}

// The builder rule's value of the revenue field: the amount as typed, the currency and the window,
// each blank until it is typed or chosen. The amount is held as it is while it is no decimal yet
// (`12.`), and the form refuses it then. A value that does not fit is read as none of them.
const zOrderRevenueValue = zOrderRevenueTestInput
  .pick({ currency: true, withinDays: true })
  .partial()
  .extend({ amount: z.string().optional(), filter: zConditionDraft.optional() })
export type OrderRevenueValue = z.infer<typeof zOrderRevenueValue>

export function orderRevenue(value: unknown): OrderRevenueValue {
  const parsed = zOrderRevenueValue.safeParse(value)
  return parsed.success ? parsed.data : {}
}

// orderRevenueOf is the value of a revenue rule, leaving out what is blank.
export function orderRevenueOf({
  amount,
  currency,
  withinDays,
  filter,
}: OrderRevenueValue): OrderRevenueValue {
  return {
    ...(amount === undefined ? {} : { amount }),
    ...(currency === undefined || currency === '' ? {} : { currency }),
    ...(withinDays === undefined ? {} : { withinDays }),
    ...(filter === undefined || testsNothing(filter) ? {} : { filter }),
  }
}

// The builder rule's value of the last Order's field is the moment or the days its operator tests,
// as any test's; with a line filter it is that and the filter, `{ when, filter }`.
export function orderLast(value: unknown): { when: unknown; filter?: ConditionDraft } {
  const parsed = z
    .object({ when: z.unknown(), filter: zConditionDraft.optional() })
    .safeParse(value)
  if (!parsed.success || typeof value !== 'object' || value === null || !('when' in value)) {
    return { when: value }
  }
  const { when, filter } = parsed.data
  return filter === undefined ? { when } : { when, filter }
}

// orderLastOf is the value of a last-Order rule, which is its moment or days alone while it has no
// line filter that tests anything.
export function orderLastOf(when: unknown, filter?: ConditionDraft): unknown {
  return filter === undefined || testsNothing(filter) ? when : { when, filter }
}

// testsNothing tells a filter that holds no test, which is no filter: an empty group that is not
// negated holds for every Event.
export function testsNothing(
  filter: Pick<ConditionDraft, 'not'> & { entries: readonly unknown[] },
): boolean {
  return filter.entries.length === 0 && filter.not !== true
}

const eventOperatorByName = byName(EventCountOperator)

// isCountOperator tells the builder's atLeast and atMost, which take a count, from the presets.
export function isCountOperator(operator: string): boolean {
  return eventOperatorByName.has(operator)
}

// An event leaf as read or as a draft holds it: its count is blank while it is typed.
type EventCountLeaf = EventLeaf | Extract<NodeDraft, { kind: 'event' }>

function presetOf(leaf: EventCountLeaf): string | undefined {
  const preset = [...presetBounds].find(
    ([, bound]) => bound.operator === leaf.operator && bound.times === leaf.times,
  )
  return preset?.[0]
}

// A loaded leaf that is a preset's count shows as the preset, whose value is the window and the
// filter alone.
function toEventRule(leaf: EventCountLeaf): Omit<RuleType, 'id'> {
  const preset = presetOf(leaf)
  return {
    field: eventFieldId(leaf.selection.action),
    operator: preset ?? leaf.operator,
    value: eventCountOf({
      times: preset === undefined ? leaf.times : undefined,
      withinDays: leaf.withinDays,
      filter: leaf.filter,
      channels: leaf.selection.kind === 'system' ? leaf.selection.channels : undefined,
    }),
  }
}

// The value of a property rule: the property's key, typed in an input of its own, and the value
// its test compares with. A value that does not fit is read as a blank key.
// contractcopy-ignore-next-line -- a property's key and the value it is tested with, not the alias a Contact is looked up by
const zPropertyValue = z.object({ key: z.string(), value: z.unknown().optional() })
type PropertyValue = z.infer<typeof zPropertyValue>

export function propertyValue(value: unknown): PropertyValue {
  const parsed = zPropertyValue.safeParse(value)
  return parsed.success ? parsed.data : { key: '' }
}

export function propertyValueOf(key: string, value: unknown): PropertyValue {
  return value === undefined ? { key } : { key, value }
}

// A list test stores its nested element draft alongside the list's property key.
export function elementFilterDraft(value: unknown): ConditionDraft {
  const parsed = zConditionDraft.safeParse(value)
  return parsed.success ? parsed.data : emptyGroup
}

// The withinLast test is edited as the builder operator "withinLast", its value the number of
// days; the API has no operator for it, only the test's kind. Every other operator's name is the
// API's, and the names of the typed tests are disjoint, so the operator alone tells the test.
export const withinLastOperator = 'withinLast'

// A builder operator as the test it names: every operator of the contract's typed tests by its
// name, read once from the generated enums, and withinLast.
const booleanPropertyOperators = zBooleanPropertyTestInput.shape.operator

export type NamedOperator =
  | { kind: 'text'; operator: TextOperator }
  | { kind: 'number'; operator: NumberOperator }
  | { kind: 'moment'; operator: MomentOperator }
  | { kind: 'withinLast' }
  | { kind: 'presence'; operator: PresenceOperator }
  | { kind: 'boolean'; operator: z.infer<typeof booleanPropertyOperators> }
export type TestKind = NamedOperator['kind']

// Every test's operators, each named by its builder operator, in the contract's order of each enum.
export const testOperators: { [K in TestKind]: Extract<NamedOperator, { kind: K }>[] } = {
  text: Object.values(TextOperator).map((operator) => ({ kind: 'text', operator })),
  number: Object.values(NumberOperator).map((operator) => ({ kind: 'number', operator })),
  moment: Object.values(MomentOperator).map((operator) => ({ kind: 'moment', operator })),
  withinLast: [{ kind: 'withinLast' }],
  presence: Object.values(PresenceOperator).map((operator) => ({ kind: 'presence', operator })),
  boolean: booleanPropertyOperators.options.map((operator) => ({ kind: 'boolean', operator })),
}

// The builder operator's name of a test's operator.
export function operatorName(named: NamedOperator): string {
  return named.kind === 'withinLast' ? withinLastOperator : named.operator
}

const operatorsByName = new Map<string, NamedOperator>(
  Object.values(testOperators).flatMap((operators: NamedOperator[]) =>
    operators.map((named): [string, NamedOperator] => [operatorName(named), named]),
  ),
)

// namedOperator is the test a builder operator names, or undefined for one that names none (an
// event count's, a Tag's).
export function namedOperator(operator: string): NamedOperator | undefined {
  return operatorsByName.get(operator)
}

// The kinds of test each leaf takes, in the contract's order: its generated test union's. A Custom
// field's type narrows its own further, which the server lists per field and checks at save.
function kindsOf(union: {
  options: readonly { shape: { kind: { options: readonly TestKind[] } } }[]
}) {
  return union.options.flatMap((option) => option.shape.kind.options)
}
export const leafTests = {
  attribute: kindsOf(zAttributeTestInput),
  birthday: kindsOf(zBirthdayTestInput),
  customField: kindsOf(zCustomFieldTestInput),
  property: kindsOf(zPropertyTestInput),
  eventProperty: [...kindsOf(zPropertyTestInput), 'boolean'] satisfies TestKind[],
  engagementTracking: kindsOf(zEngagementTrackingTestInput),
  source: kindsOf(zSourceKindTestInput),
  orderLast: kindsOf(zOrderLastWhenInput),
}

type AnyTest =
  | TextTestInput
  | NumberTestInput
  | MomentTest
  | MomentTestInput
  | WithinLastTestInput
  | PresenceTestInput
  | z.input<typeof zBooleanPropertyTestInput>

// The switches below narrow a union of the contract by its kind, one case per member, and return
// once after the switch: tsc refuses the read of the result while a case is missing, so a kind
// added to the contract and not here fails to compile, and no arm is left that nothing reaches.

// The builder rule's operator and value of a test, read or still being typed.
function testRule(test: AnyTest | TestDraft): Pick<RuleType, 'operator' | 'value'> {
  let rule: Pick<RuleType, 'operator' | 'value'>
  switch (test.kind) {
    case 'text':
    case 'number':
      rule = { operator: test.operator, value: test.value }
      break
    case 'moment':
      rule = { operator: test.operator, value: test.day ?? '' }
      break
    case 'withinLast':
      rule = { operator: withinLastOperator, value: test.days }
      break
    case 'boolean':
    case 'presence':
      rule = { operator: test.operator, value: '' }
      break
  }
  return rule
}

// An order leaf as read or as a draft holds it: its bound or its moment is blank while it is typed.
type OrderNode = OrderLeaf | OrderLeafInput | Extract<NodeDraft, { kind: 'order' }>

// The builder rule of an order leaf: a count as an event count's value (its operator is the
// bound's), the last Order's placement as the moment or the window it is tested by.
function toOrderRule(node: OrderNode): Omit<RuleType, 'id'> {
  const { test } = node
  let rule: Omit<RuleType, 'id'>
  switch (test.measure) {
    case 'count':
      rule = {
        field: orderFields.count,
        operator: test.operator,
        value: eventCountOf({ times: test.times, withinDays: test.withinDays, filter: test.line }),
      }
      break
    case 'revenue':
      rule = {
        field: orderFields.revenue,
        operator: test.operator,
        value: orderRevenueOf({
          amount: test.amount,
          currency: test.currency,
          withinDays: test.withinDays,
          filter: test.line,
        }),
      }
      break
    case 'last': {
      const when = testRule(test.when)
      rule = {
        field: orderFields.last,
        operator: when.operator,
        value: orderLastOf(when.value, test.line),
      }
      break
    }
  }
  return rule
}

// A node of a Condition the builder loads: read, sent, or a draft it handed out.
type AnyNode =
  | BranchConditionNode
  | EventFilterNode
  | LineFilterNode
  | ElementFilterNode
  | NodeDraft

type PropertyMode = 'plain' | 'element' | 'system'

function toPropertyRule(
  node: Extract<AnyNode, { kind: 'property' }>,
  mode: PropertyMode,
): Omit<RuleType, 'id'> {
  const { operator, value } =
    node.test.kind === 'list'
      ? { operator: listOperator, value: node.test.filter }
      : testRule(node.test)
  let field = propertyFieldOf('of' in node ? node.of : undefined)
  if (mode === 'system' && node.key !== undefined) {
    field = typedPropertyField(node.key)
  } else if (mode === 'element') {
    field = node.key === undefined ? elementValueField : elementPropertyField
  }
  return {
    field,
    operator,
    value: field === elementValueField ? value : propertyValueOf(node.key ?? '', value),
  }
}

function toRule(
  node: Exclude<AnyNode, { kind: 'group' }>,
  id: string,
  mode: PropertyMode,
): RuleType {
  let rule: Omit<RuleType, 'id'>
  switch (node.kind) {
    case 'attribute':
      rule = { field: node.attribute, ...testRule(node.test) }
      break
    case 'birthday':
      rule = { field: subjectFields.birthday, ...testRule(node.test) }
      break
    case 'tag':
      rule = { field: subjectFields.tag, operator: node.operator, value: node.name }
      break
    case 'channelState':
      rule = {
        field: channelStateFieldId(node.channel),
        operator: node.operator,
        value: [...node.states],
      }
      break
    case 'engagementTracking':
      rule = { field: trackingFieldId(node.channel), ...testRule(node.test) }
      break
    case 'source':
      rule = { field: sourceFieldId(node.position), ...testRule(node.test) }
      break
    case 'sourceDetail':
      rule = { field: sourceFieldId(node.position, node.detail), ...testRule(node.test) }
      break
    case 'customField':
      rule = { field: customFieldId(node.key), ...testRule(node.test) }
      break
    case 'event':
      rule = toEventRule(node)
      break
    case 'order':
      rule = toOrderRule(node)
      break
    case 'property':
      rule = toPropertyRule(node, mode)
      break
    case 'sentBy':
      rule = { field: sentByFieldId(node.sender), operator: sentByOperator, value: node.id }
      break
    case 'stepMessage':
      rule = { field: stepMessageFieldId(node.step), operator: node.engagement, value: '' }
      break
  }
  return { id, ...rule }
}

// react-querybuilder edits a plain {combinator, rules} tree of field, operator and value; the API's
// tree is typed by leaf and by test. toQuery loads a Condition into the builder, and toDraft reads
// the builder's tree back. Each rule and group is named by its place ("root.1.0"):
// react-querybuilder keys its rows by id and gives a row with none a random one on each render, so a
// Condition loaded twice keeps its rows, and the inputs in them.
export function toQuery(
  condition: AnyCondition | ConditionDraft,
  id = 'root',
  mode: PropertyMode = 'plain',
): RuleGroupType {
  const entries: readonly AnyNode[] = condition.entries
  return {
    id,
    combinator: condition.combinator,
    ...(condition.not === undefined ? {} : { not: condition.not }),
    rules: entries.map((node, at) =>
      node.kind === 'group'
        ? toQuery(node, `${id}.${at}`, mode)
        : toRule(node, `${id}.${at}`, mode),
    ),
  }
}

// A Condition as the builder holds it: an event count, a number, a day or a window the user has not
// typed yet stays blank, and is never filled with a default. toCondition tells a complete draft
// from one still being edited.
type Blank<T, K extends keyof T> = Omit<T, K> & Partial<Pick<T, K>>
type TestDraft =
  | TextTestInput
  | PresenceTestInput
  | z.input<typeof zBooleanPropertyTestInput>
  | Blank<NumberTestInput, 'value'>
  | Blank<MomentTestInput, 'day'>
  | Blank<WithinLastTestInput, 'days'>
type Tested<T extends { test: unknown }> = Omit<T, 'test'> & { test: TestDraft }
type OrderLastDraft = Blank<MomentTestInput, 'day'> | Blank<WithinLastTestInput, 'days'>
// An order test's line filter is a draft too: the builder of the lines hands it out as one.
interface LineDraft {
  line?: ConditionDraft
}
type OrderDraft = Omit<OrderLeafInput, 'test'> & {
  test:
    | (Omit<Blank<OrderCountTestInput, 'times'>, 'line'> & LineDraft)
    | (Omit<Blank<OrderRevenueTestInput, 'amount' | 'currency'>, 'line'> & LineDraft)
    | { measure: 'last'; when: OrderLastDraft; line?: ConditionDraft }
}
type PropertyDraft<T extends { key: unknown; test: unknown }> = Omit<T, 'key' | 'test'> & {
  key?: string
  test: TestDraft | { kind: 'list'; filter: ConditionDraft }
}
type NodeDraft =
  | Tested<AttributeLeafInput>
  | Tested<BirthdayLeafInput>
  | TagLeafInput
  | ChannelStateLeafInput
  | Tested<EngagementTrackingLeafInput>
  | Tested<SourceLeafInput>
  | Tested<SourceDetailLeafInput>
  | Tested<CustomFieldLeafInput>
  | (Omit<Blank<EventLeafInput, 'times'>, 'filter'> & { filter?: ConditionDraft })
  | OrderDraft
  | PropertyDraft<BranchPropertyLeafInput>
  | PropertyDraft<FilterPropertyLeafInput>
  | SentByLeafInput
  | StepMessageLeafInput
  | ConditionDraft
export type ConditionDraft = Omit<RuleConditionInput, 'entries'> & { entries: NodeDraft[] }

const hasOperatorByName = byName(HasOperator)
const combinatorByName = byName(ConditionCombinator)

// numberOf reads a builder value as a number: a number input gives one, a value kept from a text
// operator may be its text. Blank, or anything else, is no number.
function numberOf(value: unknown): number | undefined {
  if (typeof value === 'number') {
    return Number.isFinite(value) ? value : undefined
  }
  if (typeof value !== 'string' || value.trim() === '') {
    return undefined
  }
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : undefined
}

// textOf reads a builder value as a text test's value: a number input on a number field gives a
// number, which the test holds as its text.
function textOf(value: unknown): string {
  if (typeof value === 'number' && Number.isFinite(value)) {
    return String(value)
  }
  return typeof value === 'string' ? value : ''
}

// toTest reads the test a builder operator names, with the value it compares with, or undefined
// for an operator that names no test.
function toTest(operator: string, value: unknown): TestDraft | undefined {
  const named = namedOperator(operator)
  if (named === undefined) {
    return undefined
  }
  let test: TestDraft
  switch (named.kind) {
    case 'text':
      test = { kind: 'text', operator: named.operator, value: textOf(value) }
      break
    case 'number': {
      const number = numberOf(value)
      test = {
        kind: 'number',
        operator: named.operator,
        ...(number === undefined ? {} : { value: number }),
      }
      break
    }
    case 'moment': {
      const day = zMomentTestInput.shape.day.safeParse(value)
      test = {
        kind: 'moment',
        operator: named.operator,
        ...(day.success ? { day: day.data } : {}),
      }
      break
    }
    case 'withinLast': {
      const days = numberOf(value)
      test = { kind: 'withinLast', ...(days === undefined ? {} : { days }) }
      break
    }
    case 'boolean':
      test = { kind: 'boolean', operator: named.operator }
      break
    case 'presence':
      test = { kind: 'presence', operator: named.operator }
      break
  }
  return test
}

// takes reads the test a builder operator names as a test the leaf takes, or undefined.
function takes(kinds: readonly TestKind[], test: TestDraft | undefined): TestDraft | undefined {
  return test !== undefined && kinds.includes(test.kind) ? test : undefined
}

function boundOf(rule: RuleType, count: EventCount) {
  const operator = eventOperatorByName.get(rule.operator)
  if (operator === undefined) {
    return presetBounds.get(rule.operator)
  }
  return { operator, ...(count.times === undefined ? {} : { times: count.times }) }
}

function toEventLeaf(action: string, rule: RuleType): NodeDraft[] {
  const count = eventCount(rule.value)
  const bound = boundOf(rule, count)
  if (!bound) {
    return []
  }
  const span = count.withinDays === undefined ? {} : { withinDays: count.withinDays }
  const filtered = count.filter === undefined ? {} : { filter: count.filter }
  let selection: EventLeaf['selection'] = { kind: 'customer', action }
  if (isCountSystemEvent(action)) {
    selection = {
      kind: 'system',
      action,
      channels: count.channels ?? systemEventChannels(action, 'count'),
    }
  } else if (isInstanceActivity(action)) {
    selection = { kind: 'instanceActivity', action }
  }
  return [{ kind: 'event', selection, ...bound, ...span, ...filtered }]
}

// lineOf is an order test's line filter, left out while its value holds none.
const lineOf = (filter: ConditionDraft | undefined) =>
  filter === undefined ? {} : { line: filter }

// toOrderLeaf reads a builder rule on an order field as the order leaf its operator names.
function toOrderLeaf(rule: RuleType): NodeDraft[] {
  const operator = eventOperatorByName.get(rule.operator)
  let leaf: NodeDraft[] = []
  switch (orderMeasureOf(rule.field)) {
    case 'count': {
      const count = eventCount(rule.value)
      if (operator === undefined) {
        break
      }
      const times = count.times === undefined ? {} : { times: count.times }
      const span = count.withinDays === undefined ? {} : { withinDays: count.withinDays }
      leaf = [
        {
          kind: 'order',
          test: { measure: 'count', operator, ...times, ...span, ...lineOf(count.filter) },
        },
      ]
      break
    }
    case 'revenue': {
      const revenue = orderRevenue(rule.value)
      if (operator === undefined) {
        break
      }
      const amount = revenue.amount === undefined ? {} : { amount: revenue.amount }
      const currency = revenue.currency === undefined ? {} : { currency: revenue.currency }
      const span = revenue.withinDays === undefined ? {} : { withinDays: revenue.withinDays }
      leaf = [
        {
          kind: 'order',
          test: {
            measure: 'revenue',
            operator,
            ...amount,
            ...currency,
            ...span,
            ...lineOf(revenue.filter),
          },
        },
      ]
      break
    }
    case 'last': {
      const last = orderLast(rule.value)
      const when = takes(leafTests.orderLast, toTest(rule.operator, last.when))
      if (when?.kind === 'moment' || when?.kind === 'withinLast') {
        leaf = [{ kind: 'order', test: { measure: 'last', when, ...lineOf(last.filter) } }]
      }
      break
    }
    case undefined:
      break
  }
  return leaf
}

const senderByName = byName(MessageSender)

// toSentByLeaf reads a builder rule as the test that the sender its field names, picked as the
// rule's value, sent the message; nothing until one is picked.
function toSentByLeaf(rule: RuleType): NodeDraft[] {
  const sender = senderByName.get(rule.field.slice(sentByFieldPrefix.length))
  const id = textOf(rule.value)
  return sender === undefined || id === '' ? [] : [{ kind: 'sentBy', sender, id }]
}

// toHaveLeaf reads a builder rule as a leaf the Contact has or not, or as nothing when its
// operator is neither.
function toHaveLeaf(rule: RuleType, leaf: (operator: HasOperator) => NodeDraft): NodeDraft[] {
  const operator = hasOperatorByName.get(rule.operator)
  return operator === undefined ? [] : [leaf(operator)]
}

// namesOf reads a multiselect's value as the names it picks: it hands them out as a list, or as
// one comma-separated text.
function namesOf(value: unknown): unknown[] {
  if (Array.isArray(value)) {
    return value
  }
  return typeof value === 'string' ? value.split(',') : []
}

// statesOf reads a builder value as the Channel states it picks. A name the contract does not hold
// is no state.
function statesOf(value: unknown): ChannelState[] {
  return namesOf(value).flatMap((name) => {
    const state = typeof name === 'string' ? channelStateByName.get(name.trim()) : undefined
    return state === undefined ? [] : [state]
  })
}

// toChannelStateLeaf reads a builder rule as the test that the Contact's state on the Channel its
// field names is, or is not, one of the states picked; nothing until one is picked.
function toChannelStateLeaf(rule: RuleType): NodeDraft[] {
  const channel = stateChannelByName.get(rule.field.slice(channelStateFieldPrefix.length))
  const operator = channelStateOperatorByName.get(rule.operator)
  const states = statesOf(rule.value)
  return channel === undefined || operator === undefined || states.length === 0
    ? []
    : [{ kind: 'channelState', channel, operator, states }]
}

// sourceFieldOf is which Source a source field reads, and which detail of it, none for its kind.
function sourceFieldOf(field: string) {
  const [position = '', detail = ''] = field.slice(sourceFieldPrefix.length).split(':')
  return { position: sourcePositionByName.get(position), detail: sourceDetailByName.get(detail) }
}

function toSourceLeaf(rule: RuleType): NodeDraft[] {
  const { position, detail } = sourceFieldOf(rule.field)
  const kinds = detail === undefined ? leafTests.source : leafTests.attribute
  const test = takes(kinds, toTest(rule.operator, rule.value))
  if (position === undefined || test === undefined) {
    return []
  }
  return detail === undefined
    ? [{ kind: 'source', position, test }]
    : [{ kind: 'sourceDetail', position, detail, test }]
}

function toPropertyLeaf(rule: RuleType): NodeDraft[] {
  const { key, value } = propertyValue(rule.value)
  const fixedKey = typedPropertyKey(rule.field)
  const test =
    rule.operator === listOperator
      ? { kind: 'list' as const, filter: elementFilterDraft(value) }
      : takes(
          leafTests.eventProperty,
          toTest(rule.operator, rule.field === elementValueField ? rule.value : value),
        )
  if (test === undefined) {
    return []
  }
  if (rule.field === elementValueField) {
    return [{ kind: 'property', test }]
  }
  if (rule.field === elementPropertyField || fixedKey !== undefined) {
    return [{ kind: 'property', key: fixedKey ?? key, test }]
  }
  return [
    { kind: 'property', of: propertySourceOf(rule.field), ...(key === '' ? {} : { key }), test },
  ]
}

const engagementByName = byName(MessageEngagement)

// toStepMessageLeaf reads a builder rule as the test of the message of the send Step its field
// names, asking for the engagement its operator names; nothing for an operator that names none.
function toStepMessageLeaf(rule: RuleType): NodeDraft[] {
  const engagement = engagementByName.get(rule.operator)
  const step = rule.field.slice(stepMessageFieldPrefix.length)
  return engagement === undefined ? [] : [{ kind: 'stepMessage', step, engagement }]
}

type LeafKind = Exclude<NodeDraft['kind'], 'group'>

// How a builder rule reads as a leaf of each kind, or as nothing when its operator names no test
// the leaf takes. tsc checks that every kind of leaf is here.
const leaves: Record<LeafKind, (rule: RuleType) => NodeDraft[]> = {
  event: (rule) => toEventLeaf(eventActionOf(rule.field), rule),
  order: toOrderLeaf,
  tag: (rule) =>
    toHaveLeaf(rule, (operator) => ({ kind: 'tag', name: textOf(rule.value), operator })),
  channelState: toChannelStateLeaf,
  property: toPropertyLeaf,
  sentBy: toSentByLeaf,
  stepMessage: toStepMessageLeaf,
  engagementTracking: (rule) => {
    const channel = trackingChannelByName.get(rule.field.slice(trackingFieldPrefix.length))
    const test = takes(leafTests.engagementTracking, toTest(rule.operator, rule.value))
    return channel === undefined || test === undefined
      ? []
      : [{ kind: 'engagementTracking', channel, test }]
  },
  source: (rule) => toSourceLeaf(rule),
  sourceDetail: (rule) => toSourceLeaf(rule),
  customField: (rule) => {
    const test = takes(leafTests.customField, toTest(rule.operator, rule.value))
    const key = rule.field.slice(customFieldIdPrefix.length)
    return test === undefined ? [] : [{ kind: 'customField', key, test }]
  },
  birthday: (rule) => {
    const test = takes(leafTests.birthday, toTest(rule.operator, rule.value))
    return test === undefined ? [] : [{ kind: 'birthday', test }]
  },
  attribute: (rule) => {
    const attribute = attributeByName.get(rule.field)
    const test = takes(leafTests.attribute, toTest(rule.operator, rule.value))
    return attribute === undefined || test === undefined
      ? []
      : [{ kind: 'attribute', attribute, test }]
  },
}

const subjectKinds = new Map<string, LeafKind>(
  Object.values(subjectFields).map((field) => [field, field]),
)

// leafKindOf is the kind of leaf a builder field edits, or undefined for a field that names none.
export function leafKindOf(field: string): LeafKind | undefined {
  if (field.startsWith(eventFieldPrefix)) {
    return 'event'
  }
  if (field.startsWith(orderFieldPrefix)) {
    return 'order'
  }
  if (field.startsWith(customFieldIdPrefix)) {
    return 'customField'
  }
  if (field.startsWith(trackingFieldPrefix)) {
    return 'engagementTracking'
  }
  if (field.startsWith(channelStateFieldPrefix)) {
    return 'channelState'
  }
  if (field.startsWith(sourceFieldPrefix)) {
    return sourceFieldOf(field).detail === undefined ? 'source' : 'sourceDetail'
  }
  if (field.startsWith(sentByFieldPrefix)) {
    return 'sentBy'
  }
  if (field.startsWith(stepMessageFieldPrefix)) {
    return 'stepMessage'
  }
  if (
    field === elementValueField ||
    field === elementPropertyField ||
    typedPropertyKey(field) !== undefined ||
    field.startsWith(awaitedFieldPrefix) ||
    field.startsWith(httpFieldPrefix)
  ) {
    return 'property'
  }
  return attributeByName.has(field) ? 'attribute' : subjectKinds.get(field)
}

// toLeaf reads a builder rule as the leaf its field and operator name, or as nothing when they
// name none.
function toLeaf(rule: RuleType): NodeDraft[] {
  const kind = leafKindOf(rule.field)
  return kind === undefined ? [] : leaves[kind](rule)
}

export function toDraft(query: RuleGroupType): ConditionDraft {
  return {
    kind: 'group',
    combinator: combinatorByName.get(query.combinator) ?? ConditionCombinator.and,
    ...(query.not === undefined ? {} : { not: query.not }),
    entries: query.rules.flatMap((node) => toNodes(node)),
  }
}

// toNodes reads a node of the builder's tree as the node of the draft it is, or as nothing: a
// combinator between rules and a rule that names no leaf yet are in the builder alone.
function toNodes(node: RuleGroupType | RuleType | string): NodeDraft[] {
  if (typeof node === 'string') {
    return []
  }
  return isRuleGroupType(node) ? [toDraft(node)] : toLeaf(node)
}

// ruleAt is the rule of the builder's tree that edits the part of its draft at the path, as the
// contract names it (`entries[1].test.value`), by the rule's id, with the path below the rule's leaf
// (`test.value`); none for a path that names no rule: the Condition's own, a group's. An index counts
// the nodes the draft holds (toNodes), and the ids are the tree's own, so it is read from the tree
// the builder shows.
export function ruleAt(
  query: RuleGroupType,
  path: string,
): { id: string; path: string } | undefined {
  const step = /^entries\[(\d+)\]\.?/.exec(path)
  if (step === null) {
    return undefined
  }
  // A group is a node whatever it holds; only a rule has to be read to tell whether it is one.
  const node = query.rules.filter(
    (held) => typeof held !== 'string' && (isRuleGroupType(held) || toLeaf(held).length > 0),
  )[Number(step[1])]
  const below = path.slice(step[0].length)
  if (node === undefined || typeof node === 'string') {
    return undefined
  }
  if (isRuleGroupType(node)) {
    return ruleAt(node, below)
  }
  return node.id === undefined ? undefined : { id: node.id, path: below }
}

// A rule of the builder whose result depends on an open (ADR 0189): a count of email.opened, or
// the test that a send Step's message was opened. The builder warns in its row.
export function ruleTestsOpen(rule: Pick<RuleType, 'field' | 'operator'>): boolean {
  return (
    rule.field === eventFieldId(SystemEventAction.emailopened) ||
    (rule.field.startsWith(stepMessageFieldPrefix) && rule.operator === MessageEngagement.opened)
  )
}

// A Condition, Event matcher or awaited message whose result depends on an open (ADR 0189).
export function testsOpen(
  test: NodeDraft | { action: string } | Pick<AwaitedMessageInput, 'kind' | 'engagement'>,
): boolean {
  if ('action' in test) {
    return test.action === SystemEventAction.emailopened
  }
  if (test.kind === 'group') {
    return test.entries.some(testsOpen)
  }
  if (test.kind === 'event') {
    return test.selection.action === SystemEventAction.emailopened
  }
  return 'engagement' in test && test.engagement === MessageEngagement.opened
}

// Each place's Condition schema, typed.
const conditionSchemas: { [P in ConditionPlace]: z.ZodType<PlaceConditions[P]> } = {
  segment: zSegmentConditionInput,
  rule: zRuleConditionInput,
  branch: zBranchConditionInput,
  waitForEvent: zWaitForEventConditionInput,
  elementFilter: zElementFilterInput,
  eventFilter: zEventFilterInput,
  lineFilter: zLineFilterInput,
}

// toCondition is the draft as the place's Condition, or undefined while a count, a number, a day,
// a window or a property's key is blank, or while it holds what the place does not admit: the
// generated schema decides. An Event filter's and a line filter's property tests name no subject (subjectless).
export function toCondition<P extends ConditionPlace>(
  draft: ConditionDraft,
  place: P,
): PlaceConditions[P] | undefined {
  const parsed = conditionSchemas[place].safeParse(
    isFilterPlace(place) ? subjectless(draft) : draft,
  )
  return parsed.success ? parsed.data : undefined
}

// draftIssues is what keeps a draft from being the place's Condition, each issue at the part of the
// leaf it is about.
function draftIssues(draft: unknown, place: ConditionPlace) {
  return leafIssues(conditionSchemas[place].safeParse(draft).error?.issues ?? [])
}

// refuseDraft raises draftIssues in the schema of a form whose values are more than the contract's (an
// Automation panel's), `at` the draft's place below what the schema refines, and tells whether there
// were any.
export function refuseDraft(
  context: z.core.$RefinementCtx,
  draft: unknown,
  { place, at = [] }: { place: ConditionPlace; at?: PropertyKey[] },
): boolean {
  const issues = draftIssues(draft, place)
  for (const { path, message } of issues) {
    context.addIssue({ code: 'custom', path: [...at, ...path], message })
  }
  return issues.length > 0
}

// draftErrors is draftIssues as the builder takes a form's errors, for a draft no form holds (the
// Trigger's filters).
export function draftErrors(
  draft: AnyCondition | ConditionDraft,
  place: ConditionPlace,
): Refusal[] {
  return draftIssues(draft, place).map(({ path, message }) => ({
    path: z.core.toDotPath(path),
    message,
  }))
}

// subjectless is the draft with its property tests naming no subject, as an Event filter holds
// them: the builder reads a property test as the triggering Event's, and a filter tests the one
// Event it is about.
export function subjectless(draft: ConditionDraft): ConditionDraft {
  return {
    ...draft,
    entries: draft.entries.map((node): NodeDraft => {
      if (node.kind === 'group') {
        return subjectless(node)
      }
      if (node.kind === 'property' && 'of' in node) {
        return omit(node, ['of'])
      }
      return node
    }),
  }
}
