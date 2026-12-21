import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteCustomFieldResource,
  SiteRuleResource,
  SiteUpdateRuleInput,
} from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteRulesGetMockHandler } from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import { getSiteRulesUpdateUrl } from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  eventActions,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RuleEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

const DRAFT: NonNullable<SiteRuleResource['draft']> = {
  number: 1,
  condition: EMPTY_CONDITION,
  triggerEvents: [{ selection: { kind: 'customer', action: 'plan_chosen' } }],
  actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
}

const STORED: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Set the plan',
  activityState: 'inactive',
  live: null,
  draft: DRAFT,
  revision: 1,
  ...TIMESTAMPS,
})

// A Custom field of the catalogue, of the type given.
function customField(
  id: number,
  field: Pick<SiteCustomFieldResource, 'key' | 'name' | 'type'>,
): SiteCustomFieldResource {
  return {
    id: testId(id),
    ...field,
    conditionTests: { text: [], number: [], moment: [], withinLast: false, presence: [] },
    revision: 1,
    ...TIMESTAMPS,
  }
}

function serve(rule: SiteRuleResource) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['plan_chosen'])),
    getSiteCustomFieldsListMockHandler(
      page([
        customField(1, { key: 'plan', name: 'Plan', type: 'string' }),
        customField(2, { key: 'courses_completed', name: 'Courses completed', type: 'number' }),
        customField(3, { key: 'is_trial', name: 'On trial', type: 'bool' }),
      ]),
    ),
    getSiteEventsListMockHandler(page([])),
    getSiteRulesGetMockHandler(rule),
  )
}

// The editor offers Set field beside the other Actions and shows its own inputs: the Custom field
// of the catalogue, what it writes, and the input of that kind.
async function switchToSetField(screen: Awaited<ReturnType<typeof renderWithRouter>>['screen']) {
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Set field' }).click()
}

test('a set field action writes a literal fit for the type of its Custom field and saves it', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToSetField(screen)
  await screen.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Courses completed' }).click()
  await expectAccessible()
  await screen.getByRole('textbox', { name: 'Value' }).fill('3')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [
          { type: 'set_field', field: 'courses_completed', valueKind: 'literal', literal: 3 },
        ],
      },
    ])
})

test('a set field action on a boolean field offers yes and no', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToSetField(screen)
  await screen.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'On trial' }).click()
  await screen.getByRole('combobox', { name: 'Value' }).click()
  await screen.getByRole('option', { name: 'No' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ actions: [{ type: 'set_field', field: 'is_trial', literal: false }] }])
})

test('a set field action clears its field', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToSetField(screen)
  await screen.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await screen.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'Clear the field' }).click()
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ actions: [{ type: 'set_field', field: 'plan', valueKind: 'clear' }] }])
})

test('a set field action copies a property of the event the rule fired on', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToSetField(screen)
  await screen.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await screen.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'A property of the event' }).click()
  await screen.getByRole('textbox', { name: 'Event property' }).fill('plan')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [{ type: 'set_field', field: 'plan', valueKind: 'property', propertyKey: 'plan' }],
      },
    ])
})

test('a literal its Custom field does not read is refused under the Custom field', async () => {
  const set = ruleAction({ type: 'set_field', field: 'courses_completed', literal: '42' })
  serve(ruleRead({ ...STORED, draft: { ...DRAFT, actions: [set] } }))
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      () =>
        siteRefusal(400, {
          fields: { 'actions[0].field': 'action 1: the number field does not read this value' },
        }),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Custom field' }))
    .toHaveAccessibleDescription(/does not read this value/)
})
