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
  AutomationStep,
  AutomationTrigger,
  SiteAutomationResource,
  UpdateAutomationInput,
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
import { renderWithRouter } from './renderWithRouter.tsx'
import { routeMount } from './routeMount.ts'
import { worker } from './worker.ts'

// The tests of the Automation editor's canvas: the Automation testId(5) of the Workspace TestWs01,
// drafted over the steps a test gives, on a page whose other reads answer empty.

export const AUTOMATION_EDIT = routeMount(automationsEditRoute, {
  workspaceId: 'TestWs01',
  automationId: testId(5),
})

// An Event trigger that enrolls a Contact once, then not again for an hour.
export function eventTrigger(action: string): AutomationTrigger {
  return { kind: 'event', action, entryPolicy: 'once', cooldown: 3600 }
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
// canvas, not over it), records the body of every save and answers it with `stored`. The
// handlers a test passes are installed over the empty reads and the save.
export async function renderEditor(stored: SiteAutomationResource, ...handlers: RequestHandler[]) {
  const bodies: UpdateAutomationInput[] = []
  worker.use(
    ...emptyReads(),
    handleSiteAutomationsGet({ body: stored }),
    handleSiteAutomationsUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json(stored)
    }),
  )
  // A later use() goes before the earlier ones, so the test's own handlers answer first.
  worker.use(...handlers)
  await page.viewport(1280, 900)
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  // The step tree of every save, in order.
  const saved = () => bodies.map((body) => body.steps?.steps)
  return { screen, bodies, saved }
}

export type EditorScreen = Awaited<ReturnType<typeof renderEditor>>['screen']

// The button of the canvas's `index`th node whose kind is `label`. Its name starts with the
// kind and goes on with what the Step does.
export function nodeButton(screen: EditorScreen, label: string, index = 0) {
  return screen.getByRole('button', { name: new RegExp(`^${label}`) }).nth(index)
}

export async function openNode(screen: EditorScreen, label: string, index = 0) {
  await nodeButton(screen, label, index).click()
}

// The side panel of the open node, named by its kind.
export function panelOf(screen: EditorScreen, kind: string) {
  return screen.getByRole('region', { name: kind })
}

export async function save(screen: EditorScreen) {
  await screen.getByRole('button', { name: 'Save' }).click()
}
