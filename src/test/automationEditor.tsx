import { http, HttpResponse } from 'msw'
import type { RequestHandler } from 'msw'
import { page } from 'vitest/browser'

import type {
  AutomationPath,
  AutomationStep,
  AutomationTrigger,
  AutomationVersion,
  SiteAutomationResource,
  SiteUpdateAutomationInput,
} from '../generated/site-orval/models.ts'
import {
  getSiteAutomationReportsGetMockHandler,
  getSiteAutomationsCreateUnknownPathCheckMockHandler,
  getSiteEnrollmentsListMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationsUpdateUrl,
} from '../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListMockHandler } from '../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { getSiteCustomFieldsListMockHandler } from '../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteTemplatesListMockHandler } from '../generated/site-orval/site-templates/site-templates.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { AutomationEditPage } from '../pages/automations/edit.tsx'
import { Route as automationsEditRoute } from '../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import {
  eventActions,
  eventTrigger,
  NO_AUTOMATION_REPORT,
  EMPTY_PUBLICATION_REVIEW,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
} from './payloads.ts'
import type { Screen } from './renderWithProviders.tsx'
import { renderWithRouter } from './renderWithRouter.tsx'
import { routeMount } from './routeMount.ts'
import { worker } from './worker.ts'

// The tests of the Automation editor's canvas: the Automation testId(5) of the Workspace 101,
// drafted over the steps a test gives, on a page whose other reads answer empty.

export const AUTOMATION_EDIT = routeMount(automationsEditRoute, {
  workspaceId: '101',
  automationId: testId(5),
})

// The Automation as the API returns it before it was ever published: a draft over `steps`.
export function draftAutomation(
  steps: AutomationStep[],
  {
    trigger = eventTrigger('order.paid'),
    name = 'Welcome flow',
  }: { trigger?: AutomationTrigger; name?: string } = {},
): SiteAutomationResource {
  return {
    archivedAt: null,
    id: testId(5),
    name,
    publicName: null,
    counts: null,
    holdReason: null,
    templateHold: null,
    activityState: 'inactive',
    topicId: null,
    live: null,
    publicationDecision: 'publish',
    draft: { number: 1, trigger, exitEvents: [], goalEvent: null, steps: { id: stepId(1), steps } },
    revision: 1,
    ...TIMESTAMPS,
  }
}

// What the editor reads besides the Automation, empty: no report figures, no event, field,
// Integration, Contact or Enrollment, no Branch that needs an unknown path, and a draft review
// with no author and no host (Publish confirms with it).
function emptyReads() {
  return [
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteAutomationsCreateUnknownPathCheckMockHandler({ needed: false }),
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteEventsPropertyKeysMockHandler({ keys: [] }),
    getSiteCustomFieldsListMockHandler(pageOf([])),
    getSiteIntegrationsListMockHandler([]),
    getSiteContactsListMockHandler(pageOf([])),
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteEnrollmentsListMockHandler(pageOf([])),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    getSiteTemplatesListMockHandler(pageOf([])),
    getSiteTopicChoicesListMockHandler(pageOf([])),
  ]
}

// renderEditor mounts the editor over `stored` at desktop width (its side panel sits beside the
// canvas, not over it). Its server keeps what each save sends in the draft, starting one from the
// live version when there is none, and moves the revision, so the Automation a save answers holds
// what was saved; it records the body of every save. The handlers a test passes are installed over
// the empty reads and the server.
export async function renderEditor(stored: SiteAutomationResource, ...handlers: RequestHandler[]) {
  const bodies: SiteUpdateAutomationInput[] = []
  let current = stored
  worker.use(
    ...emptyReads(),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        current = savedOver(current, body)
        return HttpResponse.json(current)
      },
    ),
  )
  // A later use() goes before the earlier ones, so the test's own handlers answer first.
  worker.use(...handlers)
  await page.viewport(1280, 900)
  const { screen, router } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  // The step tree of every save, in order.
  const saved = () => bodies.map((body) => body.steps?.steps)
  return { screen, router, bodies, saved }
}

// The Automation after a save of `body` over `current`, as the server answers it: the name trimmed,
// and the draft holding what was sent. Every Step and path is sent with its id and the Trigger as
// it reads, so the draft reads as it was sent; an entry policy, cooldown or Enrollment key left out
// takes its default.
function savedOver(
  current: SiteAutomationResource,
  body: SiteUpdateAutomationInput,
): SiteAutomationResource {
  const base = current.draft ?? current.live
  if (base === null) {
    return current
  }
  const trigger: AutomationTrigger = body.trigger
    ? JSON.parse(
        JSON.stringify({
          entryPolicy: 'once',
          cooldownHours: 1,
          enrollmentKey: '',
          ...body.trigger,
        }),
      )
    : base.trigger
  const exitEvents: AutomationVersion['exitEvents'] = body.exitEvents
    ? JSON.parse(JSON.stringify(body.exitEvents))
    : base.exitEvents
  const goalEvent: AutomationVersion['goalEvent'] =
    body.goalEvent === undefined ? base.goalEvent : JSON.parse(JSON.stringify(body.goalEvent))
  // A write omits rendered email HTML and whether an HTTP secret is set.
  // The read after saving includes both, even for Steps nested in a Branch.
  const steps: AutomationPath = body.steps
    ? JSON.parse(JSON.stringify(body.steps), (_key, value: unknown) => {
        if (typeof value === 'object' && value !== null && 'type' in value) {
          if (value.type === 'email') {
            return { body: '<p></p>', ...value }
          }
          if (value.type === 'http') {
            return { hasSecret: false, ...value }
          }
        }
        return value
      })
    : base.steps
  return {
    ...current,
    ...(body.name !== undefined && { name: body.name.trim() }),
    ...(body.publicName !== undefined && { publicName: body.publicName?.trim() ?? null }),
    revision: current.revision + 1,
    publicationDecision: 'publish',
    draft: {
      number: current.draft?.number ?? base.number + 1,
      trigger,
      exitEvents,
      goalEvent,
      steps,
    },
  }
}

// The button of the canvas's node whose kind is `label`. Its name starts with the kind and goes
// on with what the Step says (an email's subject, a message's text): `detail`, a word of it, tells
// apart two nodes of one kind.
export function nodeButton(screen: Screen, label: string, detail = '') {
  return screen.getByRole('button', { name: new RegExp(`^${label}.*${detail}`) })
}

// The side panel of the open node, named by its kind.
export function panelOf(screen: Screen, kind: string) {
  return screen.getByRole('region', { name: kind })
}

// Adds a Step of the kind at the end of the root path and returns its panel.
export async function addAtEnd(screen: Screen, kind: string) {
  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: kind }).click()
  return panelOf(screen, kind)
}

export async function save(screen: Screen) {
  await screen.getByRole('button', { name: 'Save' }).click()
}

export { eventTrigger }
