import { omit } from 'es-toolkit'
import type * as z from 'zod'

import { emptyGroup, testsNothing } from '../../components/conditions/condition.ts'
import {
  BranchConditionInput as zBranchConditionInput,
  DateOccurrenceInput as zDateOccurrenceInput,
  EntryPolicy as zEntryPolicy,
  EventFilterInput as zEventFilterInput,
  WaitForEventAwaitsInput as zWaitForEventAwaitsInput,
  WaitForEventConditionInput as zWaitForEventConditionInput,
  WaitUntilTimeOfDayInput as zWaitUntilTimeOfDayInput,
} from '../../generated/site-orval/forms.ts'
import type {
  AutomationHttpHeader,
  AutomationPath,
  AutomationPathInput,
  AutomationStep,
  AutomationStepInput,
  BranchConditionInput,
  AutomationTriggerInput,
  ChannelStateChannel,
  AutomationVersion,
  DateFieldInput,
  DateOccurrence,
  DateOccurrenceInput,
  DateRecurrence,
  EmailBlock,
  EntryPolicy,
  AutomationExitMatcher,
  AutomationExitMatcherInput,
  EventMatcher,
  EventMatcherInput,
  IntegrationChannel,
  MessageEngagement,
  MessageStyle,
  SendingSourceKind,
  SegmentTrigger,
  SetFieldStepPropertyInput,
  SetFieldStepValue,
  SetFieldStepValueInput,
  TelegramButton,
  WaitEventMatcher,
  WaitEventMatcherInput,
  WaitForEventAwaitsInput,
  WaitForEventConditionInput,
  WaitForEventStep as WaitForEventStepRead,
  WaitUntilMoment,
  WaitUntilMomentInput,
  Weekday,
} from '../../generated/site-orval/models.ts'
import { fieldNameOfPath } from '../../utils/apiErrors.ts'
import { automationEventSelection, automationStartSelection } from './eventSelection.ts'

// The editor's model is the version's Step tree (ADR 0122): the Trigger with its exit and goal
// events, and the root path of Steps, each Step with the id it keeps across versions. The canvas
// draws it and the side panel edits it; nothing else holds the flow.

// Whether an offset counts days before the date (-1) or after it (1).
export type OffsetSign = -1 | 1

// A date a Contact holds, as the date form edits it (ADR 0126): the one model of the date Trigger
// and of a Wait until on a date. The field is null until one is chosen, the offset is whole days
// (null while blank) before or after the date, by its sign, and the local time is `HH:MM` ('' while
// blank).
export interface DateDraft {
  field: DateFieldInput | null
  recurrence: DateRecurrence
  days: number | null
  sign: OffsetSign
  localTime: string
}

// A Wait until's time of day as its form edits it: the local time ('' while blank) and the
// weekdays it counts on, none being every day.
export interface TimeOfDayDraft {
  localTime: string
  weekdays: Weekday[]
}

// What the side panel edits of each kind: every field a person types, as the form holds it.
export interface StepDrafts {
  // `integrationId` null is the Channel's default (ADR 0081). The message is its preview text, its
  // style (a new step's the Brand kit's) and `doc`, its document of Email blocks, null while nothing
  // is written; the server renders the body from them (ADR 0218).
  email: {
    integrationId: string | null
    subject: string
    previewText: string
    style: MessageStyle
    doc: EmailBlock[] | null
  }
  telegram: {
    integrationId: string | null
    text: string
    unsubscribeButton: string
    imageUrl: string
    buttons: TelegramButton[]
    linkPreview: boolean
  }
  sms: { integrationId: string | null; text: string; linkTracking: boolean }
  // The server never reads back an HTTP step's URL, header values or signing secret: they read
  // blank, and a blank one keeps what is stored under the Step's id. A `stored` step is one read
  // so. Its name, which later Steps read its response by, is fixed once the Step is saved (ADR
  // 0161).
  http: {
    stored: boolean
    name: string
    url: string
    headers: AutomationHttpHeader[]
    body: string
    secret: string
  }
  wait: { seconds: number | null }
  // The form the Wait until waits on, and the draft of each form: switching keeps the other's.
  wait_until: {
    form: WaitUntilMomentInput['form']
    timeOfDay: TimeOfDayDraft
    date: DateDraft
  }
  apply_tag: { tag: string }
  remove_tag: { tag: string }
  // The Automation to enroll the Contact in ('' while none is picked).
  enroll: { automationId: string }
  // The Custom field's key ('' while none is picked), and what it writes (ADR 0125): the kind of
  // write, and each kind's own draft, so that switching keeps the other's. A literal is as the
  // field's type reads it (a number, a boolean, a string) and undefined while unset (the form never
  // sends `"42"` for a number); a property's source is where it is read from (`trigger`, the Event
  // the Enrollment began with) and its key as typed.
  set_field: {
    field: string
    write: SetFieldStepValueInput['kind']
    literal: unknown
    source: SetFieldStepPropertyInput['subject']
    key: string
  }
  // The Memberships to mail (none while blank; one who left stays listed until the Step is saved
  // without them) and the text of the Notice.
  notify: { membershipIds: string[]; text: string }
  // The Channel whose Destination opts out, what the Contact leaves (SMS and Telegram take
  // `everything` only) and, for an `automation` or a `topic` source, the Automation or the Topic ('' while
  // none is picked).
  record_opt_out: {
    channel: ChannelStateChannel
    sourceKind: SendingSourceKind
    automationId: string
    topicId: string
  }
}

// The kinds the side panel edits in a form of their own: those it has a draft of.
export type EditedKind = keyof StepDrafts

// A Step the editor edits in its kind's form, by kind.
export type EditedStep = {
  [K in EditedKind]: { id: string; kind: K; draft: StepDrafts[K] }
}[EditedKind]

// A path of Steps, with the id it keeps across versions: the root, or a path of a fork.
export type FlowPath = Pick<AutomationPath, 'id'> & { steps: FlowStep[] }

// A Condition as a panel's form holds it: the builder's draft (the empty group for none, complete
// or still being typed), typed as the contract's input. The generated schema reaches its entries
// through a lazy schema typed any, so the form's type of it stops at its entries, as TanStack Form's
// field names need: they are every path of the values, and a recursive type has no end of them.
export type BranchConditionDraft = z.input<typeof zBranchConditionInput>
export type WaitForEventConditionDraft = z.input<typeof zWaitForEventConditionInput>

// A Branch's listed path (ADR 0124): its Condition as the builder leaves it and its Steps.
export interface BranchPathDraft extends FlowPath {
  condition: BranchConditionDraft
}

// A Split's path: its weight as typed (null while blank) and its Steps.
export interface SplitPathDraft extends FlowPath {
  weight: number | null
}

// A Branch: its listed paths in the order their Conditions are tested, `otherwise`, and the unknown
// path, there only while a Condition can be unknown (the server says when).
export interface BranchStep {
  id: string
  kind: 'branch'
  paths: BranchPathDraft[]
  otherwise: FlowPath
  unknown: FlowPath | null
}

// A Split: its weighted paths, in order (the first is compared with the others, ADR 0192).
export interface SplitStep {
  id: string
  kind: 'split'
  // The Conversion window in days as typed (null while blank, ADR 0192).
  conversionWindowDays: number | null
  paths: SplitPathDraft[]
}

// A fork whose listed paths a person adds, removes and gives a Condition or a weight.
export type ListedFork = BranchStep | SplitStep

// What a Wait for event awaits (ADR 0124): an Event, or an open or click of a message.
export type AwaitedForm = WaitForEventAwaitsInput['kind']

// The forms of what a Wait for event awaits, in the contract's order.
export const AWAITED_FORMS: AwaitedForm[] = zWaitForEventAwaitsInput.options.map(
  (option) => option.shape.kind.value,
)

// What a Wait for event's panel edits (ADR 0124): its name, fixed once the Step is saved (ADR 0136);
// its timeout in seconds (null while blank); the form of what it awaits, and the draft of each form:
// switching keeps the other's. The Event form's are the Event matchers it awaits (ADR 0180), each as
// an exit's draft, and its Condition as the builder leaves it (the empty group for none, complete or
// still being typed); the open or click form's are the send Step whose message it awaits ('' while none is
// picked) and whether it awaits an open or a click.
export interface WaitForEventDraft {
  name: string
  timeoutSeconds: number | null
  form: AwaitedForm
  matchers: EndingDraft[]
  condition: WaitForEventConditionDraft
  messageStep: string
  engagement: MessageEngagement
}

// A Wait for event: what its panel edits, its `arrived` and `timedOut` paths, and its unknown path,
// which only the open or click form has, and which a version stored without it may lack (Publish
// refuses that).
export interface WaitForEventStep {
  id: string
  kind: 'wait_for_event'
  draft: WaitForEventDraft
  arrived: FlowPath
  timedOut: FlowPath
  unknown: FlowPath | null
}

// A Step whose paths rejoin after it.
export type ForkStep = ListedFork | WaitForEventStep

// An End: it finishes its path, and is its last Step.
type EndStep = Pick<AutomationPath, 'id'> & { kind: 'end' }

// A Step of a kind newer than the editor, kept as stored: the version holding it is read-only here
// (ADR 0124), so no edit or save can drop it.
interface KeptStep {
  id: string
  kind: 'kept'
  step: AutomationStep
}

export type FlowStep = EditedStep | ForkStep | EndStep | KeptStep

// The kinds a person puts on the canvas.
export type InsertedKind = EditedKind | ForkStep['kind'] | EndStep['kind']

// An Event filter as a panel holds it (ADR 0133): the builder's draft (the empty group for none,
// complete or still being typed), typed as the contract's input, whose type stops at its entries as
// a Condition's does (BranchConditionDraft).
export type EventFilterDraft = z.input<typeof zEventFilterInput>

// An Event matcher as a panel holds it (ADR 0133): an exit or goal event of the Trigger node, or one a
// Wait for event awaits. Its action, and its filter as the builder leaves it.
export type EndingDraft = Pick<AutomationExitMatcherInput, 'coversAutomationEmail'> & {
  action: string
  channels?: ChannelStateChannel[] | undefined
  filter: EventFilterDraft
}

// The Trigger as its panel edits it, by kind: an Event matcher that enrolls a Contact (ADR 0133),
// with its Entry policy and cooldown in hours (ADR 0127, null while blank, the server's default)
// and its Enrollment key ('' for none, ADR 0165); or a date the Contact holds (ADR 0126), which has
// none of them. Switching the kind keeps the other kind's draft. The events that end an Enrollment early or
// at its goal (#751) are either kind's.
export interface TriggerDraft {
  kind: AutomationTriggerInput['kind']
  action: string
  channels?: ChannelStateChannel[] | undefined
  filter: EventFilterDraft
  entryPolicy: EntryPolicy
  cooldownHours: number | null
  enrollmentKey: string
  date: DateDraft
  segment?: { id: string; trigger?: SegmentTrigger } | undefined
  // The Segment Trigger of the live version while a draft is edited: the version it pinned, which
  // the draft's own Trigger (null until Publish) hides (ADR 0316).
  liveSegment?: SegmentTrigger | undefined
  exits: EndingDraft[]
  goal: EndingDraft | null
}

export interface Flow {
  trigger: TriggerDraft
  path: FlowPath
}

// A stored path as the editor holds it.
function flowPathOf(path: AutomationPath): FlowPath {
  return { id: path.id, steps: path.steps.map((step) => flowStepOf(step)) }
}

// flowStepOf is a stored Step as the editor holds it: a draft of what its kind's form edits, as
// read, and a Step of a kind newer than the editor kept.
function flowStepOf(step: AutomationStep): FlowStep {
  const { id } = step
  switch (step.type) {
    case 'email':
      return {
        id,
        kind: 'email',
        draft: {
          integrationId: step.integrationId,
          subject: step.subject,
          previewText: step.previewText,
          style: step.style,
          doc: step.doc,
        },
      }
    case 'telegram':
      return {
        id,
        kind: 'telegram',
        draft: {
          integrationId: step.integrationId,
          text: step.text,
          unsubscribeButton: step.unsubscribeButton,
          imageUrl: step.imageUrl,
          buttons: step.buttons,
          linkPreview: step.linkPreview,
        },
      }
    case 'sms':
      return {
        id,
        kind: 'sms',
        draft: {
          integrationId: step.integrationId,
          text: step.text,
          linkTracking: step.linkTracking,
        },
      }
    case 'http':
      return {
        id,
        kind: 'http',
        draft: {
          stored: true,
          name: step.name,
          url: step.url,
          headers: step.headers,
          body: step.body,
          secret: step.secret,
        },
      }
    case 'wait':
      return { id, kind: 'wait', draft: { seconds: step.seconds } }
    case 'wait_until':
      return { id, kind: 'wait_until', draft: waitUntilDraftOf(step.until) }
    case 'apply_tag':
      return { id, kind: 'apply_tag', draft: { tag: step.tag } }
    case 'remove_tag':
      return { id, kind: 'remove_tag', draft: { tag: step.tag } }
    case 'end':
      return { id, kind: 'end' }
    case 'branch':
      return {
        id,
        kind: 'branch',
        paths: step.paths.map((path) => ({
          ...flowPathOf(path),
          condition: path.condition,
        })),
        otherwise: flowPathOf(step.otherwise),
        unknown: step.unknown ? flowPathOf(step.unknown) : null,
      }
    case 'split':
      return {
        id,
        kind: 'split',
        conversionWindowDays: step.conversionWindowDays,
        paths: step.paths.map((path) => ({ ...flowPathOf(path), weight: path.weight })),
      }
    case 'wait_for_event':
      return waitForEventOf(step)
    case 'enroll':
      return { id, kind: 'enroll', draft: { automationId: step.automationId } }
    case 'set_field':
      return { id, kind: 'set_field', draft: setFieldDraftOf(step.field, step.value) }
    case 'notify':
      return {
        id,
        kind: 'notify',
        draft: { membershipIds: step.membershipIds, text: step.text },
      }
    case 'record_opt_out':
      return {
        id,
        kind: 'record_opt_out',
        draft: {
          channel: step.channel,
          sourceKind: step.sendingSource.kind,
          automationId: step.sendingSource.automationId ?? '',
          topicId: step.sendingSource.topicId ?? '',
        },
      }
  }
  return { id, kind: 'kept', step }
}

// The draft of a Set field's stored write: its own kind's, and the other kinds' new.
function setFieldDraftOf(field: string, value: SetFieldStepValue): StepDrafts['set_field'] {
  const blank = { ...newSetFieldDraft(), field, write: value.kind }
  switch (value.kind) {
    case 'literal':
      return { ...blank, literal: value.value }
    case 'property':
      return { ...blank, source: value.subject, key: value.key }
    case 'clear':
    default:
      return blank
  }
}

// A new Set field: no Custom field picked, writing a value of the field's type, read from the
// Event the Enrollment began with where it copies a property.
export function newSetFieldDraft(): StepDrafts['set_field'] {
  return { field: '', write: 'literal', literal: undefined, source: { kind: 'trigger' }, key: '' }
}

// The draft of each form of what a new Wait for event awaits: an Event, a row of which it asks for,
// and no send Step picked yet, awaiting an open.
export function newAwaitedDrafts(): Pick<
  WaitForEventDraft,
  'matchers' | 'condition' | 'messageStep' | 'engagement'
> {
  return {
    matchers: [{ action: '', filter: emptyGroup }],
    condition: emptyGroup,
    messageStep: '',
    engagement: 'opened',
  }
}

// A stored Wait for event as the editor holds it: what its panel edits, its own form's draft and
// the other form's new, and its paths.
function waitForEventOf(step: WaitForEventStepRead): WaitForEventStep {
  const { awaits } = step
  const drafts = newAwaitedDrafts()
  return {
    id: step.id,
    kind: 'wait_for_event',
    draft: {
      name: step.name,
      timeoutSeconds: step.timeoutSeconds,
      form: awaits.kind,
      ...drafts,
      ...(awaits.kind === 'event'
        ? {
            matchers: awaits.matchers.map((matcher) => endingDraft(matcher)),
            condition: awaits.condition ?? emptyGroup,
          }
        : { messageStep: awaits.step, engagement: awaits.engagement }),
    },
    arrived: flowPathOf(step.arrived),
    timedOut: flowPathOf(step.timedOut),
    unknown: step.unknown ? flowPathOf(step.unknown) : null,
  }
}

// A date a new Trigger or Wait until starts with: no field and no local time chosen yet, every
// year, on the date itself.
export function newDateDraft(): DateDraft {
  return { field: null, recurrence: 'yearly', days: 0, sign: 1, localTime: '' }
}

// A new Wait until's time of day: no local time chosen yet, every day.
export function newTimeOfDayDraft(): TimeOfDayDraft {
  return { localTime: '', weekdays: [] }
}

// The draft of a stored date: its offset as days before or after the date.
function dateDraftOf({ field, recurrence, offsetDays, localTime }: DateOccurrence): DateDraft {
  return {
    field,
    recurrence,
    days: Math.abs(offsetDays),
    sign: offsetDays < 0 ? -1 : 1,
    localTime,
  }
}

// The draft of a stored Wait until's moment: its own form's, and the other form's new.
function waitUntilDraftOf(until: WaitUntilMoment): StepDrafts['wait_until'] {
  if (until.form === 'date') {
    return { form: 'date', timeOfDay: newTimeOfDayDraft(), date: dateDraftOf(until) }
  }
  const { localTime, weekdays } = until
  return { form: 'time_of_day', timeOfDay: { localTime, weekdays }, date: newDateDraft() }
}

// The date a draft saves, or null while it is not one the contract takes (no field, no local
// time, a blank offset): such a draft is never saved.
function dateOccurrenceOf(draft: DateDraft): DateOccurrenceInput | null {
  const { field, recurrence, days, sign, localTime } = draft
  // A zero offset is the date itself, whatever its sign.
  const offsetDays = days === 0 ? 0 : sign * Number(days)
  const parsed = zDateOccurrenceInput.safeParse({
    field,
    recurrence,
    offsetDays: days === null ? undefined : offsetDays,
    localTime,
  })
  return parsed.success ? parsed.data : null
}

// The moment a Wait until's draft saves, by its form; null as for dateOccurrenceOf.
function waitUntilMomentOf(draft: StepDrafts['wait_until']): WaitUntilMomentInput | null {
  if (draft.form === 'date') {
    const date = dateOccurrenceOf(draft.date)
    return date === null ? null : { form: 'date', ...date }
  }
  const parsed = zWaitUntilTimeOfDayInput.safeParse({ form: 'time_of_day', ...draft.timeOfDay })
  return parsed.success ? parsed.data : null
}

// The Trigger of a version as its panel edits it: the stored kind's draft, and the other kind's
// new.
function triggerDraftOf(version: AutomationVersion): TriggerDraft {
  const { trigger } = version
  const endings = {
    exits: version.exitEvents.map((exit) => ({
      ...endingDraft(exit),
      ...(exit.coversAutomationEmail ? { coversAutomationEmail: true } : {}),
    })),
    goal: version.goalEvent === null ? null : endingDraft(version.goalEvent),
  }
  if (trigger.kind === 'segment') {
    return {
      kind: 'segment',
      action: '',
      filter: emptyGroup,
      entryPolicy: trigger.entryPolicy,
      cooldownHours: trigger.cooldownHours,
      enrollmentKey: '',
      date: newDateDraft(),
      segment: { id: trigger.segment.id, trigger },
      ...endings,
    }
  }
  if (trigger.kind === 'date') {
    return {
      kind: 'date',
      action: '',
      filter: emptyGroup,
      entryPolicy: 'once',
      cooldownHours: null,
      enrollmentKey: '',
      date: dateDraftOf(trigger),
      ...endings,
    }
  }
  return {
    kind: 'event',
    action: trigger.selection.action,
    channels: trigger.selection.kind === 'system' ? trigger.selection.channels : undefined,
    filter: trigger.filter ?? emptyGroup,
    entryPolicy: trigger.entryPolicy,
    cooldownHours: trigger.cooldownHours,
    enrollmentKey: trigger.enrollmentKey,
    date: newDateDraft(),
    ...endings,
  }
}

// flowOf is the version the editor opens: its Trigger and its root path, each Step by its id.
export function flowOf(version: AutomationVersion): Flow {
  return {
    trigger: triggerDraftOf(version),
    path: flowPathOf(version.steps),
  }
}

// Whether the Step is a fork: a Step whose paths rejoin after it.
export function isFork(step: FlowStep): step is ForkStep {
  return step.kind === 'branch' || step.kind === 'split' || step.kind === 'wait_for_event'
}

// forkPaths are the paths of a fork, in the order the canvas draws them: a Branch's listed paths,
// `otherwise`, then the unknown path; a Split's paths; a Wait for event's `arrived`, `timedOut`,
// then the unknown path. Any other Step has none.
export function forkPaths(step: FlowStep): FlowPath[] {
  if (step.kind === 'branch') {
    return [...step.paths, step.otherwise, ...(step.unknown ? [step.unknown] : [])]
  }
  if (step.kind === 'wait_for_event') {
    return [step.arrived, step.timedOut, ...(step.unknown ? [step.unknown] : [])]
  }
  return step.kind === 'split' ? step.paths : []
}

// allSteps are the Steps of the path and of every path nested in it, each fork before its paths'
// Steps.
export function allSteps(path: FlowPath): FlowStep[] {
  return path.steps.flatMap((step) => [
    step,
    ...forkPaths(step).flatMap((nested) => allSteps(nested)),
  ])
}

// storedSteps are the stored Steps of the path and of every path nested in it, in the order allSteps
// gives them: the report reads a version's Steps by id and type, which the editor's drafts do not
// keep.
export function storedSteps(path: AutomationPath): AutomationStep[] {
  return path.steps.flatMap((step) => [
    step,
    ...nestedPaths(step).flatMap((nested) => storedSteps(nested)),
  ])
}

// nestedPaths are the paths of a stored fork, in the order forkPaths gives them.
function nestedPaths(step: AutomationStep): AutomationPath[] {
  switch (step.type) {
    case 'branch':
      return [...step.paths, step.otherwise, ...(step.unknown ? [step.unknown] : [])]
    case 'split':
      return step.paths
    case 'wait_for_event':
      return [step.arrived, step.timedOut, ...(step.unknown ? [step.unknown] : [])]
    case 'email':
    case 'telegram':
    case 'sms':
    case 'wait':
    case 'wait_until':
    case 'apply_tag':
    case 'remove_tag':
    case 'http':
    case 'enroll':
    case 'set_field':
    case 'notify':
    case 'record_opt_out':
    case 'end':
      break
  }
  return []
}

// stepsBefore are the Steps an Enrollment may have passed when it reaches the Step of the id (ADR
// 0122), in the order allSteps gives them: those before it in its own path and in every path around
// it, each with the Steps of its forks' paths, and the forks it stands in; never the Step itself, one
// after it, one of its own paths, or one of another path of a fork it stands in. None when the path
// holds no Step of the id. A Branch may test the message of a send Step among them.
export function stepsBefore(path: FlowPath, id: string): FlowStep[] {
  return before(path, id, []) ?? []
}

// before is stepsBefore within the path, passed being what the Enrollment may have passed when it
// entered it; undefined when the path holds no Step of the id.
function before(path: FlowPath, id: string, passed: FlowStep[]): FlowStep[] | undefined {
  let sofar = passed
  for (const step of path.steps) {
    if (step.id === id) {
      return sofar
    }
    const into = [...sofar, step]
    for (const nested of forkPaths(step)) {
      const found = before(nested, id, into)
      if (found !== undefined) {
        return found
      }
    }
    sofar = [...into, ...forkPaths(step).flatMap((nested) => allSteps(nested))]
  }
  return undefined
}

// storedNames are the names of the Wait for event Steps and the HTTP steps the versions hold, at
// any depth, by Step id: a name stored under its Step's id is fixed (ADR 0136, ADR 0161).
export function storedNames(versions: (AutomationVersion | null)[]): Map<string, string> {
  return new Map(
    versions.flatMap((version) =>
      version === null
        ? []
        : allSteps(flowPathOf(version.steps)).flatMap((step) =>
            step.kind === 'wait_for_event' || step.kind === 'http'
              ? [[step.id, step.draft.name] as const]
              : [],
          ),
    ),
  )
}

// sendsMessage tells whether the Step sends a message on its Channel: the report counts what such a
// Step sent and skipped, by its id.
export function sendsMessage(
  step: FlowStep,
): step is Extract<FlowStep, { kind: IntegrationChannel }> {
  switch (step.kind) {
    case 'email':
    case 'telegram':
    case 'sms':
      return true
    case 'http':
    case 'wait':
    case 'wait_until':
    case 'apply_tag':
    case 'remove_tag':
    case 'enroll':
    case 'set_field':
    case 'notify':
    case 'record_opt_out':
    case 'branch':
    case 'split':
    case 'wait_for_event':
    case 'end':
    case 'kept':
      break
  }
  return false
}

// holdsKept tells whether the flow holds, at any depth, a Step the editor does not edit: the
// version is then read-only here.
export function holdsKept(flow: Flow): boolean {
  return allSteps(flow.path).some((step) => step.kind === 'kept')
}

// endingDraft is the draft of a stored exit or goal event.
function endingDraft(
  matcher: EventMatcher | AutomationExitMatcher | WaitEventMatcher,
): EndingDraft {
  return {
    action: matcher.selection.action,
    ...(matcher.selection.kind === 'system' &&
      matcher.selection.channels && { channels: matcher.selection.channels }),
    filter: matcher.filter ?? emptyGroup,
  }
}

// entryPolicyOf reads an Entry policy off a picker's value: `once` for anything that is none.
export function entryPolicyOf(value: unknown): EntryPolicy {
  const parsed = zEntryPolicy.safeParse(value)
  return parsed.success ? parsed.data : 'once'
}

// matcherOf reads an Event matcher off its action, as typed (the server trims it), and its filter:
// none for a group that tests nothing, and the filter when it is complete. incomplete says the
// filter is still being typed (a blank key or number), which is no filter to save.
function matcherOf(
  action: string,
  filter: EventFilterDraft,
): { matcher: { action: string; filter?: EventMatcherInput['filter'] }; incomplete: boolean } {
  const matcher = { action }
  if (testsNothing(filter)) {
    return { matcher, incomplete: false }
  }
  const parsed = zEventFilterInput.safeParse(filter)
  if (!parsed.success) {
    return { matcher, incomplete: true }
  }
  return { matcher: { ...matcher, filter: parsed.data }, incomplete: false }
}

// endingRead is an exit or goal event read off its draft (matcherOf): none for no draft or a blank
// action.
function endingRead<U extends 'exit' | 'goal' | 'wait'>(draft: EndingDraft | null, use: U) {
  if (draft === null || draft.action.trim() === '') {
    return []
  }
  const { matcher, incomplete } = matcherOf(draft.action, draft.filter)
  const selection = automationEventSelection(use, matcher.action, draft.channels)
  return [
    {
      matcher: { selection, ...(matcher.filter !== undefined && { filter: matcher.filter }) },
      incomplete,
    },
  ]
}

// draftRowOf is the place among the drafts of the exit or awaited event a Save sent at the place
// given: the two differ below a blank row, which is not sent (endingRead).
function draftRowOf(drafts: EndingDraft[], sentAt: number): number {
  const rows = [...drafts.entries()].filter(([, draft]) => draft.action.trim() !== '')
  return rows[sentAt]?.[0] ?? sentAt
}

// draftRowNameOf is the name of a field of the node's panel with the place of the exit or awaited
// event in it (`exitEvents[0].action`, `matchers[0].filter`) as the panel counts the rows, given as
// the body sent for the flow counts them; any other name is as it is.
export function draftRowNameOf(flow: Flow, node: string, name: string): string {
  const step = allSteps(flow.path).find(({ id }) => id === node)
  const drafts = step?.kind === 'wait_for_event' ? step.draft.matchers : flow.trigger.exits
  return name.replace(
    /^(exitEvents|matchers)\[(\d+)\]/,
    (_, list: string, at: string) => `${list}[${draftRowOf(drafts, Number(at))}]`,
  )
}

// triggerOf reads the Trigger off its draft. An Event Trigger is its matcher (matcherOf), its
// Entry policy, its cooldown, a blank one being the server's default, and its Enrollment key as
// typed (the server trims it, and a blank one is none). A date Trigger is its date alone
// (dateOccurrenceOf), null while it is not one to save.
function triggerOf(draft: TriggerDraft): {
  trigger: AutomationTriggerInput | null
  incomplete: boolean
} {
  if (draft.kind === 'date') {
    const date = dateOccurrenceOf(draft.date)
    return { trigger: date === null ? null : { kind: 'date', ...date }, incomplete: false }
  }
  if (draft.kind === 'segment') {
    const segment = draft.segment
    return {
      trigger: segment
        ? {
            kind: 'segment',
            segmentId: segment.id,
            entryPolicy: draft.entryPolicy,
            ...(draft.cooldownHours !== null && { cooldownHours: draft.cooldownHours }),
          }
        : null,
      incomplete: false,
    }
  }
  const { matcher, incomplete } = matcherOf(draft.action, draft.filter)
  const trigger: AutomationTriggerInput = {
    kind: 'event',
    selection: automationStartSelection(matcher.action, draft.channels),
    ...(matcher.filter !== undefined && { filter: matcher.filter }),
    entryPolicy: draft.entryPolicy,
    enrollmentKey: draft.enrollmentKey,
    ...(draft.cooldownHours !== null && { cooldownHours: draft.cooldownHours }),
  }
  return { trigger, incomplete }
}

// The Step a draft saves, with its id: the draft as its form holds it (ADR 0206). The server
// trims what is typed, reads a blank text as none, keeps an HTTP step's stored secret left blank,
// and renders an email's body from its content when it has a document. Null for a Wait until whose
// moment is not one to save (waitUntilMomentOf).
function stepInputOf(step: EditedStep): AutomationStepInput | null {
  const { id } = step
  switch (step.kind) {
    case 'email':
      return { id, type: 'email', ...step.draft }
    case 'telegram':
      return { id, type: 'telegram', ...step.draft }
    case 'sms':
      return { id, type: 'sms', ...step.draft }
    case 'http':
      return { id, type: 'http', ...omit(step.draft, ['stored']) }
    case 'wait':
      return { id, type: 'wait', seconds: Math.trunc(Number(step.draft.seconds)) || 0 }
    case 'wait_until': {
      const until = waitUntilMomentOf(step.draft)
      return until === null ? null : { id, type: 'wait_until', until }
    }
    case 'enroll':
      return { id, type: 'enroll', automationId: step.draft.automationId }
    case 'set_field':
      return { id, type: 'set_field', field: step.draft.field, value: setFieldValueOf(step.draft) }
    case 'notify':
      return { id, type: 'notify', ...step.draft }
    case 'record_opt_out':
      return {
        id,
        type: 'record_opt_out',
        channel: step.draft.channel,
        sendingSource: {
          kind: step.draft.sourceKind,
          ...(step.draft.sourceKind === 'automation' && { automationId: step.draft.automationId }),
          ...(step.draft.sourceKind === 'topic' && { topicId: step.draft.topicId }),
        },
      }
    case 'apply_tag':
    case 'remove_tag':
      return { id, type: step.kind, tag: step.draft.tag }
  }
  throw new Error('Unknown editable Step kind')
}

// What a Set field's draft writes, by its kind of write: the other kinds' drafts are not sent.
function setFieldValueOf(draft: StepDrafts['set_field']): SetFieldStepValueInput {
  switch (draft.write) {
    case 'literal':
      return { kind: 'literal', value: draft.literal }
    case 'property':
      return { kind: 'property', subject: draft.source, key: draft.key }
    case 'clear':
    default:
      return { kind: 'clear' }
  }
}

// A Branch path's Condition when it is complete and tests something: a path without one refuses the
// save (ADR 0124).
export function branchConditionOf(draft: BranchConditionDraft): BranchConditionInput | undefined {
  const parsed = zBranchConditionInput.safeParse(draft)
  return parsed.success && parsed.data.entries.length > 0 ? parsed.data : undefined
}

// The path a flow's path saves, or null when it holds what is never saved: a kept Step, a Branch
// path whose Condition is missing or still being typed, a Wait until whose moment is not set, or a
// Wait for event not one to save (waitForEventInput).
function pathInput(path: FlowPath): AutomationPathInput | null {
  const steps: AutomationStepInput[] = []
  for (const step of path.steps) {
    const input = stepInput(step)
    if (input === null) {
      return null
    }
    steps.push(input)
  }
  return { id: path.id, steps }
}

// The Step a flow's Step saves, its paths with it; null as for pathInput.
function stepInput(step: FlowStep): AutomationStepInput | null {
  if (step.kind === 'kept') {
    return null
  }
  if (step.kind === 'end') {
    return { id: step.id, type: 'end' }
  }
  if (step.kind === 'branch') {
    return branchInput(step)
  }
  if (step.kind === 'wait_for_event') {
    return waitForEventInput(step)
  }
  return step.kind === 'split' ? splitInput(step) : stepInputOf(step)
}

// A Wait for event's Condition: undefined for none (a group that tests nothing), null while it is
// still being typed, which is not one to save.
export function waitForEventConditionOf(
  draft: WaitForEventConditionDraft,
): WaitForEventConditionInput | null | undefined {
  if (testsNothing(draft)) {
    return undefined
  }
  const parsed = zWaitForEventConditionInput.safeParse(draft)
  if (!parsed.success) {
    return null
  }
  return parsed.data.entries.length > 0 ? parsed.data : undefined
}

// The matchers a Wait for event's drafts save (matcherOf): a row whose action is blank is none.
export function awaitedMatchersOf(
  drafts: EndingDraft[],
): { matcher: WaitEventMatcherInput; incomplete: boolean }[] {
  return drafts.flatMap((draft) => endingRead(draft, 'wait'))
}

// What a Wait for event's draft awaits, by its form; null while it is not one to save: no matcher,
// a filter or its Condition still being typed, or no send Step picked.
function awaitsOf(draft: WaitForEventDraft): WaitForEventAwaitsInput | null {
  if (draft.form === 'message') {
    return draft.messageStep === ''
      ? null
      : { kind: 'message', step: draft.messageStep, engagement: draft.engagement }
  }
  const read = awaitedMatchersOf(draft.matchers)
  const condition = waitForEventConditionOf(draft.condition)
  if (read.length === 0 || read.some((matcher) => matcher.incomplete) || condition === null) {
    return null
  }
  return {
    kind: 'event',
    matchers: read.map(({ matcher }) => matcher),
    ...(condition === undefined ? {} : { condition }),
  }
}

// The Wait for event a draft saves, its unknown path with it when it has one; null while it is not
// one to save: its timeout blank, what it awaits not one to save (awaitsOf), or a path not one to
// save.
function waitForEventInput(step: WaitForEventStep): AutomationStepInput | null {
  const { name, timeoutSeconds } = step.draft
  const awaits = awaitsOf(step.draft)
  const arrived = pathInput(step.arrived)
  const timedOut = pathInput(step.timedOut)
  const unknown = step.unknown === null ? undefined : pathInput(step.unknown)
  if (
    timeoutSeconds === null ||
    awaits === null ||
    arrived === null ||
    timedOut === null ||
    unknown === null
  ) {
    return null
  }
  return {
    id: step.id,
    type: 'wait_for_event',
    name,
    timeoutSeconds,
    awaits,
    arrived,
    timedOut,
    ...(unknown === undefined ? {} : { unknown }),
  }
}

function splitInput(step: SplitStep): AutomationStepInput | null {
  const paths = []
  for (const path of step.paths) {
    const input = pathInput(path)
    if (input === null) {
      return null
    }
    paths.push({ ...input, weight: Math.trunc(Number(path.weight)) || 0 })
  }
  return {
    id: step.id,
    type: 'split',
    conversionWindowDays: Math.trunc(Number(step.conversionWindowDays)) || 0,
    paths,
  }
}

function branchInput(step: BranchStep): AutomationStepInput | null {
  const paths = []
  for (const path of step.paths) {
    const condition = branchConditionOf(path.condition)
    const input = pathInput(path)
    if (condition === undefined || input === null) {
      return null
    }
    paths.push({ ...input, condition })
  }
  const otherwise = pathInput(step.otherwise)
  const unknown = step.unknown === null ? undefined : pathInput(step.unknown)
  if (otherwise === null || unknown === null) {
    return null
  }
  return {
    id: step.id,
    type: 'branch',
    paths,
    otherwise,
    ...(unknown === undefined ? {} : { unknown }),
  }
}

// A part of a flow as Save sends it (`sends`), or as the editor holds the part (`holds`) while it is
// not one to save, which tells one such flow from another.
type Sendable<Input, Draft> = { sends: Input } | { holds: Draft }

// A flow's definition: the Trigger, its exit and goal events and the root path, each Step and path
// with its id. `filterIncomplete` says a filter of the Trigger, an exit or the goal is still being
// typed, and is left out. The Trigger is held while its date is not set (triggerOf), the root
// path while it holds a kept Step, a Branch path's Condition missing or being typed, a Wait until
// not set, or a Wait for event not one to save (pathInputOf).
export interface FlowDefinition {
  trigger: Sendable<AutomationTriggerInput, TriggerDraft>
  filterIncomplete: boolean
  exitEvents: AutomationExitMatcherInput[]
  goalEvent: EventMatcherInput | null
  steps: Sendable<AutomationPathInput, FlowPath>
}

// definitionOf is the flow's definition (FlowDefinition): what Save sends, and what the editor
// holds of a part it cannot send yet.
export function definitionOf(flow: Flow): FlowDefinition {
  const { trigger, incomplete } = triggerOf(flow.trigger)
  const exits = flow.trigger.exits.flatMap((draft) =>
    endingRead(draft, 'exit').map((result) => ({
      ...result,
      matcher: {
        ...result.matcher,
        ...(draft.coversAutomationEmail ? { coversAutomationEmail: true } : {}),
      },
    })),
  )
  const [goal] = endingRead(flow.trigger.goal, 'goal')
  const steps = pathInputOf(flow)
  return {
    trigger: trigger === null ? { holds: flow.trigger } : { sends: trigger },
    filterIncomplete: incomplete || [...exits, ...(goal ? [goal] : [])].some((e) => e.incomplete),
    exitEvents: exits.map(({ matcher }) => matcher),
    goalEvent: goal?.matcher ?? null,
    steps: steps === null ? { holds: flow.path } : { sends: steps },
  }
}

// The root path a flow saves; null when it holds a kept Step, which the editor never saves, or a
// Branch path whose Condition is missing or still being typed, a Wait until not set, or a Wait for
// event not one to save (waitForEventInput), which the Save stops on first.
export function pathInputOf(flow: Flow): AutomationPathInput | null {
  return pathInput(flow.path)
}

// What names a node of the flow in a body the Save sent: a Step's `type`, or the Trigger's `kind`.
export type NodeKind = AutomationStepInput['type'] | AutomationTriggerInput['kind']

// How a node's panel form names the parts of the body: `heldUnder` is the name the body holds the
// node's part under that the form's draft holds as the part below it, and `names` the parts of the
// draft that the body names otherwise. It lists every kind the contract has, so a new one fails to
// compile until it says how its form is named.
interface DraftNames {
  heldUnder?: string
  names?: Record<string, string>
}

const DRAFT_NAMES: Record<NodeKind, DraftNames> = {
  email: {},
  telegram: {},
  sms: {},
  http: {},
  wait: {},
  // A Wait until's moment is under `until`, and its offset is the form's days and its sign.
  wait_until: { heldUnder: 'until', names: { offsetDays: 'days' } },
  apply_tag: {},
  remove_tag: {},
  end: {},
  branch: {},
  split: {},
  // What a Wait for event awaits is under `awaits`, and its message is its Step.
  wait_for_event: { heldUnder: 'awaits', names: { step: 'messageStep' } },
  enroll: {},
  // A Set field's write is under `value`, which is its kind, its literal and its source.
  set_field: { heldUnder: 'value', names: { kind: 'write', value: 'literal', subject: 'source' } },
  notify: {},
  // A Record opt-out's Sending source is the draft's kind and Automation.
  record_opt_out: { names: { sendingSource: 'sourceKind' } },
  // An Event Trigger's controls are the draft's own parts, named as the body names them.
  event: {},
  date: { names: { offsetDays: 'days' } },
  segment: {},
}

// Whether a type a body names a node by is a Step's.
export function isStepType(type: unknown): type is AutomationStepInput['type'] {
  return (
    typeof type === 'string' &&
    type !== 'event' &&
    type !== 'date' &&
    type !== 'segment' &&
    Object.hasOwn(DRAFT_NAMES, type)
  )
}

// draftNameOf is the name of the field of a node's panel form that a place below the node in the
// body is about (`until.offsetDays` of a Wait until is the form's `days`), or '' when nothing is
// below the node. The exit and goal events the body holds beside the Trigger are the Trigger
// panel's controls, whatever its kind: they keep the body's names (`exitEvents[1].action`).
export function draftNameOf(kind: NodeKind, within: readonly string[]): string {
  const [first] = within
  if (first === 'exitEvents' || first === 'goalEvent') {
    return fieldNameOfPath(within)
  }
  const { heldUnder, names = {} } = DRAFT_NAMES[kind]
  const [head, ...rest] = heldUnder !== undefined && first === heldUnder ? within.slice(1) : within
  if (head === undefined) {
    return ''
  }
  return fieldNameOfPath([Object.hasOwn(names, head) ? (names[head] ?? head) : head, ...rest])
}
