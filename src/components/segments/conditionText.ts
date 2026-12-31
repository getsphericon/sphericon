import type { TFunction } from 'i18next'

import {
  ConditionCombinator,
  EventCountOperator,
  HasOperator,
} from '../../generated/site-orval/models.ts'
import type {
  BooleanPropertyTest,
  CustomFieldTest,
  EngagementTrackingTest,
  ElementFilter,
  ElementFilterNode,
  EventFilter,
  EventFilterNode,
  EventLeaf,
  LineFilter,
  LineFilterNode,
  OrderLeaf,
  SegmentCondition,
  SegmentConditionNode,
} from '../../generated/site-orval/models.ts'
import { contactSourceKindLabels, sourceKnownLabels } from '../../utils/contactSourceKinds.ts'
import { formatList } from '../../utils/list.ts'
import { operatorLabel } from '../conditions/fieldOperators.ts'

// What conditionText writes with: the catalog, the words of an Event action (useEventActionLabel)
// and the User's Regional format.
export interface ConditionWords {
  t: TFunction
  labelOf: (action: string) => string
  formatDay: (day: string) => string
  formatNumber: (value: number) => string
  formatMoney: (amount: string, currency: string) => string
}

type Group = SegmentCondition | EventFilter | LineFilter | ElementFilter

// conditionText is a Segment's Condition in one line of words, for a page that shows it without the
// builder: each test as its subject, the builder's word for its operator and its value; a nested
// group in brackets, its entries joined by its own and or or. An empty Condition is every contact.
// The switches return once after the switch, as in condition.ts: tsc refuses the read while a kind
// of the contract is missing.
export function conditionText(words: ConditionWords, condition: SegmentCondition): string {
  const { t, labelOf } = words
  if (condition.entries.length === 0 && condition.not !== true) {
    return t(($) => $.segments.matchesEveryContact)
  }

  // A typed test after its subject. A text value is quoted, so where it starts and ends shows.
  const typed = (
    subject: string,
    test: CustomFieldTest | EngagementTrackingTest | BooleanPropertyTest,
  ): string => {
    let text: string
    switch (test.kind) {
      case 'text':
        text = `${subject} ${operatorLabel(t, test)} "${test.value}"`
        break
      case 'number':
        text = `${subject} ${operatorLabel(t, test)} ${words.formatNumber(test.value)}`
        break
      case 'moment':
        text = `${subject} ${operatorLabel(t, test)} ${words.formatDay(test.day)}`
        break
      case 'withinLast':
        text = t(($) => $.segments.conditionText.withinLast, { subject, count: test.days })
        break
      case 'boolean':
      case 'presence':
        text = `${subject} ${operatorLabel(t, test)}`
        break
    }
    return text
  }

  const inWindow = (text: string, days: number | undefined): string =>
    days === undefined
      ? text
      : t(($) => $.segments.conditionText.inLastDays, { test: text, count: days })

  // An event test: how many times, in how many days back, of the Events its filter keeps.
  const event = (leaf: EventLeaf): string => {
    const subject = eventSubject(t, labelOf, leaf.selection.action)
    let text: string
    if (leaf.operator === EventCountOperator.atLeast) {
      text =
        leaf.times === 1
          ? subject
          : t(($) => $.segments.conditionText.atLeast, { event: subject, count: leaf.times })
    } else {
      text =
        leaf.times === 0
          ? t(($) => $.segments.conditionText.never, { event: subject })
          : t(($) => $.segments.conditionText.atMost, { event: subject, count: leaf.times })
    }
    text = inWindow(text, leaf.withinDays)
    if (leaf.filter !== undefined && leaf.filter.entries.length > 0) {
      text = t(($) => $.segments.conditionText.where, {
        test: text,
        filter: joined(leaf.filter, filterNode),
      })
    }
    return text
  }

  // An order test: how many Orders or their revenue in a currency, in how many days back; or when the
  // last one was placed; of the Orders with a line that matches its line filter, if it has one. The
  // revenue of those is "revenue of Orders with…": their whole revenue, not the lines'.
  const order = (leaf: OrderLeaf): string => {
    const { test } = leaf
    const line = test.line !== undefined && test.line.entries.length > 0 ? test.line : undefined
    const filter = line === undefined ? '' : joined(line, lineNode)
    let text: string
    switch (test.measure) {
      case 'last': {
        const last = typed(
          t(($) => $.segments.conditionText.orderLast),
          test.when,
        )
        text =
          line === undefined
            ? last
            : t(($) => $.segments.conditionText.orderWith, { test: last, filter })
        break
      }
      case 'revenue': {
        const amount = words.formatMoney(test.amount, test.currency)
        const atLeast = test.operator === EventCountOperator.atLeast
        if (line === undefined) {
          text = atLeast
            ? t(($) => $.segments.conditionText.orderRevenueAtLeast, { amount })
            : t(($) => $.segments.conditionText.orderRevenueAtMost, { amount })
        } else {
          text = atLeast
            ? t(($) => $.segments.conditionText.orderRevenueWithAtLeast, { amount, filter })
            : t(($) => $.segments.conditionText.orderRevenueWithAtMost, { amount, filter })
        }
        text = inWindow(text, test.withinDays)
        break
      }
      case 'count':
        if (test.operator === EventCountOperator.atLeast) {
          text = t(($) => $.segments.conditionText.orderAtLeast, { count: test.times })
        } else {
          text =
            test.times === 0
              ? t(($) => $.segments.conditionText.noOrders)
              : t(($) => $.segments.conditionText.orderAtMost, { count: test.times })
        }
        text = inWindow(text, test.withinDays)
        if (line !== undefined) {
          text = t(($) => $.segments.conditionText.orderWith, { test: text, filter })
        }
        break
    }
    return text
  }

  function lineNode(entry: LineFilterNode): string {
    let text: string
    switch (entry.kind) {
      case 'group':
        text = bracketed(entry, lineNode)
        break
      case 'property':
        text = typed(entry.key, entry.test)
        break
    }
    return text
  }

  function elementNode(entry: ElementFilterNode): string {
    return entry.kind === 'group'
      ? bracketed(entry, elementNode)
      : typed(entry.key ?? t(($) => $.conditions.elementValue), entry.test)
  }

  function filterNode(entry: EventFilterNode): string {
    let text: string
    switch (entry.kind) {
      case 'group':
        text = bracketed(entry, filterNode)
        break
      case 'property':
        text =
          entry.test.kind === 'list'
            ? t(($) => $.segments.conditionText.list, {
                key: entry.key,
                filter: joined(entry.test.filter, elementNode),
              })
            : typed(entry.key, entry.test)
        break
      case 'sentBy':
        text = t(($) => $.conditions.sentBy[entry.sender])
        break
    }
    return text
  }

  function node(entry: SegmentConditionNode): string {
    let text: string
    switch (entry.kind) {
      case 'group':
        text = bracketed(entry, node)
        break
      case 'attribute':
        text = typed(
          t(($) => $.conditions.attributes[entry.attribute]),
          entry.test,
        )
        break
      case 'birthday':
        text = typed(
          t(($) => $.conditions.fields.birthday),
          entry.test,
        )
        break
      case 'tag':
        text =
          entry.operator === HasOperator.has
            ? t(($) => $.segments.conditionText.hasTag, { name: entry.name })
            : t(($) => $.segments.conditionText.doesNotHaveTag, { name: entry.name })
        break
      case 'channelState': {
        const states = formatList(
          entry.states.map((state) => t(($) => $.channelStates[state])),
          'disjunction',
        )
        text = `${t(($) => $.conditions.channelStateFields[entry.channel])} ${t(($) => $.conditions.channelStateOperators[entry.operator])} ${states}`
        break
      }
      case 'engagementTracking': {
        const subject = t(($) => $.conditions.trackingFields[entry.channel])
        const { test } = entry
        text =
          test.kind === 'text'
            ? `${subject} ${operatorLabel(t, test)} ${t(($) => $.conditions.trackingStates[test.value])}`
            : typed(subject, test)
        break
      }
      case 'source': {
        const subject = t(($) => $.conditions.sourceFields[entry.position].kind)
        const { test } = entry
        text =
          test.kind === 'text'
            ? `${subject} ${operatorLabel(t, test)} ${contactSourceKindLabels(t)[test.value]}`
            : `${subject} ${sourceKnownLabels(t)[test.operator]}`
        break
      }
      case 'sourceDetail':
        text = typed(
          t(($) => $.conditions.sourceFields[entry.position][entry.detail]),
          entry.test,
        )
        break
      case 'customField':
        text = typed(entry.key, entry.test)
        break
      case 'event':
        text = event(entry)
        break
      case 'order':
        text = order(entry)
        break
    }
    return text
  }

  // A group's entries joined by its combinator, the whole negated when it is.
  function joined<G extends Group>(group: G, write: (entry: G['entries'][number]) => string) {
    const word =
      group.combinator === ConditionCombinator.and
        ? t(($) => $.segments.conditionText.and)
        : t(($) => $.segments.conditionText.or)
    const text = group.entries.map((entry) => write(entry)).join(` ${word} `)
    return group.not === true ? t(($) => $.segments.conditionText.not, { condition: text }) : text
  }

  // A nested group, bracketed so that its combinator reads apart from its parent's; a negated one
  // is bracketed by its not already.
  function bracketed<G extends Group>(group: G, write: (entry: G['entries'][number]) => string) {
    const text = joined(group, write)
    return group.not === true ? text : `(${text})`
  }

  return joined(condition, node)
}

// eventSubject names an event test by its action as the builder does: a System event by its words
// ("Opened an email"), a customer's action as it was tracked ('Did "purchase"').
function eventSubject(t: TFunction, labelOf: (action: string) => string, action: string): string {
  const label = labelOf(action)
  return label === action ? t(($) => $.segments.didEvent, { action }) : label
}
