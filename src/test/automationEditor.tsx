import { HttpResponse } from 'msw'
import type { RequestHandler } from 'msw'
import { page } from 'vitest/browser'

import {
  handleSiteAutomationReportsGet,
  handleSiteAutomationsGet,
  handleSiteAutomationsReview,
  handleSiteAutomationsUnknownPath,
  handleSiteAutomationsUpdate,
  handleSiteContactsList,
  handleSiteCustomFieldsList,
  handleSiteEnrollmentsList,
  handleSiteEventsActions,
  handleSiteEventsPropertyKeys,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../generated/site/msw.gen.ts'
import type {
  AutomationPath,
  AutomationStep,
  AutomationTrigger,
  SiteAutomationResource,
  SiteUpdateAutomationInput,
} from '../generated/site/types.gen.ts'
import { AutomationEditPage } from '../pages/automations/edit.tsx'
import { Route as automationsEditRoute } from '../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import {
  eventActions,
  NO_AUTOMATION_REPORT,
  NO_DRAFT_REVIEW,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
} from './payloads.ts'
import type { Screen } from './renderWithProviders.tsx'
import { renderWithRouter } from './renderWithRouter.tsx'
import { requestGate } from './requestGate.ts'
import { routeMount } from './routeMount.ts'
import { worker } from './worker.ts'

// The tests of the Automation editor's canvas: the Automation testId(5) of the Workspace 101,
// drafted over the steps a test gives, on a page whose other reads answer empty.

export const AUTOMATION_EDIT = routeMount(automationsEditRoute, {
  workspaceId: '101',
  automationId: testId(5),
})

// An Event trigger that enrolls a Contact once, then not again for an hour.
export function eventTrigger(action: string): AutomationTrigger {
  return { kind: 'event', action, entryPolicy: 'once', cooldownHours: 1, enrollmentKey: '' }
}

// The Automation as the API returns it before it was ever published: a draft over `steps`.
export function draftAutomation(
  steps: AutomationStep[],
  { trigger = eventTrigger('order.paid'), name = 'Welcome flow' } = {},
): SiteAutomationResource {
  return {
    archivedAt: null,
    id: testId(5),
    name,
    status: 'inactive',
    live: null,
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
    handleSiteAutomationReportsGet({ body: NO_AUTOMATION_REPORT }),
    handleSiteAutomationsUnknownPath({ body: { needed: false } }),
    handleSiteEventsActions({ body: eventActions() }),
    handleSiteEventsPropertyKeys({ body: { keys: [] } }),
    handleSiteCustomFieldsList({ body: pageOf([]) }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteContactsList({ body: pageOf([]) }),
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteEnrollmentsList({ body: pageOf([]) }),
    handleSiteAutomationsReview({ body: NO_DRAFT_REVIEW }),
  ]
}

// renderEditor mounts the editor over `stored` at desktop width (its side panel sits beside the
// canvas, not over it). Its server keeps the steps each save sends in the draft and moves the
// revision, so a read after a save brings back what was saved; it records the body of every save.
// `holdSaves` makes the saves after it wait at a gate the test releases. The handlers a test
// passes are installed over the empty reads and the server.
export async function renderEditor(stored: SiteAutomationResource, ...handlers: RequestHandler[]) {
  const bodies: SiteUpdateAutomationInput[] = []
  let current = stored
  let gate: ReturnType<typeof requestGate> | undefined
  worker.use(
    ...emptyReads(),
    handleSiteAutomationsGet(() => HttpResponse.json(current)),
    handleSiteAutomationsUpdate(async ({ request }) => {
      const body = await request.json()
      bodies.push(body)
      await gate?.hold()
      // Every Step and path is sent with its id, so the stored version reads as it was sent.
      const steps: AutomationPath | undefined = body.steps && JSON.parse(JSON.stringify(body.steps))
      current = {
        ...current,
        revision: current.revision + 1,
        ...(current.draft && steps && { draft: { ...current.draft, steps } }),
      }
      return HttpResponse.json(current)
    }),
  )
  // A later use() goes before the earlier ones, so the test's own handlers answer first.
  worker.use(...handlers)
  await page.viewport(1280, 900)
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  // The step tree of every save, in order.
  const saved = () => bodies.map((body) => body.steps?.steps)
  const holdSaves = () => {
    gate = requestGate()
    return gate
  }
  return { screen, bodies, saved, holdSaves }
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

export async function save(screen: Screen) {
  await screen.getByRole('button', { name: 'Save' }).click()
}
