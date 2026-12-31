import { Checkbox, Fieldset, Group, Stack, ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import {
  MantineActionElement,
  MantineNotToggle,
  MantineValueSelector,
  QueryBuilderMantine,
} from '@react-querybuilder/mantine'
import type {
  MantineActionProps,
  MantineNotToggleProps,
  MantineValueSelectorProps,
} from '@react-querybuilder/mantine'
import { IconAlertTriangle, IconPlus, IconX } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import type { TFunction } from 'i18next'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  isRuleGroupType,
  QueryBuilder,
  RuleComponents,
  useRule,
  useStopEventPropagation,
} from 'react-querybuilder'
import type {
  Field,
  Operator,
  OptionGroup,
  QueryValidator,
  RuleGroupType,
  RuleProps,
  Translations,
} from 'react-querybuilder'

import { NO_REFUSALS } from '../../forms/refusals.ts'
import type { Refusal } from '../../forms/refusals.ts'
import {
  siteAutomationsListQueryPageSizeMax,
  siteBroadcastsListQueryPageSizeMax,
} from '../../generated/site-orval/forms.ts'
import {
  ChannelState,
  ChannelStateChannel,
  ChannelStateOperator,
  ContactAttribute,
  ContactCoreField,
  ContactEventFieldKind,
  ContactCreatedVia,
  ContactFieldOperation,
  EngagementTrackingChannel,
  EngagementTrackingState,
  SourceDetail,
  SourcePosition,
  EventCountOperator,
  LineKey,
  MessageSender,
  SystemEventAction,
} from '../../generated/site-orval/models.ts'
import type { SegmentRef } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBroadcastsListQueryOptions } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import {
  getSiteEventsActionsQueryOptions,
  getSiteEventsPropertyKeysQueryOptions,
} from '../../generated/site-orval/site-events/site-events.ts'
import { getSiteTagsListQueryOptions } from '../../generated/site-orval/site-tags/site-tags.ts'
import { useEventActionGroups } from '../../hooks/useEventActionLabel.ts'
import { contactSourceKindLabels } from '../../utils/contactSourceKinds.ts'
import { tagSuggestionsParams } from '../../utils/listParams.ts'
import { countableEventActions, systemEventFilterKinds } from '../../utils/systemEvents.ts'
import { Icon } from '../Icon.tsx'
import {
  channelStateFieldId,
  customFieldId,
  elementPropertyField,
  elementValueField,
  eventFieldId,
  eventPresets,
  isFilterPlace,
  orderFields,
  ruleAt,
  ruleTestsOpen,
  sentByFieldId,
  sentByOperator,
  subjectFields,
  typedPropertyField,
  subjectless,
  testsNothing,
  toDraft,
  toQuery,
  trackingFieldId,
  sourceFieldId,
} from './condition.ts'
import type { AnyCondition, ConditionDraft, ConditionPlace } from './condition.ts'
import { ConditionValueEditor } from './ConditionValueEditor.tsx'
import { ErrorLine } from './ErrorLine.tsx'
import {
  attributeOperators,
  birthdayOperators,
  channelStateOperators,
  inputTypeOf,
  inputTypeOfField,
  operatorsOf,
  orderBoundOperators,
  orderLastOperators,
  propertyOperators,
  sourceKindOperators,
  systemPropertyOperators,
  tagOperators,
  trackingOperators,
} from './fieldOperators.ts'
import { ruleErrors } from './ruleErrors.ts'
import type {
  ElementFilterEditorProps,
  EventFilterEditorProps,
  LineFilterEditorProps,
  PropertyValues,
  ValueEditorContext,
} from './valueEditorContext.ts'

// The Channels whose state and consent a condition reads.
const STATE_CHANNELS = Object.values(ChannelStateChannel)
const TRACKING_CHANNELS = Object.values(EngagementTrackingChannel)

// Event conditions count the action (per-field overrides the global operator set): the presets
// "performed" and "not performed", or at least / at most a number of times. EventCountEditor
// edits the count and the window in days (blank = ever).
function eventOperators(t: TFunction): Operator[] {
  return [
    { name: eventPresets.performed, label: t(($) => $.conditions.eventOperators.performed) },
    { name: eventPresets.notPerformed, label: t(($) => $.conditions.eventOperators.notPerformed) },
    { name: EventCountOperator.atLeast, label: t(($) => $.conditions.eventOperators.atLeast) },
    { name: EventCountOperator.atMost, label: t(($) => $.conditions.eventOperators.atMost) },
  ]
}

// The Contact's leaves: its text attributes, its birthday, its Tags, its Channel state and its
// Engagement tracking consent on each Channel.
function contactFields(t: TFunction): Field[] {
  return [
    ...Object.values(ContactAttribute).map((attribute) => ({
      name: attribute,
      label: t(($) => $.conditions.attributes[attribute]),
      operators: attributeOperators(t),
    })),
    {
      name: subjectFields.birthday,
      label: t(($) => $.conditions.fields.birthday),
      operators: birthdayOperators(t),
    },
    // The Contact's Orders (ADR 0162): how many, and when the last one was placed.
    {
      name: orderFields.count,
      label: t(($) => $.conditions.fields.orderCount),
      operators: orderBoundOperators({
        atLeast: t(($) => $.conditions.eventOperators.atLeast),
        atMost: t(($) => $.conditions.eventOperators.atMost),
      }),
      defaultOperator: EventCountOperator.atLeast,
    },
    {
      name: orderFields.revenue,
      label: t(($) => $.conditions.fields.orderRevenue),
      operators: orderBoundOperators({
        atLeast: t(($) => $.conditions.revenueOperators.atLeast),
        atMost: t(($) => $.conditions.revenueOperators.atMost),
      }),
      defaultOperator: EventCountOperator.atLeast,
    },
    {
      name: orderFields.last,
      label: t(($) => $.conditions.fields.orderLast),
      operators: orderLastOperators(t),
    },
    // Whether the Contact has the Tag typed as the value.
    {
      name: subjectFields.tag,
      label: t(($) => $.conditions.fields.tag),
      operators: tagOperators(t),
    },
    // The Contact's first and last Source (ADR 0425): the kind, picked from a list, and what the
    // address or the lead said of it, as text.
    ...Object.values(SourcePosition).flatMap((position) => [
      {
        name: sourceFieldId(position),
        label: t(($) => $.conditions.sourceFields[position].kind),
        operators: sourceKindOperators(t),
        valueEditorType: 'select' as const,
        values: Object.entries(contactSourceKindLabels(t)).map(([name, label]) => ({
          name,
          label,
        })),
      },
      ...Object.values(SourceDetail).map((detail) => ({
        name: sourceFieldId(position, detail),
        label: t(($) => $.conditions.sourceFields[position][detail]),
        operators: attributeOperators(t),
        // The page is compared as it is stored, a whole address, so the input shows one.
        ...(detail === SourceDetail.referrer ? { placeholder: 'https://example.com/page' } : {}),
      })),
    ]),
    // The Contact's state on the Channel as a Broadcast meets it (ADR 0213): one of the states
    // picked from the list, or none of them.
    ...STATE_CHANNELS.map((channel) => ({
      name: channelStateFieldId(channel),
      label: t(($) => $.conditions.channelStateFields[channel]),
      operators: channelStateOperators(t),
      defaultOperator: ChannelStateOperator.is,
      valueEditorType: 'multiselect' as const,
      values: Object.values(ChannelState).map((state) => ({
        name: state,
        label: t(($) => $.channelStates[state]),
      })),
    })),
    // The consent recorded for the Channel's Destination (granted or denied), picked from a list,
    // or whether one is recorded at all.
    ...TRACKING_CHANNELS.map((channel) => ({
      name: trackingFieldId(channel),
      label: t(($) => $.conditions.trackingFields[channel]),
      operators: trackingOperators(t),
      valueEditorType: 'select' as const,
      values: Object.values(EngagementTrackingState).map((state) => ({
        name: state,
        label: t(($) => $.conditions.trackingStates[state]),
      })),
    })),
  ]
}

// A property of the Event, its key typed beside it.
function propertyField(t: TFunction, event: boolean): Field {
  return {
    name: subjectFields.property,
    label: t(($) => $.conditions.fields.property),
    operators: propertyOperators(t, { event }),
  }
}

// The builder's own controls in the UI's language: a selector's title is its name to assistive
// technology, and the adders and removers are buttons.
function builderTranslations(t: TFunction): Partial<Translations> {
  return {
    fields: { title: t(($) => $.conditions.builder.field) },
    operators: { title: t(($) => $.conditions.builder.operator) },
    value: { title: t(($) => $.conditions.builder.value) },
    values: { title: t(($) => $.conditions.builder.values) },
    combinators: { title: t(($) => $.conditions.builder.combinator) },
    notToggle: {
      label: t(($) => $.conditions.builder.negateGroup),
      title: t(($) => $.conditions.builder.negateGroup),
    },
    addRule: {
      label: t(($) => $.conditions.builder.addRule),
      title: t(($) => $.conditions.builder.addRuleTitle),
    },
    addGroup: {
      label: t(($) => $.conditions.builder.addGroup),
      title: t(($) => $.conditions.builder.addGroupTitle),
    },
    removeRule: { title: t(($) => $.conditions.builder.removeRule) },
    removeGroup: { title: t(($) => $.conditions.builder.removeGroup) },
  }
}

// The Contact's fields and a property of the Event.
function contactAndEvent(t: TFunction, contact: Field[]): Field[] {
  return [...contact, propertyField(t, true)]
}

// The fields each place offers, given the Contact's (its attributes, Custom fields and history): a
// Segment's tests the Contact, a Rule's also a property of the Event that fired it, a Branch path's
// and a Wait for event's a property of the Event its Enrollment began with, and an Event filter only
// the properties of the Event it is about.
const placeFields: Record<ConditionPlace, (t: TFunction, contact: Field[]) => Field[]> = {
  segment: (_t, contact) => contact,
  rule: contactAndEvent,
  branch: contactAndEvent,
  waitForEvent: contactAndEvent,
  eventFilter: (t) => [propertyField(t, true)],
  lineFilter: (t) => [propertyField(t, false)],
  elementFilter: (t) => [
    {
      name: elementPropertyField,
      label: t(($) => $.conditions.elementProperty),
      operators: propertyOperators(t),
    },
    {
      name: elementValueField,
      label: t(($) => $.conditions.elementValue),
      operators: propertyOperators(t, { plain: true }),
    },
  ],
}

// What a place reads of the Workspace's catalogue to offer the Contact's fields: an Event filter
// and a line filter offer none.
function testsContact(place: ConditionPlace): boolean {
  return !isFilterPlace(place)
}

interface ConditionBuilderProps {
  workspaceId: string
  // The builder's name to assistive technology, the label its form shows above it: a panel can
  // hold several builders (a Wait for event's awaited Events' filters and its Condition).
  label: string
  // The Condition the builder shows: a read one, or the draft it handed to onChange. Its form holds
  // it, so a reset of the form or a newer Condition read shows here.
  value: AnyCondition | ConditionDraft
  // Every edit, as a draft: toCondition is undefined while an event count, a number, a day or a
  // property's key is blank. An Event filter's property tests name no subject (subjectless).
  onChange: (draft: ConditionDraft) => void
  // Whose Condition it is (ADR 0181): the builder offers what the place admits. A Rule has an
  // Event, whose properties it tests beside the Contact, an Event filter only the Event's
  // properties.
  place: ConditionPlace
  // The values offered for a property's text test, by the property's key: the names of the
  // catalogue a property holds (an Event filter's `tag` of contact.tagged). A suggestion, not a
  // limit: the server checks the name.
  propertyValues?: PropertyValues
  // The keys offered for a property test: those seen on recent Events of the action an Event filter
  // is about. A suggestion, not a limit.
  propertyKeys?: readonly string[]
  // Whether propertyKeys are the only keys: a line filter's are, and the key is chosen from them.
  onlyPropertyKeys?: boolean
  systemPropertyKinds?: Readonly<Record<string, string>>
  // The fields the caller adds after the place's own, built by it and kept stable across renders:
  // an Event filter's what sent a message's System event, a Branch path's what the Enrollment met
  // before the Branch (branchFields.ts). No other place adds any.
  extraFields?: readonly Field[]
  // The form's errors of the Condition, each at its path below it as the contract names it
  // (`entries[1].test.value`): one shows at the editor of the rule it names, or else under the
  // builder.
  errors?: readonly Refusal[]
}

// Module-level, so the builder's memoized rules see the same props on every render.
const getInputType = (_field: string, operator: string, { fieldData }: { fieldData: Field }) =>
  inputTypeOf(operator, fieldData)
const controlElements = {
  fieldSelector: FieldSelector,
  operatorSelector: OperatorSelector,
  notToggle: NotToggle,
  valueEditor: ConditionValueEditor,
  rule: NamedRule,
  addRuleAction: AddAction,
  addGroupAction: AddAction,
  removeRuleAction: RemoveAction,
  removeGroupAction: RemoveAction,
  combinatorSelector: CombinatorSelector,
}

// The compat package's controls take Mantine's props, which set their weight: the builder's rules
// take the eye, its controls do not. Every input of a rule is `xs` and every button `compact-sm`, here and
// in its value editors: a rule is one row of up to six controls, whose texts a larger size cuts. An adder is a `default`
// button, as a page header's Add is.
function AddAction(props: MantineActionProps) {
  return (
    <MantineActionElement
      {...props}
      size="compact-sm"
      variant="default"
      leftSection={<Icon icon={IconPlus} />}
    />
  )
}

// A remover is a gray icon at the end of its row, named by its title. On a rule that tests an open
// it follows the rule's caveat: the caveat stays inside the rule's row, since anything between the
// rules breaks the branch lines.
function RemoveAction(props: MantineActionProps) {
  const { ruleOrGroup } = props
  return (
    <Group gap="xs" wrap="nowrap" ml="auto">
      {'field' in ruleOrGroup && ruleTestsOpen(ruleOrGroup) ? <WeakOpenHint /> : null}
      <MantineActionElement
        {...props}
        label={<Icon icon={IconX} />}
        size="compact-sm"
        variant="subtle"
        color="gray"
        px="xs"
      />
    </Group>
  )
}

const COMBINATOR_WIDTH = 80
// The widths the two selects of a rule start from and shrink in proportion to: a field's name (an
// event's most of all) is longer than an operator's.
const FIELD_WIDTH = 220
const OPERATOR_WIDTH = 145

// The combinator stands between a group's rules (showCombinatorsBetweenRules): a small select that
// reads as the word joining them.
function CombinatorSelector(props: MantineValueSelectorProps) {
  return <MantineValueSelector {...props} size="xs" w={COMBINATOR_WIDTH} />
}

// The field is picked from the Contact's fields and every event the Workspace has tracked, a long
// list: it is searched by typing, which the library's selector leaves off.
function FieldSelector(props: MantineValueSelectorProps) {
  return <MantineValueSelector {...props} size="xs" w={FIELD_WIDTH} searchable />
}

function OperatorSelector(props: MantineValueSelectorProps) {
  return <MantineValueSelector {...props} size="xs" w={OPERATOR_WIDTH} />
}

function NotToggle(props: MantineNotToggleProps) {
  return <MantineNotToggle {...props} size="xs" />
}

// validatorOf is the query builder's validator that hands each rule the form's errors of its leaf: the
// ids are read from the tree the builder shows. `true` is the library's word for a query with nothing
// to say of any rule, which keeps its own map of them, so an edit renders only the rule it changes.
function validatorOf(errors: readonly Refusal[]): QueryValidator {
  return (tree) => {
    if (errors.length === 0 || !isRuleGroupType(tree)) {
      return true
    }
    const reasons = new Map<string, Refusal[]>()
    for (const { path, message } of errors) {
      const rule = ruleAt(tree, path)
      if (rule !== undefined) {
        reasons.set(rule.id, [...(reasons.get(rule.id) ?? []), { path: rule.path, message }])
      }
    }
    return Object.fromEntries(
      [...reasons].map(([id, list]) => [id, { valid: false, reasons: list }]),
    )
  }
}

// The library's documented switch for the branch lines that tie a group's rules together: a class
// of its own stylesheet on the builder, not a style of ours.
const withBranches = { queryBuilder: 'queryBuilder-branches' }

// A rule of the builder, named by its place ("Rule 2.1": the first rule of the second entry's
// group), which react-querybuilder leaves unnamed: a person on a screen reader and a test tell the
// rules apart by it. The library's Rule takes no attributes, and a wrapper around it breaks the branch
// lines, which read `.rule:last-child` among a group's children: so the rule is the library's
// documented custom rule, its own shell (useRule) around its controls (RuleComponents), with the
// classes, data attributes and stopped clicks of the library's Rule. The builder has no drag and drop
// and no field of ours has match modes (a sub-query), so the shell takes no drag ref and renders none.
function NamedRule(props: RuleProps) {
  const { t } = useTranslation()
  const r = useRule(props)
  const removeRule = useStopEventPropagation(r.removeRule)
  const place = r.path.map((at) => at + 1).join('.')
  return (
    <Fieldset
      variant="unstyled"
      m={0}
      aria-label={t(($) => $.conditions.builder.ruleNumbered, { place })}
      // oxlint-disable-next-line react/forbid-component-props -- the library's classes on its own rule shell: its stylesheet lays the row out and draws the branches from them
      className={r.outerClassName}
      data-rule-id={r.id}
      data-level={r.path.length}
      data-path={JSON.stringify(r.path)}
    >
      <RuleComponents {...r} removeRule={removeRule} />
      {/* A test that takes no value has no editor to show its error. */}
      {r.hideValueControls ? <ErrorLine message={ruleErrors(r.validationResult).rest} /> : null}
    </Fieldset>
  )
}

// The caveat on a test of an open (ADR 0189), in the row of the rule that makes it: a Condition may
// test any Channel, so a warning over the whole builder would read as if it were about email. A
// warning icon that shows it on hover and holds it for a screen reader.
function WeakOpenHint() {
  const { t } = useTranslation()
  const warning = t(($) => $.conditions.weakOpenWarning)
  return (
    <Tooltip label={warning} multiline w={320}>
      <ThemeIcon variant="transparent" color="yellow">
        <Icon icon={IconAlertTriangle} />
        <VisuallyHidden>{warning}</VisuallyHidden>
      </ThemeIcon>
    </Tooltip>
  )
}

// ConditionBuilder is the visual Condition editor (react-querybuilder + the official Mantine compat
// package — no hand-rolled condition rows, no custom CSS: the library's stylesheet frames a group and
// draws the branches, from the classes the rule's shell carries). It edits the API's typed rule group
// and hands every edit to its form as a draft.
export function ConditionBuilder({
  workspaceId,
  label,
  value,
  onChange,
  place,
  propertyValues,
  propertyKeys,
  onlyPropertyKeys,
  systemPropertyKinds,
  extraFields,
  errors: given = NO_REFUSALS,
}: ConditionBuilderProps) {
  const { t } = useTranslation()
  const eventGroups = useEventActionGroups()
  // The builder's own tree of the last draft it handed out, which holds what a draft cannot: the
  // preset a count was picked as ("at least 1" on the way to 15 is not "performed"), a rule not
  // complete enough to be a leaf yet (a sent-by test before its sender is picked) and the rows' ids.
  // While the value is that draft the builder shows its tree, and so while both test nothing: a
  // caller that keeps no filter for a group that tests nothing (an event test's, an Automation's)
  // hands back none, whatever its combinator. Any other value (the form's start, a reset, a newer
  // Condition read) is loaded as it is.
  const [edited, setEdited] = useState<{ draft: ConditionDraft; query: RuleGroupType }>()
  let propertyMode: 'plain' | 'element' | 'system' = 'plain'
  if (place === 'elementFilter') {
    propertyMode = 'element'
  } else if (systemPropertyKinds !== undefined) {
    propertyMode = 'system'
  }
  const loaded = useMemo(() => toQuery(value, 'root', propertyMode), [value, propertyMode])
  const echoed =
    edited !== undefined &&
    (isEqual(edited.draft, value) || (testsNothing(edited.draft) && testsNothing(value)))
  const query = echoed ? edited.query : loaded
  // The errors are held until they change by value: a filter's are cut from its test's on each
  // render, and a validator made anew renders every rule again.
  const [errors, setErrors] = useState(given)
  if (!isEqual(errors, given)) {
    setErrors(given)
  }
  const validator = useMemo(() => validatorOf(errors), [errors])
  const unplaced = errors.find(({ path }) => ruleAt(query, path) === undefined)

  // The workspace's distinct event actions become behavioral fields ("event:<action>"), each an
  // event leaf: a count of the action in the events log.
  const actionsQuery = useQuery({
    ...getSiteEventsActionsQueryOptions(workspaceId),
    enabled: testsContact(place),
  })
  // The typed Custom field catalogue (ADR 0006) becomes targetable fields alongside the core
  // fields — one governed attribute list. Each offers the operators the server lists for its type,
  // per typed test; the operator picks the value input (inputTypeOf), a number field's own is a
  // number.
  const customFieldsQuery = useQuery({
    ...getSiteCustomFieldsListQueryOptions(workspaceId),
    enabled: testsContact(place),
  })
  const translations = useMemo(() => builderTranslations(t), [t])
  const fields = useMemo<Field[] | OptionGroup<Field>[]>(() => {
    const customFields = (customFieldsQuery.data?.items ?? []).map<Field>((f) => ({
      name: customFieldId(f.key),
      label: f.name,
      operators: operatorsOf(t, f),
      inputType: inputTypeOfField(f),
    }))
    const contact = [...contactFields(t), ...customFields]
    const selectionFields = systemPropertyKinds
      ? Object.entries(systemPropertyKinds).map(([key, kind]) => ({
          name: typedPropertyField(key),
          label: key,
          operators: systemPropertyOperators(t, kind),
        }))
      : placeFields[place](t, contact)
    const placed = [...selectionFields, ...(extraFields ?? [])]
    // A System event reads as its name ("Opened an email"); a customer's action as it was tracked.
    // The events come in the groups of every picker of Event actions (useEventActionGroups),
    // between the Contact's own fields and what the place adds; a place with no event to offer
    // keeps one plain list.
    // A filter place offers no Contact field, so no event, even with the actions in the cache.
    const actions = testsContact(place)
      ? countableEventActions(actionsQuery.data?.actions ?? [])
      : []
    const events = eventGroups(actions).map(({ group, items }) => ({
      label: group,
      options: items.map<Field>(({ value: action, label: words }) => ({
        name: eventFieldId(action),
        label: words === action ? t(($) => $.segments.didEvent, { action }) : words,
        operators: eventOperators(t),
        defaultOperator: eventPresets.performed,
      })),
    }))
    if (events.length === 0) {
      return placed
    }
    const added = placed.filter((field) => !contact.includes(field))
    return [
      { label: t(($) => $.conditions.fieldGroups.contact), options: contact },
      ...events,
      ...(added.length === 0
        ? []
        : [{ label: t(($) => $.conditions.fieldGroups.other), options: added }]),
    ]
  }, [
    actionsQuery.data,
    customFieldsQuery.data,
    eventGroups,
    t,
    place,
    extraFields,
    systemPropertyKinds,
  ])
  // What the value editors read: the Workspace, the values and keys a property test is offered and
  // the editors of the filters the place admits.
  const context = useMemo<ValueEditorContext>(
    () => ({
      workspaceId,
      ...(propertyValues === undefined ? {} : { propertyValues }),
      ...(propertyKeys === undefined ? {} : { propertyKeys }),
      ...(onlyPropertyKeys === true ? { onlyPropertyKeys } : {}),
      ...(testsContact(place) || place === 'eventFilter'
        ? { elementFilterEditor: ElementFilterBuilder }
        : {}),
      ...(testsContact(place)
        ? { eventFilterEditor: EventFilterBuilder, lineFilterEditor: LineFilterBuilder }
        : {}),
    }),
    [propertyValues, propertyKeys, onlyPropertyKeys, place, workspaceId],
  )
  const operators = useMemo(() => attributeOperators(t), [t])

  return (
    <Fieldset variant="unstyled" m={0} aria-label={label}>
      <Stack gap="xs">
        <QueryBuilderMantine>
          <QueryBuilder
            fields={fields}
            operators={operators}
            getInputType={getInputType}
            query={query}
            enableMountQueryChange={false}
            controlClassnames={withBranches}
            showCombinatorsBetweenRules
            showNotToggle
            controlElements={controlElements}
            translations={translations}
            context={context}
            validator={validator}
            onQueryChange={(next) => {
              const read = toDraft(next)
              const draft = isFilterPlace(place) ? subjectless(read) : read
              setEdited({ draft, query: next })
              onChange(draft)
            }}
          />
        </QueryBuilderMantine>
        <ErrorLine message={unplaced?.message} />
      </Stack>
    </Fieldset>
  )
}

// How many Broadcasts and Automations an Event filter offers: the first page of each list,
// the most a page of the contract holds, as a suggestion.
const BROADCAST_SUGGESTIONS = siteBroadcastsListQueryPageSizeMax
const AUTOMATION_SUGGESTIONS = siteAutomationsListQueryPageSizeMax

// The actions whose `tag` names a Tag of the catalogue.
const TAG_ACTIONS = new Set<string>([
  SystemEventAction.contacttagged,
  SystemEventAction.contactuntagged,
])

// A Broadcast or an Automation as a sent-by test offers it: its id and its name, marked when it is
// archived.
type Sender = Pick<SegmentRef, 'id' | 'name'> & { archivedAt?: string | null }

// senderField is the field of the test that a sender of the kind sent the message, offering the
// senders given.
function senderField(t: TFunction, sender: MessageSender, senders: Sender[]): Field {
  const labels: Record<MessageSender, string> = {
    [MessageSender.broadcast]: t(($) => $.conditions.sentBy.broadcast),
    [MessageSender.automation]: t(($) => $.conditions.sentBy.automation),
  }
  return {
    name: sentByFieldId(sender),
    label: labels[sender],
    operators: [{ name: sentByOperator, label: t(($) => $.conditions.sentByOperator) }],
    valueEditorType: 'select',
    values: senders.map((row) => ({
      name: row.id,
      label: row.archivedAt ? t(($) => $.conditions.archivedSender, { name: row.name }) : row.name,
    })),
  }
}

const suggestionsPage = (pageSize: number, archived: boolean) => ({ pageSize, archived })

// namesSender tells a filter that holds a sent-by test, at any depth.
function namesSender(filter: AnyCondition | ConditionDraft): boolean {
  return filter.entries.some(
    (node: AnyCondition['entries'][number] | ConditionDraft['entries'][number]) =>
      node.kind === 'group' ? namesSender(node) : node.kind === 'sentBy',
  )
}

const NO_KEYS: readonly string[] = []

// EventFilterBuilder is the builder of the filter of the Events of an action (ADR 0133, ADR 0153):
// an Event matcher's, and an event test's in a Condition. It offers the keys seen on recent Events
// of the action, the Workspace's Tags for the `tag` of contact.tagged and contact.untagged and its
// Custom fields for the `customFieldKey` of contact.field_changed, which the server checks, and, on a message's
// System event, the Broadcasts and Automations that may have sent it: the kept ones, and the
// archived ones on request, marked as archived. It hands back the filter as it holds it, its
// property tests naming no subject.
export function EventFilterBuilder({
  workspaceId,
  label,
  action,
  channels,
  value,
  onChange,
  errors = NO_REFUSALS,
}: EventFilterEditorProps) {
  const { t } = useTranslation()
  // Whether archived senders are offered is the editor's own choice, not the filter's: it starts on
  // when the filter names a sender, which may be archived, so that its name shows.
  const [archived, setArchived] = useState(() => namesSender(value))
  const actions = useQuery(getSiteEventsActionsQueryOptions(workspaceId))
  const propertyKinds = systemEventFilterKinds(action, channels)
  const keys = useQuery({
    ...getSiteEventsPropertyKeysQueryOptions(workspaceId, { action }),
    enabled: propertyKinds === undefined,
  })
  const message = actions.data?.messageActions.includes(action) ?? false
  const tags = useQuery({
    ...getSiteTagsListQueryOptions(workspaceId, tagSuggestionsParams()),
    enabled: TAG_ACTIONS.has(action),
  })
  const fields = useQuery({
    ...getSiteCustomFieldsListQueryOptions(workspaceId),
    enabled: action === SystemEventAction.contactfield_changed,
  })
  const broadcasts = useQuery({
    ...getSiteBroadcastsListQueryOptions(
      workspaceId,
      suggestionsPage(BROADCAST_SUGGESTIONS, false),
    ),
    enabled: message,
  })
  const automations = useQuery({
    ...getSiteAutomationsListQueryOptions(
      workspaceId,
      suggestionsPage(AUTOMATION_SUGGESTIONS, false),
    ),
    enabled: message,
  })
  const oldBroadcasts = useQuery({
    ...getSiteBroadcastsListQueryOptions(workspaceId, suggestionsPage(BROADCAST_SUGGESTIONS, true)),
    enabled: message && archived,
  })
  const oldAutomations = useQuery({
    ...getSiteAutomationsListQueryOptions(
      workspaceId,
      suggestionsPage(AUTOMATION_SUGGESTIONS, true),
    ),
    enabled: message && archived,
  })
  const offered = useMemo<PropertyValues>(() => {
    const values: PropertyValues = {}
    if (TAG_ACTIONS.has(action)) {
      values.tag = (tags.data?.items ?? []).map((tag) => tag.name)
    }
    if (action === SystemEventAction.contactfield_changed) {
      values.fieldKind = Object.values(ContactEventFieldKind)
      values.coreField = Object.values(ContactCoreField)
      values.customFieldKey = (fields.data?.items ?? []).map((field) => field.key)
      values.operation = Object.values(ContactFieldOperation)
    }
    if (action === SystemEventAction.contactcreated) {
      values.createdVia = Object.values(ContactCreatedVia)
    }
    return values
  }, [action, tags.data, fields.data])
  const senderFields = useMemo<Field[]>(() => {
    if (!message) {
      return []
    }
    const old = (rows: Sender[] = []) => (archived ? rows : [])
    return [
      senderField(t, MessageSender.broadcast, [
        ...(broadcasts.data?.items ?? []),
        ...old(oldBroadcasts.data?.items),
      ]),
      senderField(t, MessageSender.automation, [
        ...(automations.data?.items ?? []),
        ...old(oldAutomations.data?.items),
      ]),
    ]
  }, [
    message,
    archived,
    broadcasts.data,
    automations.data,
    oldBroadcasts.data,
    oldAutomations.data,
    t,
  ])

  return (
    <Stack gap="xs">
      {message ? (
        <Checkbox
          label={t(($) => $.conditions.showArchivedSenders)}
          checked={archived}
          onChange={(event) => setArchived(event.currentTarget.checked)}
        />
      ) : null}
      <ConditionBuilder
        workspaceId={workspaceId}
        label={label}
        place="eventFilter"
        value={value}
        propertyValues={offered}
        propertyKeys={keys.data?.keys ?? NO_KEYS}
        {...(propertyKinds ? { systemPropertyKinds: propertyKinds } : {})}
        extraFields={senderFields}
        onChange={onChange}
        errors={errors}
      />
    </Stack>
  )
}

// The keys of a line of an Order, which a line filter tests (ADR 0162): the contract's LineKeys, and
// no other, since a key a line never keeps would match nothing.
const LINE_KEYS: readonly string[] = Object.values(LineKey)

// LineFilterBuilder is the builder of the filter of the lines of an order test's Orders (ADR 0162):
// property tests of the keys of one line, under groups, as an Event filter's are of an Event's.
function LineFilterBuilder({
  workspaceId,
  label,
  value,
  onChange,
  errors = NO_REFUSALS,
}: LineFilterEditorProps) {
  return (
    <ConditionBuilder
      workspaceId={workspaceId}
      label={label}
      place="lineFilter"
      value={value}
      propertyKeys={LINE_KEYS}
      onlyPropertyKeys
      onChange={onChange}
      errors={errors}
    />
  )
}

// ElementFilterBuilder edits the group that one candidate element must pass.
function ElementFilterBuilder({
  workspaceId,
  label,
  value,
  onChange,
  errors = NO_REFUSALS,
}: ElementFilterEditorProps) {
  return (
    <ConditionBuilder
      workspaceId={workspaceId}
      label={label}
      place="elementFilter"
      value={value}
      onChange={onChange}
      errors={errors}
    />
  )
}
