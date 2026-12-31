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
  NO_CONDITION_TESTS,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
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
    conditionTests: NO_CONDITION_TESTS,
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

// Keeps the body of every Save, in order, and answers each with the stored Rule.
function recordSaves() {
  const bodies: unknown[] = []
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  return bodies
}

// The editor offers Set field beside the other Actions and shows its own inputs: the Custom field
// of the catalogue, what it writes, and the input of that kind.
async function switchToSetField(screen: Screen) {
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Set field' }).click()
}

test('a set field action writes a literal fit for the type of its Custom field and saves it', async () => {
  serve(STORED)
  const bodies = recordSaves()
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
