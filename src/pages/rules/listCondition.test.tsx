import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  RuleCondition as zRuleCondition,
  RuleTriggerEvent as zRuleTriggerEvent,
  SiteUpdateRuleInput as zSiteUpdateRuleInput,
} from '../../generated/site-orval/forms.ts'
import type {
  RuleCondition,
  SiteRuleResource,
  SiteCreateRuleInput,
  SiteUpdateRuleInput,
} from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteRulesCreateUrl,
  getSiteRulesGetUrl,
  getSiteRulesUpdateUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesCreateRoute } from '../../routes/workspaces/$workspaceId/rules/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  eventActions,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { RuleCreatePage, RuleEditPage } from './resource.tsx'

const CREATE_ROUTE = routeMount(rulesCreateRoute, { workspaceId: '101' })
const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

function savedRule(body: unknown): SiteRuleResource {
  const { name, condition, triggerEvents, actions } = zSiteUpdateRuleInput.parse(body)
  return ruleRead({
    id: testId(7),
    name,
    activityState: 'inactive',
    activatedAt: null,
    discardedAt: null,
    live: null,
    draft: {
      number: 1,
      condition: zRuleCondition.parse(condition),
      triggerEvents: zRuleTriggerEvent.array().parse(triggerEvents),
      actions: actions.map((action) => ruleAction(action)),
    },
    revision: 1,
    ...TIMESTAMPS,
  })
}

async function addList(screen: Screen, row: string, key: string) {
  await screen.getByRole('button', { name: 'Add rule' }).click()
  const rule = screen.getByRole('group', { name: row, exact: true })
  await rule.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await rule.getByLabelText('Event property name').fill(key)
  await rule.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'has an element matching' }).click()
  await rule.getByRole('button', { name: 'Edit element filter' }).click()
  return screen.getByRole('dialog')
}

test('creating and reopening a rule preserves the triggering event and each list filter', async () => {
  let stored: SiteRuleResource
  const saved: RuleCondition[] = []
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchased'])),
    getSiteEventsListMockHandler(page([])),
    getSiteCustomFieldsListMockHandler(page([])),
    http.post<{ workspaceId: string }, SiteCreateRuleInput>(
      getSiteRulesCreateUrl(':workspaceId'),
      async ({ request }) => {
        stored = savedRule(await request.json())
        saved.push(stored.condition)
        return HttpResponse.json(stored, { status: 201 })
      },
    ),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        stored = savedRule(await request.json())
        saved.push(stored.condition)
        return HttpResponse.json(stored)
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<RuleCreatePage />, {
    ...CREATE_ROUTE,
    destinations: [{ route: rulesEditRoute, ui: <RuleEditPage /> }],
  })
  await screen.getByLabelText('Name', { exact: false }).fill('Outdoor purchases')
  await screen.getByRole('combobox', { name: 'Trigger events' }).fill('purchased')
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('button', { name: 'Add action' }).click()
  await screen.getByLabelText('Tag').fill('outdoors')

  const products = await addList(screen, 'Rule 1', 'products')
  await expectAccessible()
  await products.getByRole('button', { name: 'Add rule' }).click()
  await products.getByLabelText('Element property name').fill('sku')
  await products.getByRole('textbox', { name: 'Value' }).fill('Y')
  await products.getByRole('button', { name: 'Add rule' }).click()
  await products.getByLabelText('Element property name').last().fill('status')
  await products.getByRole('textbox', { name: 'Value' }).last().fill('in stock')
  await products.getByRole('button', { name: 'Done' }).click()

  const categories = await addList(screen, 'Rule 2', 'categories')
  await categories.getByRole('button', { name: 'Add rule' }).click()
  await categories.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Element value' }).click()
  await categories.getByRole('textbox', { name: 'Value' }).fill('outdoors')
  await categories.getByRole('button', { name: 'Done' }).click()

  const productCondition = {
    kind: 'property',
    of: { kind: 'trigger' },
    key: 'products',
    test: {
      kind: 'list',
      filter: {
        kind: 'group',
        combinator: 'and',
        entries: [
          { kind: 'property', key: 'sku', test: { kind: 'text', operator: 'eq', value: 'Y' } },
          {
            kind: 'property',
            key: 'status',
            test: { kind: 'text', operator: 'eq', value: 'in stock' },
          },
        ],
      },
    },
  } as const
  const condition = (category: string) => ({
    kind: 'group',
    combinator: 'and',
    entries: [
      productCondition,
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'categories',
        test: {
          kind: 'list',
          filter: {
            kind: 'group',
            combinator: 'and',
            entries: [
              { kind: 'property', test: { kind: 'text', operator: 'eq', value: category } },
            ],
          },
        },
      },
    ],
  })

  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Rule created')).toBeInTheDocument()
  await expect.poll(() => saved).toEqual([condition('outdoors')])

  await expect.poll(() => router.state.location.pathname).toBe(EDIT_ROUTE.initialPath)
  const reopenedCategories = screen.getByRole('group', { name: 'Rule 2', exact: true })
  await expect
    .element(reopenedCategories.getByLabelText('Event property name'))
    .toHaveValue('categories')
  await reopenedCategories
    .getByRole('button', { name: 'Element filter (1 test)', exact: true })
    .click()
  await expect.element(categories.getByRole('textbox', { name: 'Value' })).toHaveValue('outdoors')
  await categories.getByRole('textbox', { name: 'Value' }).fill('camping')
  await categories.getByRole('button', { name: 'Done' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
  await expect.poll(() => saved).toEqual([condition('outdoors'), condition('camping')])
})
