import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page } from 'vitest/browser'

import {
  handleSiteAutomationReportsGet,
  handleSiteAutomationsGet,
  handleSiteAutomationsPublish,
  handleSiteAutomationsRevert,
  handleSiteAutomationsUpdate,
  handleSiteEnrollmentsList,
  handleSiteEventsActions,
  handleSiteEventsPropertyKeys,
  handleSiteIntegrationsList,
} from '../../generated/site/msw.gen.ts'
import type { SiteAutomationResource, AutomationVersion } from '../../generated/site/types.gen.ts'
import { AUTOMATION_EDIT, eventTrigger, openNode } from '../../test/automationEditor.tsx'
import {
  eventActions,
  NO_AUTOMATION_REPORT,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
import { AutomationEditPage } from './edit.tsx'

beforeEach(async () => {
  // The editor is a desktop tool: its side panel sits beside the canvas, not over it.
  await page.viewport(1280, 900)
  // The canvas shows the figures of the Automation's report: none here.
  worker.use(handleSiteAutomationReportsGet({ body: NO_AUTOMATION_REPORT }))
})

const LIVE: AutomationVersion = {
  number: 1,
  trigger: eventTrigger('email.clicked'),
  exitEvents: [],
  goalEvent: null,
  steps: { id: stepId(1), steps: [] },
}
const DRAFT: AutomationVersion = { ...LIVE, number: 2 }
const STORED: SiteAutomationResource = {
  revision: 1,
  id: testId(5),
  name: 'Welcome flow',
  status: 'active',
  draft: null,
  live: LIVE,
  ...TIMESTAMPS,
}

// No Enrollments, Integrations or recent property keys of the Trigger's action.
function noEnrollmentsOrIntegrations() {
  worker.use(
    handleSiteIntegrationsList({ body: [] }),
    handleSiteEventsPropertyKeys({ body: { keys: [] } }),
    handleSiteEventsActions({
      body: eventActions(),
    }),
    handleSiteEnrollmentsList({
      body: pageOf([]),
    }),
  )
}

test.each([
  { label: 'the first draft', draft: null },
  { label: 'an existing draft', draft: DRAFT },
])('saving $label preserves newer edits and leaves them unpublished', async ({ draft }) => {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  let stored = { ...STORED, draft }
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet(() => HttpResponse.json(stored)),
    handleSiteAutomationsUpdate(async () => {
      received.resolve(undefined)
      await release.promise
      stored = {
        ...STORED,
        name: 'Submitted name',
        draft: {
          ...DRAFT,
          trigger: eventTrigger('course_completed'),
        },
      }
      return HttpResponse.json(stored)
    }),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await openNode(screen, 'Trigger')
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('course_completed')
  await screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await received.promise
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeEnabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Newer local name')
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('newer_event')
  release.resolve(undefined)
  await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
  await expect
    .element(screen.getByLabelText('Name', { exact: false }))
    .toHaveValue('Newer local name')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('newer_event')
  await screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('course_completed')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('a refused save preserves newer edits and the previous acknowledged content', async () => {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet({ body: { ...STORED, draft: DRAFT } }),
    handleSiteAutomationsUpdate(async () => {
      received.resolve(undefined)
      await release.promise
      return problem(422, 'The definition was refused')
    }),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await received.promise
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Newer local name')
  release.resolve(undefined)
  await expect.element(screen.getByText('Failed to save automation')).toBeInTheDocument()
  await expect
    .element(screen.getByLabelText('Name', { exact: false }))
    .toHaveValue('Newer local name')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Welcome flow')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
})

test('Revert replaces local content with live and prevents editing during the operation', async () => {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet({
      body: {
        ...STORED,
        draft: {
          ...DRAFT,
          trigger: eventTrigger('course_completed'),
        },
      },
    }),
    handleSiteAutomationsRevert(async () => {
      received.resolve(undefined)
      await release.promise
      return HttpResponse.json(STORED)
    }),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await openNode(screen, 'Trigger')
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('unsaved_event')
  await screen.getByLabelText('Name', { exact: false }).fill('Unsaved local name')
  await screen.getByRole('button', { name: 'Revert' }).click()
  const confirmation = screen.getByRole('dialog', { name: 'Revert without saving?' })
  await expect
    .element(confirmation.getByText('Your changes to this automation are not saved.'))
    .toBeInTheDocument()
  await confirmation.getByRole('button', { name: 'Revert' }).click()
  await received.promise
  try {
    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
    await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeDisabled()
  } finally {
    release.resolve(undefined)
  }
  await expect.element(screen.getByText('Unpublished changes reverted')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Welcome flow')
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
  await openNode(screen, 'Trigger')
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('email.clicked')
  await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeEnabled()
})

test('Publish serializes operations and preserves the current canvas', async () => {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  const draft = {
    ...DRAFT,
    trigger: eventTrigger('course_completed'),
  }
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet({ body: { ...STORED, draft } }),
    handleSiteAutomationsPublish(async () => {
      received.resolve(undefined)
      await release.promise
      return HttpResponse.json({ ...STORED, live: draft, draft: null })
    }),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await openNode(screen, 'Trigger')
  await screen.getByRole('button', { name: 'Publish' }).click()
  await received.promise
  try {
    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
    await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  } finally {
    release.resolve(undefined)
  }
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('course_completed')
  await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
})

// What a pending Save carries is not lost by leaving (the write outlives the editor): only an
// edit made since asks first.
// The editor with a Save of a new name pending, whose write is never answered.
// The test answers the write once it is done with it: until then the Save is pending.
async function savingName() {
  const gate = requestGate()
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet({ body: STORED }),
    handleSiteAutomationsUpdate(async () => {
      await gate.hold()
      return HttpResponse.json(STORED)
    }),
  )
  const rendered = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await rendered.screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await rendered.screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  return { ...rendered, answer: gate.release }
}

test('leaving while Save is pending asks when the content changed since', async () => {
  const { screen, router, answer } = await savingName()
  await screen.getByLabelText('Name', { exact: false }).fill('Newer name')
  router.history.push('/workspaces/TestWs01')

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  answer()
})

test('leaving while Save is pending does not ask when nothing changed since', async () => {
  const { screen, router, answer } = await savingName()
  router.history.push('/workspaces/TestWs01')

  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/TestWs01')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
  answer()
})

test('a Step inserted on the canvas while saving stays, unsaved, after the save', async () => {
  const received = Promise.withResolvers<undefined>()
  const release = Promise.withResolvers<undefined>()
  noEnrollmentsOrIntegrations()
  worker.use(
    handleSiteAutomationsGet({ body: { ...STORED, draft: DRAFT } }),
    handleSiteAutomationsUpdate(async () => {
      received.resolve(undefined)
      await release.promise
      return HttpResponse.json({ ...STORED, draft: DRAFT })
    }),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await screen.getByRole('button', { name: 'Save' }).click()
  await received.promise
  await screen.getByRole('button', { name: 'Add a step here' }).click()
  await screen.getByRole('menuitem', { name: 'Wait' }).click()
  release.resolve(undefined)

  await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: /^Wait/ })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Remove step' }).click()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})
