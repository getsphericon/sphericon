import type { TFunction } from 'i18next'

import type { OrderLeaf, SegmentCondition } from '../../generated/site-orval/models.ts'

// conditionSubjects is what a Segment's Condition tests, each once and in the order the tree names
// them: the Contact's attributes, birthday, Tags, Channel states, tracking consents, Custom fields and
// the events it counts. It leaves out how each is tested, so a list can show it in a line; labelOf
// words an event action as the builder does.
export function conditionSubjects(
  t: TFunction,
  labelOf: (action: string) => string,
  condition: SegmentCondition,
): string[] {
  const subjects = new Set<string>()
  const visit = (group: SegmentCondition) => {
    for (const node of group.entries) {
      switch (node.kind) {
        case 'group':
          visit(node)
          break
        case 'attribute':
          subjects.add(t(($) => $.conditions.attributes[node.attribute]))
          break
        case 'birthday':
          subjects.add(t(($) => $.conditions.fields.birthday))
          break
        case 'tag':
          subjects.add(t(($) => $.segments.subjectTag, { name: node.name }))
          break
        case 'channelState':
          subjects.add(t(($) => $.conditions.channelStateFields[node.channel]))
          break
        case 'engagementTracking':
          subjects.add(t(($) => $.conditions.trackingFields[node.channel]))
          break
        case 'customField':
          subjects.add(node.key)
          break
        case 'event':
          subjects.add(eventSubject(t, labelOf, node.selection.action))
          break
        case 'order':
          subjects.add(orderSubject(t, node.test.measure))
          break
      }
    }
  }
  visit(condition)
  return [...subjects]
}

// eventSubject names an event test by its action as the builder does: a System event by its words
// ("Opened an email"), a customer's action as it was tracked ('Did "purchase"').
export function eventSubject(
  t: TFunction,
  labelOf: (action: string) => string,
  action: string,
): string {
  const label = labelOf(action)
  return label === action ? t(($) => $.segments.didEvent, { action }) : label
}

// The subject of an order test, by what it measures.
function orderSubject(t: TFunction, measure: OrderLeaf['test']['measure']): string {
  let subject: string
  switch (measure) {
    case 'count':
      subject = t(($) => $.segments.subjectOrders)
      break
    case 'revenue':
      subject = t(($) => $.segments.subjectOrderRevenue)
      break
    case 'last':
      subject = t(($) => $.segments.subjectLastOrder)
      break
  }
  return subject
}
