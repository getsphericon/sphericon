import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import {
  handleSiteAutomationsGet,
  handleSiteAutomationsPublish,
  handleSiteAutomationsReview,
  handleSiteAutomationsUnknownPath,
  handleSiteAutomationsUpdate,
  handleSiteEnrollmentsList,
  handleSiteEventsActions,
  handleSiteEventsPropertyKeys,
  handleSiteTagsList,
  handleSiteTemplatesGet,
  handleSiteTemplatesList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  AutomationStep,
  EventFilter,
  SiteAutomationResource,
} from '../../generated/site/types.gen.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { answerOf, revisionChanged } from '../../test/answers.ts'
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
import {
  DEFAULT_STYLE,
  emailTemplate,
  eventActions,
  hex,
  inAppAuthor,
  NO_DRAFT_REVIEW,
  page,
  paragraphBlocks,
  stepId,
  testId,
  workspace,
} from '../../test/payloads.ts'
import {
  holdPictureUploads,
  PASTED_PICTURE_NAME,
  pastePicture,
  UPLOADED_PICTURE,
} from '../../test/pictureUpload.ts'
import { problem } from '../../test/problem.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { AutomationEditPage } from './edit.tsx'

const NOW = '2026-01-01T00:00:00Z'

// The Automation as stored with these steps in its draft, triggered by an email click.
function stored(steps: AutomationStep[]): SiteAutomationResource {
  return draftAutomation(steps, { trigger: eventTrigger('email.clicked') })
}

const STORED = stored([
  { id: stepId(11), type: 'wait', seconds: 60 },
  { id: stepId(12), type: 'apply_tag', tag: 'vip' },
])

test('saving from the builder sends the name as typed, the trigger and the canvas steps, each with its id', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await expect
    .element(screen.getByRole('link', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(5)}/report`)
  await screen.getByLabelText('Name', { exact: false }).fill('  Renamed  ')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '  Renamed  ',
        trigger: {
          kind: 'event',
          action: 'email.clicked',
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
  await screen.getByRole('combobox', { name: 'Enroll a contact' }).click()
  await screen.getByRole('option', { name: 'Again after each enrollment ends' }).click()
  await screen.getByLabelText('Cooldown, hours').fill('24')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([{ trigger: { kind: 'event', entryPolicy: 'again', cooldownHours: 24 } }])
})

test('the Trigger card suggests the property keys of recent events of its action as the Enrollment key, and the save sends the one picked', async () => {
  const asked: (string | null)[] = []
  const { screen, bodies } = await renderEditor(
    STORED,
    handleSiteEventsPropertyKeys(({ request }) => {
      asked.push(new URL(request.url).searchParams.get('action'))
      return HttpResponse.json({ keys: ['order_id', 'total'] })
    }),
  )
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Enrollment key' }).click()
  await screen.getByRole('option', { name: 'order_id' }).click()
  await save(screen)

  expect(asked).toContain('email.clicked')
  await expect
    .poll(() => bodies)
    .toMatchObject([
      { trigger: { kind: 'event', action: 'email.clicked', enrollmentKey: 'order_id' } },
    ])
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
          action: 'order.completed',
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

// A filter the panel holds as the builder leaves it: half-typed, it shows as it was left when the
// Trigger opens again, and the Save stops on it, sending nothing, until it is complete.
test('a filter left half-typed shows as it was left when the Trigger opens again, and the Save stops on it', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('textbox', { name: 'Value' }).fill('paid')
  await nodeButton(screen, 'Wait').click()
  await expect.element(screen.getByText('Trigger event')).not.toBeInTheDocument()
  await nodeButton(screen, 'Trigger').click()

  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('paid')
  await expect.element(screen.getByLabelText('Event property name')).toHaveValue('')
  await save(screen)

  await expect.element(screen.getByText('Filter incomplete')).toBeInTheDocument()
  expect(bodies).toEqual([])
})

// An exit event's filter is held the same way: half-typed, it is still there when the Trigger opens
// again.
test("an exit event's filter left half-typed shows as it was left when the Trigger opens again", async () => {
  const { screen } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add exit event' }).click()
  const exit = screen.getByRole('group', { name: 'Exit event 1' })
  await exit.getByRole('combobox', { name: 'Event', exact: true }).fill('order.closed')
  await exit.getByRole('button', { name: 'Add rule' }).click()
  await exit.getByRole('textbox', { name: 'Value' }).fill('cancelled')
  await nodeButton(screen, 'Wait').click()
  await expect.element(screen.getByText('Trigger event')).not.toBeInTheDocument()
  await nodeButton(screen, 'Trigger').click()

  await expect.element(exit.getByRole('textbox', { name: 'Value' })).toHaveValue('cancelled')
  await expect.element(exit.getByLabelText('Event property name')).toHaveValue('')
})

// An Event filter the way the server stores it: a property test of the Event's status.
function statusIs(value: string): EventFilter {
  return {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'property', key: 'status', test: { kind: 'text', operator: 'eq', value } }],
  }
}

test('the stored filters of the Trigger and of an exit event show in their builders, and a Save sends them as they were', async () => {
  const automation = draftAutomation([{ id: stepId(11), type: 'wait', seconds: 60 }], {
    trigger: { ...eventTrigger('order.completed'), filter: statusIs('paid') },
  })
  const withExit: SiteAutomationResource = {
    ...automation,
    draft: automation.draft && {
      ...automation.draft,
      exitEvents: [{ action: 'order.closed', filter: statusIs('cancelled') }],
    },
  }
  const { screen, bodies } = await renderEditor(withExit)
  await nodeButton(screen, 'Trigger').click()

  await expect.element(screen.getByRole('textbox', { name: 'Value' }).first()).toHaveValue('paid')
  await expect
    .element(
      screen.getByRole('group', { name: 'Exit event 1' }).getByRole('textbox', { name: 'Value' }),
    )
    .toHaveValue('cancelled')
  await screen.getByRole('textbox', { name: 'Name', exact: true }).fill('Renamed')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        trigger: { kind: 'event', action: 'order.completed', filter: statusIs('paid') },
        exitEvents: [{ action: 'order.closed', filter: statusIs('cancelled') }],
      },
    ])
})

test("the filter of a Tag's Trigger offers the Workspace's Tags as the tag tested", async () => {
  const { screen } = await renderEditor(
    STORED,
    handleSiteTagsList({
      body: {
        items: [{ id: testId(1), name: 'trial', createdAt: NOW }],
        page: 1,
        pageSize: 100,
        totalItems: 1,
        totalPages: 1,
      },
    }),
  )

  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('contact.tagged')
  await screen.getByRole('option', { name: /contact\.tagged/ }).click()
  // The pick puts the code in the field, not its words.
  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('contact.tagged')
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByLabelText('Event property name').fill('tag')
  await screen.getByRole('combobox', { name: 'Value' }).click()

  await expect.element(screen.getByRole('option', { name: 'trial' })).toBeVisible()
})

test('saving sends a goal event added on the canvas, an Event matcher with its filter', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add goal event' }).click()
  await screen.getByRole('combobox', { name: 'Event', exact: true }).fill('order.closed')
  await screen
    .getByRole('group', { name: 'Goal event' })
    .getByRole('button', { name: 'Add rule' })
    .click()
  await screen.getByLabelText('Event property name').fill('status')
  await screen.getByRole('textbox', { name: 'Value' }).fill('paid')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        exitEvents: [],
        goalEvent: {
          action: 'order.closed',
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

// A tree of every fork kind and an End (ADR 0124): a Branch with an unknown path, a Split nested in
// one of its paths, an End finishing `otherwise`.
const TREE: AutomationStep[] = [
  {
    id: stepId(20),
    type: 'branch',
    paths: [
      {
        id: stepId(21),
        condition: {
          kind: 'group',
          combinator: 'and',
          entries: [{ kind: 'event', action: 'email.opened', operator: 'atLeast', times: 1 }],
        },
        steps: [
          {
            id: stepId(22),
            type: 'split',
            paths: [
              {
                id: stepId(23),
                weight: 30,
                steps: [{ id: stepId(24), type: 'wait', seconds: 60 }],
              },
              { id: stepId(25), weight: 70, steps: [] },
            ],
          },
        ],
      },
    ],
    otherwise: { id: stepId(26), steps: [{ id: stepId(27), type: 'end' }] },
    unknown: { id: stepId(28), steps: [] },
  },
  { id: stepId(29), type: 'apply_tag', tag: 'done' },
]

// Branches, Splits and End are edited (ADR 0124): a version holding them opens editable and draws
// each.
test('a version holding forks and an End opens editable', async () => {
  const { screen } = await renderEditor(
    stored(TREE),
    handleSiteAutomationsUnknownPath({ body: { needed: true } }),
  )
  await expect.element(nodeButton(screen, 'Branch')).toBeInTheDocument()
  await expect.element(nodeButton(screen, 'Split')).toBeInTheDocument()
  await expect.element(nodeButton(screen, 'End')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeEnabled()
  await expect
    .element(
      screen
        .getByRole('group', { name: 'Branch', exact: true })
        .getByRole('button', { name: 'Remove step' }),
    )
    .toBeEnabled()
})

// A Step of a kind newer than this editor is kept as stored: the version opens read-only, with
// nothing to save that could drop it, and Publish still publishes it.
test('a version holding a step of a kind the editor does not know opens read-only', async () => {
  // A kind the contract may gain, read as the server would send it.
  const newer: AutomationStep = JSON.parse(
    JSON.stringify({ id: stepId(12), type: 'wait_for_reply' }),
  )
  const { screen } = await renderEditor(
    stored([{ id: stepId(11), type: 'wait', seconds: 60 }, newer]),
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

// An Enroll step (ADR 0125) is not edited here yet: the version holding one opens as it is, read-only,
// with nothing to save that could drop it.
test('a version holding an Enroll step opens read-only and keeps it', async () => {
  const enroll: AutomationStep = { id: stepId(12), type: 'enroll', automationId: testId(7) }
  const { screen } = await renderEditor(
    stored([{ id: stepId(11), type: 'wait', seconds: 60 }, enroll]),
  )

  await expect.element(nodeButton(screen, 'enroll')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Remove step' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// A Set field and a Notify step (ADR 0125) are not edited here yet either: the version holding them
// opens as it is, read-only, with nothing to save that could drop them.
test('a version holding a Set field and a Notify step opens read-only and keeps them', async () => {
  const setField: AutomationStep = {
    id: stepId(12),
    type: 'set_field',
    field: 'plan',
    value: { kind: 'clear' },
  }
  const notify: AutomationStep = {
    id: stepId(13),
    type: 'notify',
    membershipIds: [testId(3)],
    text: 'A lead asked for a demo',
  }
  const { screen } = await renderEditor(
    stored([{ id: stepId(11), type: 'wait', seconds: 60 }, setField, notify]),
  )

  await expect.element(nodeButton(screen, 'Set a field')).toBeInTheDocument()
  await expect.element(nodeButton(screen, 'Notify the team')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Remove step' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('shows no failed enrollments when none has a recorded reason', async () => {
  const { screen } = await renderEditor(
    STORED,
    handleSiteEnrollmentsList(({ request }) => {
      const params = new URL(request.url).searchParams
      expect(params.get('withFailure')).toBe('true')
      return HttpResponse.json(page([]))
    }),
  )

  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: /Failed enrollments/ }))
    .not.toBeInTheDocument()
})

test('lists the enrollments an HTTP step failed, with the reason and the response', async () => {
  const { screen } = await renderEditor(
    STORED,
    handleSiteEnrollmentsList({
      body: page([
        {
          id: testId(9),
          automationId: testId(5),
          contactId: testId(107),
          progressState: 'failed',
          ordinal: 1,
          awaited: [],
          http: [],
          failure: { kind: 'http_status', status: 503, excerpt: 'upstream unavailable' },
          createdAt: NOW,
          updatedAt: NOW,
        },
      ]),
    }),
  )

  await screen.getByRole('button', { name: 'Failed enrollments (1)' }).click()

  await expect.element(screen.getByText('The receiver answered 503')).toBeInTheDocument()
  await expect.element(screen.getByText('upstream unavailable')).toBeInTheDocument()
})

// An Enrollment an HTTP step failed on, answered by the 500s.
function failed(n: number) {
  return {
    id: testId(n),
    automationId: testId(5),
    contactId: testId(100 + n),
    progressState: 'failed' as const,
    ordinal: 1,
    awaited: [],
    http: [],
    failure: { kind: 'http_status' as const, status: 500 + n, excerpt: `excerpt ${n}` },
    createdAt: NOW,
    updatedAt: NOW,
  }
}

test('pages and searches the failed enrollments through the route', async () => {
  const requests: string[] = []
  const lists = new Map([
    ['1|', { items: [failed(1)], page: 1, pageSize: 1, totalItems: 2, totalPages: 2 }],
    ['2|', { items: [failed(2)], page: 2, pageSize: 1, totalItems: 2, totalPages: 2 }],
    [
      '1|' + testId(102),
      { items: [failed(2)], page: 1, pageSize: 1, totalItems: 1, totalPages: 1 },
    ],
  ])
  const { screen, router } = await renderEditor(
    STORED,
    handleSiteEnrollmentsList(({ request }) => {
      const params = new URL(request.url).searchParams
      const key = `${params.get('page')}|${params.get('search') ?? ''}`
      requests.push(key)
      return HttpResponse.json(answerOf(lists, key))
    }),
  )

  await screen.getByRole('button', { name: 'Failed enrollments (2)' }).click()
  await expect.element(screen.getByText('excerpt 1')).toBeVisible()
  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.element(screen.getByText('excerpt 2')).toBeVisible()
  expect(router.state.location.search).toMatchObject({ page: 2 })

  await screen.getByRole('textbox', { name: 'Contact ID' }).fill(testId(102))
  await expect.poll(() => requests).toContain('1|' + testId(102))
  expect(router.state.location.search).toEqual({ search: testId(102) })
})

// An email step written in Email blocks (ADR 0218), in the default style.
const AUTHORED: AutomationStep = {
  id: stepId(11),
  type: 'email',
  subject: 'Hi',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p>Hello</p>',
  doc: paragraphBlocks('Hello'),
  integrationId: null,
}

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
  await expect.element(dialog.getByRole('button', { name: 'Preview' })).toBeVisible()

  await screen.getByText('Hello').click()
  await userEvent.keyboard('{End}{Enter}/')
  await expect.element(screen.getByRole('option', { name: /^Button/ })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('option', { name: /^Button/ })).not.toBeInTheDocument()
  await expect.element(dialog).toBeVisible()
  await userEvent.keyboard('{Backspace}{Backspace}')
  await dialog.getByRole('button', { name: 'Style' }).click()
  const panel = screen.getByRole('dialog', { name: 'Message style' })
  await expect.element(panel.getByRole('button', { name: 'Close' })).toBeVisible()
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
    handleSiteTemplatesList({ body: page([welcome]) }),
    handleSiteTemplatesGet({ body: welcome }),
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

test('the builder edits the draft and shows it pending above the live version', async () => {
  const { screen } = await renderEditor({
    ...STORED,
    activityState: 'active',
    live: {
      number: 1,
      trigger: {
        kind: 'event',
        action: 'email.opened',
        entryPolicy: 'once',
        cooldownHours: 1,
        enrollmentKey: '',
      },
      exitEvents: [],
      goalEvent: null,
      steps: { id: stepId(1), steps: [] },
    },
    draft: {
      number: 2,
      trigger: {
        kind: 'event',
        action: 'email.clicked',
        entryPolicy: 'once',
        cooldownHours: 1,
        enrollmentKey: '',
      },
      exitEvents: [],
      goalEvent: null,
      steps: { id: stepId(1), steps: [] },
    },
  })
  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await nodeButton(screen, 'Trigger').click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Trigger event' }))
    .toHaveValue('email.clicked')
})

// An archived Automation is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a builder whose Save would answer 409.
test('an archived automation opens its page instead of the builder', async () => {
  // Mounted by hand rather than through renderEditor, for the router it navigates.
  worker.use(handleSiteAutomationsGet({ body: { ...STORED, archivedAt: NOW } }))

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

test('saving sends the exit events added on the canvas, less the one removed', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add exit event' }).click()
  await screen.getByRole('combobox', { name: 'Event', exact: true }).fill('order.cancelled')
  await screen.getByRole('button', { name: 'Add exit event' }).click()
  await screen
    .getByRole('group', { name: 'Exit event 2' })
    .getByRole('combobox', { name: 'Event', exact: true })
    .fill('order.refunded')
  // The first exit event is order.cancelled.
  await screen
    .getByRole('group', { name: 'Exit event 1' })
    .getByRole('button', { name: 'Remove', exact: true })
    .click()
  await save(screen)

  await expect.poll(() => bodies).toMatchObject([{ exitEvents: [{ action: 'order.refunded' }] }])
})

// The Workspace the builder edits in, with no postal address yet (ADR 0156).
const NO_ADDRESS = workspace({ postalAddress: null })

test('an email step on the canvas shows the missing postal address with a link to the setting', async () => {
  const { screen } = await renderEditor(
    stored([
      {
        id: stepId(11),
        type: 'email',
        subject: 'Hi',
        previewText: '',
        style: DEFAULT_STYLE,
        body: '<p>Hi</p>',
        integrationId: null,
        doc: null,
      },
    ]),
    handleSiteWorkspacesList({ body: [NO_ADDRESS] }),
  )

  await expect.element(screen.getByText(/This workspace has no postal address/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Set the postal address' }))
    .toHaveAttribute('href', '/workspaces/101/settings')
})

test('a canvas without an email step shows no postal address notice', async () => {
  const { screen } = await renderEditor(STORED, handleSiteWorkspacesList({ body: [NO_ADDRESS] }))

  await expect.element(nodeButton(screen, 'Wait')).toBeVisible()
  await expect
    .element(screen.getByText(/This workspace has no postal address/))
    .not.toBeInTheDocument()
})

// The lint's warnings of an email step (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

const EMAILS = stored([
  {
    id: stepId(11),
    type: 'email',
    subject: 'Hi',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<img src="https://cdn.example.com/hero.png">',
    integrationId: null,
    doc: null,
  },
  {
    id: stepId(12),
    type: 'email',
    subject: 'Again',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p>Again</p>',
    integrationId: null,
    doc: null,
  },
])

const WARNED: SiteAutomationResource = {
  ...EMAILS,
  revision: 2,
  warnings: [{ stepId: stepId(11), warnings: [missingAlt] }],
}

test("a save shows each email step's warnings in its panel, with their message and element", async () => {
  let current = EMAILS
  const { screen } = await renderEditor(
    EMAILS,
    handleSiteAutomationsGet(() => HttpResponse.json(current)),
    handleSiteAutomationsUpdate(() => {
      current = WARNED
      return HttpResponse.json(WARNED)
    }),
  )
  await nodeButton(screen, 'Send email', 'Hi').click()
  const properties = panelOf(screen, 'Send email')
  await expect.element(properties.getByLabelText('Subject')).toHaveValue('Hi')
  await expect.element(properties.getByText('Image has no alt text')).not.toBeInTheDocument()

  await save(screen)

  await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
  await expect.element(properties.getByText('Image has no alt text')).toBeVisible()
  await expect.element(properties.getByText(missingAlt.element)).toBeVisible()
})

test('Publish shows the warnings of the email steps beside the review, and still publishes', async () => {
  const published: string[] = []
  const { screen } = await renderEditor(
    WARNED,
    handleSiteAutomationsReview({ body: { ...NO_DRAFT_REVIEW, authors: [inAppAuthor('Ada')] } }),
    handleSiteAutomationsPublish(({ params }) => {
      published.push(params.id)
      return HttpResponse.json({
        ...WARNED,
        activityState: 'active',
        live: WARNED.draft,
        draft: null,
      })
    }),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect.element(dialog.getByText('Send email: Hi')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expect.element(dialog.getByText(missingAlt.element)).toBeVisible()
  // The review of the draft sits beside the warnings, in the same dialog.
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('Ada in the app'))
    .toBeVisible()
  expect(published).toEqual([])
  await dialog.getByRole('button', { name: 'Publish' }).click()

  await expect.poll(() => published).toEqual([testId(5)])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
})

// The builder's Publish names the revision its review was read on, not the one the builder read
// (ADR 0205); a draft changed again while the review is open is refused, and the refusal is said.
test('Publish names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  const { screen } = await renderEditor(
    WARNED,
    handleSiteAutomationsReview({ body: { ...NO_DRAFT_REVIEW, revision: 7 } }),
    handleSiteAutomationsPublish(recording(bodies, revisionChanged)),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this automation?')

  await expect.poll(() => bodies).toEqual([{ revision: 7 }])
  await expect.element(screen.getByText('Failed to change automation status')).toBeInTheDocument()
})

// A Publish the API refuses for a From on no verified Sending domain (ADR 0233) says so, with a
// link to Domains where it is verified.
test('a Publish refused for an unverified From links to Domains', async () => {
  const { screen } = await renderEditor(
    WARNED,
    handleSiteAutomationsReview({ body: NO_DRAFT_REVIEW }),
    handleSiteAutomationsPublish(() =>
      problem(409, {
        code: 'unverified_from',
        detail: 'a send step sends from an unverified from: Mailpit sends from hello@example.com',
      }),
    ),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this automation?')

  await expect.element(screen.getByText(/Mailpit sends from hello@example.com/)).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Open domains' })).toBeVisible()
})

// The review a Publish is confirmed on refuses what the Publish would (ADR 0203): the same From
// refused there says so with the same link to Domains, and the confirmation does not open.
test('a review refused for an unverified From links to Domains and opens nothing', async () => {
  const { screen } = await renderEditor(
    WARNED,
    handleSiteAutomationsReview(() =>
      problem(409, {
        code: 'unverified_from',
        detail: 'a send step sends from an unverified from: Mailpit sends from hello@example.com',
      }),
    ),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect.element(screen.getByText(/Mailpit sends from hello@example.com/)).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Open domains' })).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Publish this automation?' }))
    .not.toBeInTheDocument()
})

// Fills an Event field with a click, which warns of nothing, then with an open, which warns that
// clicks are a stronger signal, and saves.
async function fillOpenAndSave(screen: Screen, field: Locator) {
  const warning = screen.getByText(/clicks are a stronger signal/i)
  await field.fill('email.clicked')
  await expect.element(warning).not.toBeInTheDocument()
  await field.fill('email.opened')
  await expect.element(warning).toBeVisible()
  await save(screen)
}

test('the Trigger warns on an open and saves the matcher', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await fillOpenAndSave(
    screen,
    screen.getByRole('combobox', { name: 'Trigger event', exact: true }),
  )
  await expect.poll(() => bodies).toMatchObject([{ trigger: { action: 'email.opened' } }])
})

test.each([
  { editor: 'exit', sent: { exitEvents: [{ action: 'email.opened' }] } },
  { editor: 'goal', sent: { goalEvent: { action: 'email.opened' } } },
])('the $editor warns on an open and saves the matcher', async ({ editor, sent }) => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: `Add ${editor} event` }).click()
  await fillOpenAndSave(screen, screen.getByRole('combobox', { name: 'Event', exact: true }))
  await expect.poll(() => bodies).toMatchObject([sent])
})

test("the Trigger event suggests the Workspace's own actions after the built-in events, and no other System event", async () => {
  const { screen } = await renderEditor(
    STORED,
    handleSiteEventsActions({ body: eventActions(['email.sent', 'order.completed']) }),
  )
  await nodeButton(screen, 'Trigger').click()
  const trigger = screen.getByRole('combobox', { name: 'Trigger event' })
  await trigger.fill('')
  await trigger.click()
  const listbox = screen.getByRole('listbox')
  await expect.element(listbox.getByText('Custom events')).toBeVisible()

  const options = listbox
    .getByRole('option')
    .elements()
    .map((option) => option.textContent)
  expect(options.at(0)).toBe('Became a contactcontact.created')
  expect(options.at(-1)).toBe('order.completed')
  expect(options).not.toContain('Was sent an emailemail.sent')
})
