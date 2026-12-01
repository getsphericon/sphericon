import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { siteRulesGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteAutomationsList,
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteEventsList,
  handleSiteRulesDryRun,
  handleSiteRulesCreate,
  handleSiteRulesGet,
  handleSiteRulesPublish,
  handleSiteRulesReview,
  handleSiteRulesRevert,
  handleSiteRulesUpdate,
} from '../../generated/site/msw.gen.ts'
import type {
  SiteAutomationResource,
  RuleCondition,
  SiteRuleResource,
} from '../../generated/site/types.gen.ts'
import { zUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesCreateRoute } from '../../routes/workspaces/$workspaceId/rules/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  eventActions,
  inAppAuthor,
  NO_DRAFT_REVIEW,
  page,
  stepId,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { RuleCreatePage, RuleEditPage } from './resource.tsx'

const REFRESH_RULE = 'Refresh rule'

const CONDITION: RuleCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: '@x' },
    },
  ],
}

const STORED: SiteRuleResource = {
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Tag signups',
  status: 'inactive',
  live: null,
  draft: {
    number: 1,
    triggerEvents: ['signed_up'],
    condition: CONDITION,
    actions: [{ type: 'apply_tag', tag: 'new' }],
  },
  revision: 1,
  ...TIMESTAMPS,
}

// Published as version 1, with a draft above it that applies another Tag.
const EDITED: SiteRuleResource = {
  ...STORED,
  status: 'active',
  live: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up'],
    actions: [{ type: 'apply_tag', tag: 'live' }],
  },
  draft: {
    number: 2,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up'],
    actions: [{ type: 'apply_tag', tag: 'drafted' }],
  },
}

const CREATE_ROUTE = routeMount(rulesCreateRoute, { workspaceId: 'TestWs01' })
const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: 'TestWs01', ruleId: testId(7) })

// Everything the rule form reads besides the rule itself: the known events (trigger picker and
// condition builder) and the custom fields (condition builder).
function serveCatalogue() {
  worker.use(
    handleSiteEventsActions({
      body: eventActions(['signed_up', 'purchased']),
    }),
    handleSiteCustomFieldsList({ body: page([], 0) }),
    handleSiteEventsList({ body: page([], 0) }),
  )
}

function RefetchRule() {
  const query = useQuery(siteRulesGetOptions({ path: { workspaceId: 'TestWs01', id: testId(7) } }))
  return (
    <>
      <button
        type="button"
        onClick={() => {
          void query.refetch()
        }}
      >
        {REFRESH_RULE}
      </button>
      <output>{query.data?.name}</output>
    </>
  )
}

test('creating a rule sends its name, trigger events, empty condition and actions, then opens the editor', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(handleSiteRulesCreate(recording(bodies, { ...STORED, id: testId(42) }, 201)))

  const { screen, router } = await renderWithRouter(<RuleCreatePage />, CREATE_ROUTE)

  await screen.getByLabelText('Name', { exact: false }).fill('Tag signups')
  await screen.getByRole('combobox', { name: 'Trigger events' }).fill('signed_up')
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('button', { name: 'Add action' }).click()
  await screen.getByLabelText('Tag').fill('new')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Tag signups',
        triggerEvents: ['signed_up'],
        condition: EMPTY_CONDITION,
        actions: [{ type: 'apply_tag', tag: 'new' }],
      },
    ])
  await expect.element(screen.getByText('Rule created')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(rulesEditRoute, { workspaceId: 'TestWs01', ruleId: testId(42) }).initialPath)
})

test('a rule without trigger events is rejected before anything is sent', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(handleSiteRulesCreate(recording(bodies, STORED, 201)))

  const { screen } = await renderWithRouter(<RuleCreatePage />, CREATE_ROUTE)

  await screen.getByLabelText('Name', { exact: false }).fill('No trigger')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])
})

test('editing shows the stored rule and saves a change, a removed action included', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({ body: STORED }),
    handleSiteRulesUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({
        ...STORED,
        name: 'Renamed',
        draft: { number: 1, triggerEvents: ['signed_up'], condition: CONDITION, actions: [] },
      })
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')

  await screen.getByLabelText('Name', { exact: false }).fill('Renamed')
  await screen.getByRole('button', { name: 'Remove action' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        name: 'Renamed',
        triggerEvents: ['signed_up'],
        condition: CONDITION,
        actions: [],
      },
    ])
  await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// The editor's Publish asks first too, with the same review as the Rule's page.
test('Publish from the editor confirms with the draft review', async () => {
  const published: string[] = []
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({ body: STORED }),
    handleSiteRulesReview({ body: { ...NO_DRAFT_REVIEW, authors: [inAppAuthor('Ada Lovelace')] } }),
    handleSiteRulesPublish(({ params }) => {
      published.push(params.id)
      return HttpResponse.json({ ...STORED, status: 'active', live: STORED.draft, draft: null })
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect
    .element(
      screen
        .getByRole('dialog', { name: 'Publish this rule?' })
        .getByRole('list', { name: 'Authors' })
        .getByText('Ada Lovelace in the app'),
    )
    .toBeVisible()
  await expectAccessible()
  expect(published).toEqual([])
  await confirmPublish(screen, 'Publish this rule?')

  await expect.poll(() => published).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
})

const automation = (id: string, name: string): SiteAutomationResource => ({
  archivedAt: null,
  id,
  name,
  status: 'active',
  live: {
    number: 1,
    trigger: { kind: 'event', action: 'signed_up', entryPolicy: 'once', cooldown: 3600 },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
  draft: null,
  revision: 1,
  ...TIMESTAMPS,
})

test('an enroll action picks one of the automations and saves it', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteAutomationsList({
      body: page([automation(testId(5), 'Welcome flow'), automation(testId(6), 'Nurture flow')], 2),
    }),
    handleSiteRulesGet({
      body: {
        ...STORED,
        draft: {
          number: 1,
          triggerEvents: ['signed_up'],
          condition: CONDITION,
          actions: [{ type: 'enroll_automation', automationId: testId(5) }],
        },
      },
    }),
    handleSiteRulesUpdate(recording(bodies, STORED)),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('combobox', { name: 'Automation' }))
    .toHaveValue('Welcome flow')
  await screen.getByRole('combobox', { name: 'Automation' }).click()
  await screen.getByRole('option', { name: 'Nurture flow' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        name: 'Tag signups',
        triggerEvents: ['signed_up'],
        condition: CONDITION,
        actions: [{ type: 'enroll_automation', automationId: testId(6) }],
      },
    ])
})

test('trying the rule on a recorded event shows whether it would fire and which actions would run', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({ body: STORED }),
    handleSiteEventsList({
      body: page(
        [
          {
            id: testId(55),
            subjectId: 's',
            email: null,
            properties: null,
            contactId: null,
            emailSubject: null,
            tag: null,
            customField: null,
            automation: null,
            broadcast: null,
            action: 'signed_up',
            occurredAt: '2026-01-02T00:00:00Z',
            createdAt: '2026-01-02T00:00:00Z',
          },
        ],
        1,
      ),
    }),
    handleSiteRulesDryRun(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({
        outcome: 'would_fire',
        actions: [{ type: 'apply_tag', summary: 'Apply tag "new"' }],
      })
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect.poll(() => bodies).toEqual([{ eventId: testId(55) }])
  await expect.element(screen.getByText('Would fire. These actions would run:')).toBeInTheDocument()
  await expect.element(screen.getByText('Apply tag "new"')).toBeInTheDocument()
})

test('the editor edits the draft of a live rule, and Publish waits for unsaved changes', async () => {
  serveCatalogue()
  worker.use(handleSiteRulesGet({ body: EDITED }))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Tag')).toHaveValue('drafted')
  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await screen.getByLabelText('Tag').fill('edited')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
})

test('after a revert the editor shows the live version', async () => {
  const reverted: string[] = []
  const afterRevert = { ...EDITED, draft: null }
  serveCatalogue()
  worker.use(
    handleSiteRulesGet(() => HttpResponse.json(reverted.length > 0 ? afterRevert : EDITED)),
    handleSiteRulesRevert(({ params }) => {
      reverted.push(params.id)
      return HttpResponse.json(afterRevert)
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('drafted')
  await screen.getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([testId(7)])
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('live')
})

test('a background refetch preserves unfinished structured edits and their dirty state', async () => {
  let latest = STORED
  serveCatalogue()
  worker.use(handleSiteRulesGet(() => HttpResponse.json(latest)))

  const { screen } = await renderWithRouter(
    <>
      <RefetchRule />
      <RuleEditPage />
    </>,
    EDIT_ROUTE,
  )
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByLabelText('Tag').fill('unfinished')
  latest = { ...STORED, name: 'Refetched name' }
  await screen.getByRole('button', { name: REFRESH_RULE }).click()

  await expect.element(screen.getByText('Refetched name')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('unfinished')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
})

// A server whose first write waits at the gate until released; it then holds what it was sent as
// the draft above the live version, which a refetch reads.
function gatedRuleServer(initial: SiteRuleResource) {
  const gate = requestGate()
  let server = initial
  worker.use(
    handleSiteRulesGet(() => HttpResponse.json(server)),
    handleSiteRulesUpdate(async ({ request }) => {
      const { name, ...definition } = zUpdateRuleInput.parse(await request.json())
      await gate.hold()
      server = {
        ...server,
        name: name ?? server.name,
        draft: {
          number: server.draft?.number ?? (server.live?.number ?? 0) + 1,
          condition: definition.condition ?? EMPTY_CONDITION,
          triggerEvents: definition.triggerEvents ?? [],
          actions: definition.actions ?? [],
        },
      }
      return HttpResponse.json(server)
    }),
  )
  return gate
}

test.each([
  ['a live rule without a draft', { ...EDITED, draft: null }, 'live'],
  ['a rule with a draft', EDITED, 'drafted'],
])(
  'on %s, an edit made while Save is pending stays, unsaved, after the acknowledgement',
  async (_case, rule, tag) => {
    serveCatalogue()
    const gate = gatedRuleServer(rule)

    const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
    await expect.element(screen.getByLabelText('Tag')).toHaveValue(tag)
    await screen.getByLabelText('Tag').fill('saved')
    await screen.getByRole('button', { name: 'Save' }).click()
    await gate.received
    await screen.getByLabelText('Name', { exact: false }).fill('Renamed meanwhile')
    gate.release()

    await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
    await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
    await expect
      .element(screen.getByLabelText('Name', { exact: false }))
      .toHaveValue('Renamed meanwhile')
    await expect.element(screen.getByLabelText('Tag')).toHaveValue('saved')
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  },
)

test('Publish and Revert wait while Save is pending', async () => {
  serveCatalogue()
  const gate = gatedRuleServer(EDITED)

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  gate.release()
  await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('Revert clears the field errors of the content it replaces', async () => {
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({ body: EDITED }),
    handleSiteRulesRevert(() => HttpResponse.json({ ...EDITED, draft: null })),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('')
  await screen.getByLabelText('Tag').click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Revert' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Revert without saving?' })).toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Revert without saving?' })
    .getByRole('button', { name: 'Revert' })
    .click()

  await expect.element(screen.getByLabelText('Tag')).toHaveValue('live')
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
})

test('Revert over unsaved edits asks first, and keeps them when the person stays', async () => {
  const reverted: string[] = []
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({ body: EDITED }),
    handleSiteRulesRevert(({ params }) => {
      reverted.push(params.id)
      return HttpResponse.json({ ...EDITED, draft: null })
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Tag').fill('edited')
  await screen.getByRole('button', { name: 'Revert' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Revert without saving?' })
  await expect.element(dialog.getByText('Your changes are not saved.')).toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Keep editing' }).click()

  await expect.element(screen.getByLabelText('Tag')).toHaveValue('edited')
  expect(reverted).toEqual([])

  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen
    .getByRole('dialog', { name: 'Revert without saving?' })
    .getByRole('button', { name: 'Revert' })
    .click()
  await expect.poll(() => reverted).toEqual([testId(7)])
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('live')
})

// Every kind of leaf a Rule's Condition admits besides a Segment's own, as the server stores it.
const WITH_PROPERTY: RuleCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'url',
      test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
    },
    {
      kind: 'group',
      combinator: 'or',
      entries: [
        {
          kind: 'property',
          of: { kind: 'trigger' },
          key: 'order.total',
          test: { kind: 'number', operator: 'gt', value: 100 },
        },
        { kind: 'tag', name: 'vip', operator: 'doesNotHave' },
        {
          kind: 'attribute',
          attribute: 'email',
          test: { kind: 'text', operator: 'contains', value: '@x' },
        },
        { kind: 'event', action: 'purchased', operator: 'atMost', times: 0 },
      ],
    },
  ],
}

test("a Rule's Condition edited in the builder is saved in the typed shape it was read in", async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({
      body: {
        ...STORED,
        draft: { number: 1, triggerEvents: ['signed_up'], condition: WITH_PROPERTY, actions: [] },
      },
    }),
    handleSiteRulesUpdate(recording(bodies, STORED)),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const key = screen.getByLabelText('Event property name').first()
  await expect.element(key).toHaveValue('url')
  await key.fill('path')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        name: 'Tag signups',
        triggerEvents: ['signed_up'],
        condition: {
          ...WITH_PROPERTY,
          entries: [
            {
              kind: 'property',
              of: { kind: 'trigger' },
              key: 'path',
              test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
            },
            WITH_PROPERTY.entries[1],
          ],
        },
        actions: [],
      },
    ])
})

// A property's key cleared in the builder leaves a Condition the Rule cannot hold yet: Save refuses
// it, and saves once the key is typed again.
test("a Rule's Condition with a property's key cleared is refused, then saves once it is typed", async () => {
  const bodies: unknown[] = []
  const keyed: RuleCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'url',
        test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
      },
    ],
  }
  serveCatalogue()
  worker.use(
    handleSiteRulesGet({
      body: {
        ...STORED,
        draft: { number: 1, triggerEvents: ['signed_up'], condition: keyed, actions: [] },
      },
    }),
    handleSiteRulesUpdate(recording(bodies, STORED)),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const key = screen.getByLabelText('Event property name')
  await expect.element(key).toHaveValue('url')
  await key.fill('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])

  await key.fill('path')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        name: 'Tag signups',
        triggerEvents: ['signed_up'],
        condition: {
          kind: 'group',
          combinator: 'and',
          entries: [
            {
              kind: 'property',
              of: { kind: 'trigger' },
              key: 'path',
              test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
            },
          ],
        },
        actions: [],
      },
    ])
})

// The Condition builder's caveat on a test of an open (ADR 0189).
const WEAK_OPEN_WARNING =
  'Email opens are a weak signal because mail apps can open messages automatically or block tracking images. Clicks are a stronger signal.'

test.each([
  ['email.opened', [WEAK_OPEN_WARNING]],
  ['email.clicked', []],
] as const)('saving a Rule that counts %s explains weak opens', async (action, warnings) => {
  const condition: RuleCondition = {
    ...EMPTY_CONDITION,
    entries: [{ kind: 'event', action, operator: 'atLeast', times: 1 }],
  }
  const stored = {
    ...STORED,
    draft: { number: 1, triggerEvents: ['signed_up'], condition, actions: [] },
  }
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteEventsActions({ body: eventActions([action, 'signed_up']) }),
    handleSiteRulesGet({ body: stored }),
    handleSiteRulesUpdate(recording(bodies, stored)),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Engaged')
  const warning = screen.getByText(/clicks are a stronger signal/i)
  await expect.poll(() => warning.elements().map((el) => el.textContent)).toEqual(warnings)
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toMatchObject([{ name: 'Engaged', condition }])
})
