import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteAutomationResource,
  AutomationVersion,
  SiteUpdateAutomationInput,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsGetMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationsUpdateUrl,
  getSiteAutomationsRevertUrl,
  getSiteAutomationsPublishUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { eventTrigger, nodeButton, renderEditor } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { stepId, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { requestGate } from '../../test/requestGate.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'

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
  templateHold: null,
  activityState: 'active',
  topicId: null,
  publicationDecision: 'nothingToPublish',
  draft: null,
  live: LIVE,
  ...TIMESTAMPS,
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
    const { screen } = await renderEditor(
      STORED,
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
  const { screen } = await renderEditor(
    STORED,
    getSiteAutomationsGetMockHandler({ ...STORED, publicationDecision: 'publish', draft: DRAFT }),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        return siteRefusal(400, { fields: {}, form: 'The definition was refused' })
      },
    ),
  )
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
  // The stored automation, which the Revert sets back to its live version.
  let current: SiteAutomationResource = {
    ...STORED,
    publicationDecision: 'publish',
    draft: { ...DRAFT, trigger: eventTrigger('course_completed') },
  }
  const { screen } = await renderEditor(
    STORED,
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
  await screen.getByLabelText('Name', { exact: false }).fill('Unsaved local name')
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  await screen.getByLabelText('Name', { exact: false }).fill('Welcome flow')
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen
    .getByRole('dialog', { name: 'Revert automation' })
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
  // The stored automation, whose draft the Publish makes live: the editor reads it again once the
  // Publish is in.
  let current: SiteAutomationResource = { ...STORED, draft, publicationDecision: 'publish' }
  const { screen } = await renderEditor(
    STORED,
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        current = { ...STORED, live: draft, publicationDecision: 'nothingToPublish', draft: null }
        return HttpResponse.json(current)
      },
    ),
  )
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

// The editor with a Save of a new name pending: the test answers the write once it is done with
// it.
async function savingName() {
  const gate = requestGate()
  const rendered = await renderEditor(
    STORED,
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(STORED)
      },
    ),
  )
  await rendered.screen.getByLabelText('Name', { exact: false }).fill('Submitted name')
  await rendered.screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  return { ...rendered, answer: gate.release }
}

test('leaving with a change not saved asks first', async () => {
  const { screen, router } = await renderEditor(STORED)
  await screen.getByLabelText('Name', { exact: false }).fill('Newer name')
  router.history.push('/workspaces/101')

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await expectAccessible()
})

// What a pending Save carries is not lost by leaving (the write outlives the editor), and the
// editor takes no edit until it is answered.
test('a pending Save takes no edit, and leaving meanwhile does not ask', async () => {
  const { screen, router, answer } = await savingName()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
  router.history.push('/workspaces/101')

  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/101')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
  answer()
})
