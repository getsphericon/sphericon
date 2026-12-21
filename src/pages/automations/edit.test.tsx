import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import type {
  AutomationStep,
  EventFilter,
  SiteAutomationResource,
  PathPreviewInput,
  SiteUpdateAutomationInput,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsCheckUnknownPathMockHandler,
  getSiteEnrollmentsListMockHandler,
  getSiteAutomationsGetMockHandler,
  getSiteAutomationsReviewMockHandler,
  getSiteAutomationsUpdateMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationPathPreviewsPreviewUrl,
  getSiteEnrollmentsListUrl,
  getSiteAutomationsGetUrl,
  getSiteAutomationsUpdateUrl,
  getSiteAutomationsPublishUrl,
  getSiteAutomationsReviewUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteEventsPropertyKeysUrl } from '../../generated/site-orval/site-events/site-events.ts'
import { getSiteTagsListMockHandler } from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import {
  getSiteTemplatesListMockHandler,
  getSiteTemplatesGetMockHandler,
} from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import { getSiteTopicsGetMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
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
  EMPTY_PUBLICATION_REVIEW,
  NO_CONTACT_FIELDS,
  NO_CHANNEL_STATES,
  TIMESTAMPS,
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
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationEditPage } from './edit.tsx'

const NOW = '2026-01-01T00:00:00Z'

// The Automation as stored with these steps in its draft, triggered by an email click.
function stored(steps: AutomationStep[]): SiteAutomationResource {
  return draftAutomation(steps, { trigger: eventTrigger('message.clicked') })
}

const STORED = stored([
  { id: stepId(11), type: 'wait', seconds: 60 },
  { id: stepId(12), type: 'apply_tag', tag: 'vip' },
])

test('previews the saved draft for a contact with the sample trigger properties', async () => {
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
        return HttpResponse.json({
          steps: [{ stepId: stepId(11), kind: 'wait', reachedAt: NOW }],
          keyValue: 'order-42',
        })
      },
    ),
  )

  await screen.getByRole('button', { name: 'Preview path' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Preview path' })
  await dialog.getByRole('combobox', { name: 'Contact' }).click()
  await screen.getByRole('option', { name: 'alice@example.com' }).click()
  await dialog.getByRole('button', { name: 'Preview assumptions' }).click()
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

test('sample trigger properties that are no JSON object block the preview under their field', async () => {
  const requests: unknown[] = []
  const { screen } = await renderEditor(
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
        return HttpResponse.json({ steps: [] })
      },
    ),
  )

  await screen.getByRole('button', { name: 'Preview path' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Preview path' })
  await dialog.getByRole('combobox', { name: 'Contact' }).click()
  await screen.getByRole('option', { name: 'alice@example.com' }).click()
  await dialog.getByRole('button', { name: 'Preview assumptions' }).click()
  const properties = dialog.getByRole('textbox', { name: 'Sample trigger event properties' })
  await properties.fill('["order-42"]')
  await dialog.getByRole('button', { name: 'Preview path' }).click()

  await expect.element(properties).toHaveAccessibleDescription('Enter a JSON object')
  expect(requests).toEqual([])
})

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
  await screen.getByRole('combobox', { name: 'Enroll a contact' }).click()
  await screen.getByRole('option', { name: 'Again after each enrollment ends' }).click()
  await screen.getByLabelText('Cooldown, hours').fill('24')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([{ trigger: { kind: 'event', entryPolicy: 'again', cooldownHours: 24 } }])
})

test.each([
  {
    label: 'Email confirmed',
    action: 'email.confirmed',
    key: 'provenance',
    value: 'double_opt_in',
  },
  {
    label: 'Submitted an on-site form',
    action: 'onsite_form.submitted',
    key: 'formId',
    value: testId(22),
  },
])(
  'an empty event log still offers $label as an Automation Trigger',
  async ({ label, action, key, value }) => {
    const { screen, bodies } = await renderEditor(STORED)
    await nodeButton(screen, 'Trigger').click()
    await screen.getByRole('combobox', { name: 'Trigger event' }).fill(label)
    await screen.getByRole('option', { name: label, exact: false }).click()
    await screen.getByRole('button', { name: 'Add rule' }).click()
    await screen.getByRole('combobox', { name: 'Field' }).click()
    await screen.getByRole('option', { name: key, exact: true }).click()
    await screen.getByRole('textbox', { name: 'Value' }).fill(value)
    await save(screen)

    await expect
      .poll(() => bodies)
      .toMatchObject([
        {
          trigger: {
            kind: 'event',
            selection: { kind: 'system', action },
            filter: { entries: [{ kind: 'property', key, test: { kind: 'text', value } }] },
          },
        },
      ])
  },
)

test('the Trigger card suggests the property keys of recent events of its action as the Enrollment key, and the save sends the one picked', async () => {
  const asked: (string | null)[] = []
  const { screen, bodies } = await renderEditor(
    STORED,
    http.get<{ workspaceId: string }>(
      getSiteEventsPropertyKeysUrl(':workspaceId'),
      ({ request }) => {
        asked.push(new URL(request.url).searchParams.get('action'))
        return HttpResponse.json({ keys: ['order_id', 'total'] })
      },
    ),
  )
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Enrollment key' }).click()
  await screen.getByRole('option', { name: 'order_id' }).click()
  await save(screen)

  expect(asked).toContain('message.clicked')
  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        trigger: {
          kind: 'event',
          selection: { kind: 'system', action: 'message.clicked' },
          enrollmentKey: 'order_id',
        },
      },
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
  await save(screen)

  await expect.element(nodeButton(screen, 'Trigger', FILTER_INCOMPLETE)).toBeVisible()
  await expect.element(key).toHaveAccessibleDescription('This field is required')
  expect(bodies).toEqual([])
})

// The Save opens the Trigger when its filter lacks a part while another node's panel is open, and
// the control of the test says what it lacks.
test('a Save opens the Trigger whose filter is half-typed and marks the test', async () => {
  const { screen, bodies } = await renderEditor(STORED)
  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('order.completed')
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('textbox', { name: 'Value' }).fill('paid')
  await nodeButton(screen, 'Wait').click()
  await save(screen)

  await expect.element(screen.getByRole('region', { name: 'Trigger' })).toBeVisible()
  await expect
    .element(screen.getByLabelText('Event property name'))
    .toHaveAccessibleDescription('This field is required')
  expect(bodies).toEqual([])
})

// An exit event's filter is held the same way: half-typed, it is still there when the Trigger opens
// again, and a Save marks what it lacks.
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
  const key = exit.getByLabelText('Event property name')
  await expect.element(key).toHaveValue('')
  await save(screen)
  await expect.element(key).toHaveAccessibleDescription('This field is required')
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
      exitEvents: [
        { selection: { kind: 'customer', action: 'order.closed' }, filter: statusIs('cancelled') },
      ],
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
        trigger: {
          kind: 'event',
          selection: { kind: 'customer', action: 'order.completed' },
          filter: statusIs('paid'),
        },
        exitEvents: [
          {
            selection: { kind: 'customer', action: 'order.closed' },
            filter: statusIs('cancelled'),
          },
        ],
      },
    ])
})

test("the filter of a Tag's Trigger offers the Workspace's Tags as the tag tested", async () => {
  const { screen } = await renderEditor(
    STORED,
    getSiteTagsListMockHandler({
      items: [{ id: testId(1), name: 'trial', createdAt: NOW }],
      page: 1,
      pageSize: 100,
      totalItems: 1,
      totalPages: 1,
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
  await expect.element(screen.getByRole('combobox', { name: 'Field' })).toHaveValue('tag')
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
          selection: { kind: 'customer', action: 'order.closed' },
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
          entries: [
            {
              kind: 'event',
              selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
              operator: 'atLeast',
              times: 1,
            },
          ],
        },
        steps: [
          {
            id: stepId(22),
            type: 'split',
            conversionWindowDays: 7,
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
    getSiteAutomationsCheckUnknownPathMockHandler({ needed: true }),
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

test('shows no failed enrollments when none has a recorded reason', async () => {
  const { screen } = await renderEditor(
    STORED,
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteEnrollmentsListUrl(':workspaceId', ':automationId'),
      ({ request }) => {
        const params = new URL(request.url).searchParams
        expect(params.get('withFailure')).toBe('true')
        return HttpResponse.json(page([]))
      },
    ),
  )

  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: /Failed enrollments/ }))
    .not.toBeInTheDocument()
})

test('lists the enrollments an HTTP step failed, with the reason and the response', async () => {
  const { screen } = await renderEditor(
    STORED,
    getSiteEnrollmentsListMockHandler(
      page([
        {
          id: testId(9),
          automationId: testId(5),
          contactId: testId(107),
          progressState: 'failed',
          ordinal: 1,
          timeline: [],
          awaited: [],
          http: [],
          failure: { kind: 'http_status', status: 503, excerpt: 'upstream unavailable' },
          createdAt: NOW,
          updatedAt: NOW,
        },
      ]),
    ),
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
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteEnrollmentsListUrl(':workspaceId', ':automationId'),
      ({ request }) => {
        const params = new URL(request.url).searchParams
        const key = `${params.get('page')}|${params.get('search') ?? ''}`
        requests.push(key)
        return HttpResponse.json(answerOf(lists, key))
      },
    ),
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

test('the builder edits the draft and shows it pending above the live version', async () => {
  const { screen } = await renderEditor({
    ...STORED,
    activityState: 'active',
    live: {
      number: 1,
      trigger: {
        kind: 'event',
        selection: { kind: 'system', action: 'email.opened' },
        entryPolicy: 'once',
        cooldownHours: 1,
        enrollmentKey: '',
      },
      exitEvents: [],
      goalEvent: null,
      steps: { id: stepId(1), steps: [] },
    },
    publicationDecision: 'publish',
    draft: {
      number: 2,
      trigger: {
        kind: 'event',
        selection: { kind: 'system', action: 'message.clicked' },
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
    .toHaveValue('message.clicked')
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

  await expect
    .poll(() => bodies)
    .toMatchObject([
      { exitEvents: [{ selection: { kind: 'customer', action: 'order.refunded' } }] },
    ])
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
    getSiteWorkspacesListMockHandler([NO_ADDRESS]),
  )

  await expect.element(screen.getByText(/This workspace has no postal address/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Set the postal address' }))
    .toHaveAttribute('href', '/workspaces/101/settings')
})

test('a canvas without an email step shows no postal address notice', async () => {
  const { screen } = await renderEditor(STORED, getSiteWorkspacesListMockHandler([NO_ADDRESS]))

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
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      () => {
        current = WARNED
        return HttpResponse.json(WARNED)
      },
    ),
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
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      authors: [inAppAuthor('Ada')],
    }),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        published.push(params.automationId)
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

test('Publish tells which topic the automation is in and that it is fixed once it has sent', async () => {
  const promotions = { id: testId(1), name: 'Promotions', archived: false }
  const { screen } = await renderEditor(
    { ...WARNED, topicId: promotions.id },
    getSiteTopicsGetMockHandler(promotions),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
  )
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect
    .element(dialog.getByText(/Topic: Promotions\. It cannot be changed or removed once/))
    .toBeVisible()
})

test('a purchase ending warning points to its settings and appears in Publish review', async () => {
  const warnings = [{ code: 'purchase_ending_missing', setting: 'exitEvents' }] as const
  const automation: SiteAutomationResource = {
    ...draftAutomation([]),
    draft: {
      number: 1,
      trigger: eventTrigger('Cart Updated'),
      exitEvents: [],
      goalEvent: null,
      steps: { id: stepId(1), steps: [] },
      structuralWarnings: [...warnings],
    },
  }
  const { screen } = await renderEditor(
    automation,
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      structuralWarnings: [...warnings],
    }),
  )

  await screen.getByRole('button', { name: 'Review exit and goal events' }).click()
  const panel = panelOf(screen, 'Trigger')
  await expect.element(panel.getByText(/can continue after a purchase/)).toBeVisible()
  await screen.getByRole('button', { name: 'Publish' }).click()
  const review = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect.element(review.getByText(/can continue after a purchase/)).toBeVisible()
  await expect.element(review.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('a repeat Order warning points to the entry settings and appears in Publish review', async () => {
  const warnings = [{ code: 'repeat_order_skipped', setting: 'entryPolicy' }] as const
  const automation: SiteAutomationResource = {
    ...draftAutomation([]),
    draft: {
      number: 1,
      trigger: eventTrigger('Order Completed'),
      exitEvents: [],
      goalEvent: null,
      steps: {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'sms',
            text: 'Order received',
            linkTracking: true,
            integrationId: null,
          },
        ],
      },
      structuralWarnings: [...warnings],
    },
  }
  const { screen } = await renderEditor(
    automation,
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      structuralWarnings: [...warnings],
    }),
  )

  await screen.getByRole('button', { name: 'Review entry settings' }).click()
  const panel = panelOf(screen, 'Trigger')
  await expect.element(panel.getByText(/can skip a later Order/)).toBeVisible()
  await screen.getByRole('button', { name: 'Publish' }).click()
  const review = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect.element(review.getByText('Entry policy')).toBeVisible()
  await expect.element(review.getByText(/can skip a later Order/)).toBeVisible()
  await expect.element(review.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('a send-before-wait warning identifies the send Step in the builder and Publish review', async () => {
  const warnings = [{ code: 'send_before_wait', stepId: stepId(11) }] as const
  const automation: SiteAutomationResource = {
    ...draftAutomation([]),
    draft: {
      number: 1,
      trigger: eventTrigger('Cart Updated'),
      exitEvents: [{ selection: { kind: 'customer', action: 'Order Completed' } }],
      goalEvent: null,
      steps: {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'sms',
            text: 'Still shopping?',
            linkTracking: true,
            integrationId: null,
          },
        ],
      },
      structuralWarnings: [...warnings],
    },
  }
  const { screen } = await renderEditor(
    automation,
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      structuralWarnings: [...warnings],
    }),
  )

  await screen.getByRole('button', { name: 'Review 1. Send SMS' }).click()
  const panel = panelOf(screen, 'Send SMS')
  await expect.element(panel.getByText(/can send before a Wait/)).toBeVisible()
  await screen.getByRole('button', { name: 'Publish' }).click()
  const review = screen.getByRole('dialog', { name: 'Publish this automation?' })
  await expect.element(review.getByText('1. Send SMS')).toBeVisible()
  await expect.element(review.getByText(/can send before a Wait/)).toBeVisible()
  await expect.element(review.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('structural warnings follow the saved definition after an edit', async () => {
  const draft = {
    number: 1,
    trigger: eventTrigger('Cart Updated'),
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
    structuralWarnings: [{ code: 'purchase_ending_missing', setting: 'exitEvents' }],
  } satisfies NonNullable<SiteAutomationResource['draft']>
  const initial = { ...draftAutomation([]), draft }
  const saved: SiteAutomationResource = {
    ...initial,
    revision: initial.revision + 1,
    publicationDecision: 'publish',
    draft: {
      ...draft,
      trigger: eventTrigger('Order Completed'),
      structuralWarnings: [],
    },
  }
  const { screen } = await renderEditor(initial, getSiteAutomationsUpdateMockHandler(saved))

  await screen.getByRole('button', { name: 'Review exit and goal events' }).click()
  const warning = panelOf(screen, 'Trigger').getByText(/can continue after a purchase/)
  await expect.element(warning).toBeVisible()
  await screen.getByRole('combobox', { name: 'Trigger event' }).fill('Order Completed')
  await expect.element(warning).not.toBeInTheDocument()
  await save(screen)
  await expect.element(screen.getByText('Automation updated')).toBeInTheDocument()
  await expect.element(warning).not.toBeInTheDocument()
})

// The builder's Publish names the revision its review was read on, not the one the builder read
// (ADR 0205); a draft changed again while the review is open is refused, and the refusal is said.
test('Publish names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  const { screen } = await renderEditor(
    WARNED,
    getSiteAutomationsReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 7 }),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      recording(bodies, revisionChanged),
    ),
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
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(409, {
          fields: {},
          form: 'a send step sends from an unverified from: Mailpit sends from hello@example.com',
          code: 'unverified_from',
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
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsReviewUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(409, {
          fields: {},
          form: 'a send step sends from an unverified from: Mailpit sends from hello@example.com',
          code: 'unverified_from',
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
  await field.fill('message.clicked')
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
  await expect
    .poll(() => bodies)
    .toMatchObject([{ trigger: { selection: { kind: 'system', action: 'email.opened' } } }])
})

test.each([
  {
    editor: 'exit',
    sent: { exitEvents: [{ selection: { kind: 'system', action: 'email.opened' } }] },
  },
  {
    editor: 'goal',
    sent: { goalEvent: { selection: { kind: 'system', action: 'email.opened' } } },
  },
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
    getSiteEventsActionsMockHandler(eventActions(['message.sent', 'order.completed'])),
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
  expect(options).not.toContain('Message acceptedmessage.sent')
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
