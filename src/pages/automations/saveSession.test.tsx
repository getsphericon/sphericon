import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page } from 'vitest/browser'

import type {
  SiteAutomationResource,
  AutomationVersion,
  SiteUpdateAutomationInput,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationReportsGetMockHandler,
  getSiteEnrollmentsListMockHandler,
  getSiteAutomationsGetMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationsUpdateUrl,
  getSiteAutomationsRevertUrl,
  getSiteAutomationsPublishUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import {
  getSiteEventsPropertyKeysMockHandler,
  getSiteEventsActionsMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { AUTOMATION_EDIT, eventTrigger, nodeButton } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  eventActions,
  NO_AUTOMATION_REPORT,
  EMPTY_PUBLICATION_REVIEW,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationEditPage } from './edit.tsx'

beforeEach(async () => {
  // The editor is a desktop tool: its side panel sits beside the canvas, not over it.
  await page.viewport(1280, 900)
  // The canvas shows the figures of the Automation's report: none here.
  worker.use(getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT))
})

const LIVE: AutomationVersion = {
  number: 1,
  trigger: eventTrigger('message.clicked'),
  exitEvents: [],
  goalEvent: null,
  steps: { id: stepId(1), steps: [] },
}
const DRAFT: AutomationVersion = { ...LIVE, number: 2 }
const STORED: SiteAutomationResource = {
  archivedAt: null,
  revision: 1,
  id: testId(5),
  name: 'Welcome flow',
  publicName: null,
  counts: null,
  holdReason: null,
  activityState: 'active',
  topicId: null,
  publicationDecision: 'nothingToPublish',
  draft: null,
  live: LIVE,
  ...TIMESTAMPS,
}

// No Enrollments, Integrations or recent property keys of the Trigger's action.
function noEnrollmentsOrIntegrations() {
  worker.use(
    getSiteIntegrationsListMockHandler([]),
    getSiteEventsPropertyKeysMockHandler({ keys: [] }),
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteEnrollmentsListMockHandler(pageOf([])),
  )
}

test.each([
  { label: 'the first draft', draft: null, decision: 'nothingToPublish' as const },
  { label: 'an existing draft', draft: DRAFT, decision: 'publish' as const },
])(
  'saving $label blocks the editor until it is answered, then shows what was saved',
  async ({ draft, decision }) => {
    const gate = requestGate()
    let stored: SiteAutomationResource = {
      ...STORED,
      draft,
      publicationDecision: decision,
    }
    noEnrollmentsOrIntegrations()
    worker.use(
      http.get<{ workspaceId: string; automationId: string }>(
        getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
        () => HttpResponse.json(stored),
      ),
      http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
        getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
        async () => {
          await gate.hold()
          stored = {
            ...STORED,
            revision: 2,
            name: 'Submitted name',
            publicationDecision: 'publish',
            draft: {
              ...DRAFT,
              trigger: eventTrigger('course_completed'),
            },
          }
          return HttpResponse.json(stored)
        },
      ),
    )
    const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
    await nodeButton(screen, 'Trigger').click()
    await screen.getByRole('combobox', { name: 'Trigger event' }).fill('course_completed')
    await screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
    await screen.getByRole('button', { name: 'Save' }).click()
    await gate.received
    try {
      await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
      await expectAccessible()
      await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
      await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
      await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeDisabled()
    } finally {
      gate.release()
    }
    await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
    await expect
      .element(screen.getByLabelText('Name', { exact: false }))
      .toHaveValue('Submitted name')
    await expect
      .element(screen.getByRole('combobox', { name: 'Trigger event' }))
      .toHaveValue('course_completed')
    await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeEnabled()
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  },
)

test('a refused save keeps the canvas as it was sent', async () => {
  const gate = requestGate()
  noEnrollmentsOrIntegrations()
  worker.use(
    getSiteAutomationsGetMockHandler({ ...STORED, publicationDecision: 'publish', draft: DRAFT }),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        return siteRefusal(400, { fields: {}, form: 'The definition was refused' })
      },
    ),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  try {
    await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
  } finally {
    gate.release()
  }
  await expect.element(screen.getByText('Failed to save automation')).toBeInTheDocument()
  await expect
    .element(screen.getByLabelText('Name', { exact: false }))
    .toHaveValue('Submitted name')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Welcome flow')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('Revert waits for the canvas to be saved, then puts the live version on it', async () => {
  const gate = requestGate()
  noEnrollmentsOrIntegrations()
  // The stored automation, which the Revert sets back to its live version.
  let current: SiteAutomationResource = {
    ...STORED,
    publicationDecision: 'publish',
    draft: { ...DRAFT, trigger: eventTrigger('course_completed') },
  }
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsRevertUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        current = STORED
        return HttpResponse.json(STORED)
      },
    ),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await screen.getByLabelText('Name', { exact: false }).fill('Unsaved local name')
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Welcome flow')
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen
    .getByRole('dialog', { name: 'Revert to the live version?' })
    .getByRole('button', { name: 'Revert' })
    .click()
  await gate.received
  try {
    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
    await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeDisabled()
  } finally {
    gate.release()
  }
  await expect.element(screen.getByText('Unpublished changes reverted')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Welcome flow')
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('message.clicked')
  await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeEnabled()
})

test('Publish serializes operations and preserves the current canvas', async () => {
  const gate = requestGate()
  const draft = {
    ...DRAFT,
    trigger: eventTrigger('course_completed'),
  }
  noEnrollmentsOrIntegrations()
  // The stored automation, whose draft the Publish makes live: the editor reads it again once the
  // Publish is in.
  let current: SiteAutomationResource = { ...STORED, draft, publicationDecision: 'publish' }
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        current = { ...STORED, live: draft, publicationDecision: 'nothingToPublish', draft: null }
        return HttpResponse.json(current)
      },
    ),
  )
  const { screen } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this automation?')
  await gate.received
  try {
    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
    await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  } finally {
    gate.release()
  }
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('course_completed')
  await expect.element(screen.getByRole('combobox', { name: 'Trigger event' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
})

// What a pending Save carries is not lost by leaving (the write outlives the editor), and the
// editor takes no edit until it is answered.
// The editor with a Save of a new name pending: the test answers the write once it is done with
// it.
async function savingName() {
  const gate = requestGate()
  noEnrollmentsOrIntegrations()
  worker.use(
    getSiteAutomationsGetMockHandler(STORED),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(STORED)
      },
    ),
  )
  const rendered = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await rendered.screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await rendered.screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  return { ...rendered, answer: gate.release }
}

test('leaving with a change not saved asks first', async () => {
  noEnrollmentsOrIntegrations()
  worker.use(getSiteAutomationsGetMockHandler(STORED))
  const { screen, router } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)
  await screen.getByLabelText('Name', { exact: false }).fill('Newer name')
  router.history.push('/workspaces/101')

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await expectAccessible()
})

test('a pending Save takes no edit, and leaving meanwhile does not ask', async () => {
  const { screen, router, answer } = await savingName()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
  router.history.push('/workspaces/101')

  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/101')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
  answer()
})
