import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AutomationStep,
  SiteAutomationResource,
  PathPreviewInput,
  PathPreviewResult,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationPathPreviewsPreviewUrl,
  getSiteAutomationsGetUrl,
  getSiteAutomationsPublishUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteTemplatesListMockHandler,
  getSiteTemplatesGetMockHandler,
} from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import { getSiteTopicsGetMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import {
  AUTOMATION_EDIT,
  draftAutomation,
  eventTrigger,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { malformedResponse } from '../../test/mockContract.ts'
import {
  DEFAULT_STYLE,
  emailTemplate,
  hex,
  inAppAuthor,
  EMPTY_PUBLICATION_REVIEW,
  NO_CONTACT_FIELDS,
  NO_CHANNEL_STATES,
  TIMESTAMPS,
  page,
  paragraphBlocks,
  stepId,
  testId,
} from '../../test/payloads.ts'
import {
  holdPictureUploads,
  PASTED_PICTURE_NAME,
  pastePicture,
  UPLOADED_PICTURE,
} from '../../test/pictureUpload.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { AutomationEditPage } from './edit.tsx'

const NOW = '2026-01-01T00:00:00Z'

// A stored email step in the default style; `fields` overrides its own.
function emailStep(fields: Partial<Extract<AutomationStep, { type: 'email' }>> = {}) {
  return {
    id: stepId(11),
    type: 'email',
    subject: 'Hi',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p>Hi</p>',
    integrationId: null,
    doc: null,
    ...fields,
  } satisfies AutomationStep
}

// The Automation as stored with these steps in its draft, triggered by an email click.
function stored(steps: AutomationStep[]): SiteAutomationResource {
  return draftAutomation(steps, { trigger: eventTrigger('message.clicked') })
}

const STORED = stored([
  { id: stepId(11), type: 'wait', seconds: 60 },
  { id: stepId(12), type: 'apply_tag', tag: 'vip' },
])

// Renders the editor over STORED with one Contact, answering a path preview with `response`, and
// opens Preview path for that Contact with its assumptions shown.
async function openPreview(response: PathPreviewResult) {
  const requests: unknown[] = []
  const { screen, bodies } = await renderEditor(
    STORED,
    getSiteContactsListMockHandler(
      page([
        {
          ...NO_CONTACT_FIELDS,
          ...NO_CHANNEL_STATES,
          ...TIMESTAMPS,
          id: testId(11),
          email: 'alice@example.com',
          tags: [],
          revision: 1,
        },
      ]),
    ),
    http.post<{ workspaceId: string; automationId: string }, PathPreviewInput>(
      getSiteAutomationPathPreviewsPreviewUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        requests.push(await request.json())
        return HttpResponse.json(response)
      },
    ),
  )

  await screen.getByRole('button', { name: 'Preview path' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Preview path' })
  await dialog.getByRole('combobox', { name: 'Contact' }).click()
  await screen.getByRole('option', { name: 'alice@example.com' }).click()
  await dialog.getByRole('button', { name: 'Preview assumptions' }).click()
  return { dialog, bodies, requests }
}

test('previews the saved draft for a contact with the sample trigger properties', async () => {
  const { dialog, bodies, requests } = await openPreview({
    steps: [{ stepId: stepId(11), kind: 'wait', reachedAt: NOW }],
    keyValue: 'order-42',
  })
  await dialog
    .getByRole('textbox', { name: 'Sample trigger event properties' })
    .fill('{"order_id":"order-42"}')
  await dialog.getByRole('button', { name: 'Preview path' }).click()

  await expect.element(dialog.getByText('Enrollment key order-42')).toBeVisible()
  expect(requests).toMatchObject([
    {
      contactId: testId(11),
      version: 'draft',
      eventProperties: { order_id: 'order-42' },
    },
  ])
  expect(bodies).toEqual([])
})

test('saving from the builder sends the name as typed, the trigger and the canvas steps, each with its id', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await screen.getByLabelText('Name', { exact: false }).fill('  Renamed  ')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '  Renamed  ',
        trigger: {
          kind: 'event',
          selection: { kind: 'system', action: 'message.clicked' },
          entryPolicy: 'once',
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: {
          id: stepId(1),
          steps: [
            { id: stepId(11), type: 'wait', seconds: 60 },
            { id: stepId(12), type: 'apply_tag', tag: 'vip' },
          ],
        },
      },
    ])
  await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
  // The canvas holds the Automation the Save answered, whose name the server trimmed.
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Renamed')
})

test('the Trigger card sets the Entry policy and, under again, the cooldown in hours, which the save sends as typed', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await expect.element(screen.getByLabelText('Cooldown, hours')).not.toBeInTheDocument()
  const policy = screen.getByRole('radiogroup', { name: 'Enroll a contact' })
  await expect.element(policy.getByRole('radio', { name: 'Once' })).toBeChecked()
  await policy.getByRole('radio', { name: 'Again after each enrollment ends' }).click()
  await screen.getByLabelText('Cooldown, hours').fill('24')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([{ trigger: { kind: 'event', entryPolicy: 'again', cooldownHours: 24 } }])
})

test("saving sends the Trigger's filter edited on the canvas with the Event's property tests", async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('order.completed')
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByLabelText('Event property name').fill('status')
  await screen.getByRole('textbox', { name: 'Value' }).fill('paid')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        trigger: {
          kind: 'event',
          selection: { kind: 'customer', action: 'order.completed' },
          filter: {
            kind: 'group',
            combinator: 'and',
            entries: [
              {
                kind: 'property',
                key: 'status',
                test: { kind: 'text', operator: 'eq', value: 'paid' },
              },
            ],
          },
        },
      },
    ])
})

// What the Trigger's node says while a filter of its own, an exit or the goal lacks a part.
const FILTER_INCOMPLETE =
  'Finish every test of the filters of the trigger, the exit events and the goal event: each needs a property key and a value'

// A filter the panel holds as the builder leaves it: half-typed, it shows as it was left when the
// Trigger opens again, and the Save stops on it, sending nothing, until it is complete.
test('a filter left half-typed shows as it was left when the Trigger opens again, and the Save stops on it', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('order.completed')
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('textbox', { name: 'Value' }).fill('paid')
  await nodeButton(screen, 'Wait').click()
  await expect.element(screen.getByText('Trigger event')).not.toBeInTheDocument()
  await nodeButton(screen, 'Trigger').click()

  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('paid')
  const key = screen.getByLabelText('Event property name')
  await expect.element(key).toHaveValue('')
  await expect.element(key).not.toHaveAccessibleDescription('This field is required')
  // The Save is pressed with another node's panel open, and opens the Trigger.
  await nodeButton(screen, 'Wait').click()
  await save(screen)

  await expect.element(screen.getByRole('region', { name: 'Trigger' })).toBeVisible()
  await expect.element(nodeButton(screen, 'Trigger', FILTER_INCOMPLETE)).toBeVisible()
  await expect.element(key).toHaveAccessibleDescription('This field is required')
  expect(bodies).toEqual([])
})

// A Step of a kind newer than this editor is kept as stored: the version opens read-only, with
// nothing to save that could drop it, and Publish still publishes it.
test('a version holding a step of a kind the editor does not know opens read-only', async () => {
  // A kind the contract may gain, read as the server would send it.
  const newer: AutomationStep = JSON.parse(
    JSON.stringify({ id: stepId(12), type: 'wait_for_reply' }),
  )
  const future = stored([{ id: stepId(11), type: 'wait', seconds: 60 }, newer])
  const { screen } = await renderEditor(
    future,
    http.get(getSiteAutomationsGetUrl('101', future.id), () =>
      malformedResponse(HttpResponse.json(future)),
    ),
  )

  await expect.element(nodeButton(screen, 'wait_for_reply')).toBeInTheDocument()
  await expect
    .element(
      screen.getByText('This version holds a step of a kind this editor does not know', {
        exact: false,
      }),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Remove step' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: /^Add a step/ })).not.toBeInTheDocument()
  await nodeButton(screen, 'Wait').click()
  await expect.element(screen.getByRole('textbox', { name: 'Wait (seconds)' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// An email step written in Email blocks (ADR 0218), in the default style.
const AUTHORED: AutomationStep = emailStep({
  body: '<p>Hello</p>',
  doc: paragraphBlocks('Hello'),
})

// The email step's message, opened in its dialog from the properties panel.
async function openMessage(screen: Screen) {
  await nodeButton(screen, 'Send email').click()
  await screen.getByRole('button', { name: 'Edit message' }).click()
  await expect.element(screen.getByText('Hello')).toBeVisible()
  return screen.getByRole('dialog', { name: 'Email body' })
}

// The message is written in the Email blocks editor in its dialog, its "/" menu and its Style panel
// at hand; the preview text is beside the subject, in the step's panel. Escape closes the menu or
// the panel it is pressed in, not the dialog. A Save sends the step's content (ADR 0218).
test('an email step is written in the editor, with its preview text and style, and saved', async () => {
  const { screen, saved } = await renderEditor(stored([AUTHORED]))
  const dialog = await openMessage(screen)
  await expectAccessible()

  await screen.getByText('Hello').click()
  await userEvent.keyboard('{End}{Enter}/')
  await expect.element(screen.getByRole('option', { name: /^Button/ })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('option', { name: /^Button/ })).not.toBeInTheDocument()
  await expect.element(dialog).toBeVisible()
  await userEvent.keyboard('{Backspace}{Backspace}')
  await dialog.getByRole('button', { name: 'Style' }).click()
  const panel = screen.getByRole('dialog', { name: 'Message style' })
  await screen.getByLabelText('Heading font').fill('Georgia, serif')
  await userEvent.keyboard('{Escape}')
  await expect.element(panel).not.toBeInTheDocument()
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Done' }).click()
  await panelOf(screen, 'Send email')
    .getByRole('textbox', { name: 'Preview text' })
    .fill('A gift inside')
  await save(screen)

  await expect.poll(saved).toMatchObject([
    [
      {
        id: stepId(11),
        type: 'email',
        previewText: 'A gift inside',
        style: { ...DEFAULT_STYLE, headingFont: 'Georgia, serif' },
        doc: [{ type: 'paragraph', content: [{ type: 'text', text: 'Hello' }] }],
      },
    ],
  ])
})

// Closing the dialog takes the editor away, and with it the address an upload puts into the
// message: while a picture uploads, Done is disabled and the dialog stays open.
test('the message dialog stays open while a picture uploads', async () => {
  const release = holdPictureUploads()
  const { screen } = await renderEditor(stored([AUTHORED]))
  const dialog = await openMessage(screen)
  await screen.getByText('Hello').click()
  pastePicture(screen.getByText('Hello').element())

  await expect.element(dialog.getByRole('button', { name: 'Done' })).toBeDisabled()
  await expect.element(dialog).toBeVisible()
  release()
  await expect
    .element(dialog.getByRole('img', { name: PASTED_PICTURE_NAME }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  await expect.element(dialog.getByRole('button', { name: 'Done' })).toBeEnabled()
  await dialog.getByRole('button', { name: 'Done' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
})

// Starting from a Template copies its content into the step (ADR 0003): its subject, preview text,
// style and document, read as the Template is now. A message already written asks first.
test('an email step starts from a Template, which copies its content into the step', async () => {
  const welcome = emailTemplate({
    subject: 'Welcome aboard',
    previewText: 'Your first course',
    style: { ...DEFAULT_STYLE, accentColor: hex('ff5500') },
    doc: paragraphBlocks('From the template'),
  })
  const { screen, saved } = await renderEditor(
    stored([AUTHORED]),
    getSiteTemplatesListMockHandler(page([welcome])),
    getSiteTemplatesGetMockHandler(welcome),
  )
  const dialog = await openMessage(screen)

  await dialog.getByRole('button', { name: 'Start from template' }).click()
  await screen.getByRole('menuitem', { name: 'Welcome' }).click()
  await screen.getByRole('button', { name: 'Replace' }).click()
  await expect.element(dialog.getByText('From the template')).toBeVisible()
  await expect.element(dialog.getByText('Hello')).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Done' }).click()
  await expect
    .element(panelOf(screen, 'Send email').getByRole('textbox', { name: 'Preview text' }))
    .toHaveValue('Your first course')
  await save(screen)

  await expect.poll(saved).toMatchObject([
    [
      {
        subject: 'Welcome aboard',
        previewText: 'Your first course',
        style: { accentColor: hex('ff5500') },
        doc: welcome.doc,
      },
    ],
  ])
})

// An archived Automation is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a builder whose Save would answer 409.
test('an archived automation opens its page instead of the builder', async () => {
  // Mounted by hand rather than through renderEditor, for the router it navigates.
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...STORED,
      publicationDecision: 'archived',
      archivedAt: NOW,
    }),
  )

  const { screen, router } = await renderWithRouter(<AutomationEditPage />, AUTOMATION_EDIT)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(automationsReportRoute, { workspaceId: '101', automationId: testId(5) })
        .initialPath,
    )
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

test('saving a scoped email opt-out exit keeps its scope', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add exit event' }).click()
  await screen.getByRole('combobox', { name: 'Event', exact: true }).fill('email.unsubscribed')
  await screen
    .getByRole('checkbox', { name: 'Only when this automation’s email is opted out' })
    .click()
  await expectAccessible()
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        exitEvents: [
          {
            selection: { kind: 'system', action: 'email.unsubscribed' },
            coversAutomationEmail: true,
          },
        ],
      },
    ])
})

// The lint's warnings of an email step (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

const EMAILS = stored([
  emailStep({ body: '<img src="https://cdn.example.com/hero.png">' }),
  emailStep({ id: stepId(12), subject: 'Again', body: '<p>Again</p>' }),
])

const WARNED: SiteAutomationResource = {
  ...EMAILS,
  revision: 2,
  warnings: [{ stepId: stepId(11), warnings: [missingAlt] }],
}

// The builder's Publish names the revision its review was read on, not the one the builder read
// (ADR 0205).
test('Publish shows the topic and the warnings of the email steps beside the review, and still publishes the reviewed revision', async () => {
  const published: unknown[] = []
  const promotions = { id: testId(1), name: 'Promotions', archived: false }
  const { screen } = await renderEditor(
    { ...WARNED, topicId: promotions.id },
    getSiteTopicsGetMockHandler(promotions),
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      revision: 7,
      authors: [inAppAuthor('Ada')],
    }),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        published.push(await request.json())
        return HttpResponse.json({
          ...WARNED,
          activityState: 'active',
          live: WARNED.draft,
          publicationDecision: 'nothingToPublish',
          draft: null,
        })
      },
    ),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect.element(dialog.getByText('Send email: Hi')).toBeVisible()
  await expectAccessible()
  await expect
    .element(dialog.getByText(/Topic: Promotions\. It cannot be changed or removed once/))
    .toBeVisible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expect.element(dialog.getByText(missingAlt.element)).toBeVisible()
  // The review of the draft sits beside the warnings, in the same dialog.
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('Ada in the app'))
    .toBeVisible()
  expect(published).toEqual([])
  await dialog.getByRole('button', { name: 'Publish' }).click()

  await expect.poll(() => published).toEqual([{ revision: 7 }])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
})

test('an empty Workspace can save a delivery Trigger for SMS alone', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('Message delivered')
  await screen.getByRole('option', { name: 'Message delivered', exact: false }).click()
  await userEvent.tab()
  await expect.element(screen.getByRole('combobox', { name: 'Channels' })).toHaveFocus()
  await userEvent.keyboard('{ArrowDown}')
  await expect.element(screen.getByRole('option', { name: 'SMS', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: 'Email', exact: true }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'SMS', exact: true }).click()
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        trigger: {
          kind: 'event',
          selection: { kind: 'system', action: 'message.delivered', channels: ['sms'] },
        },
      },
    ])
})
