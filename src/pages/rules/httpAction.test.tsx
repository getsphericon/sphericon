import { http } from 'msw'
import { expect, test } from 'vitest'

import type { SiteRuleResource, SiteUpdateRuleInput } from '../../generated/site-orval/models.ts'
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
import { worker } from '../../test/worker.ts'
import { RuleEditPage } from './resource.tsx'

// The server masks an http Action: its URL, its header values and its secret read blank, and it
// says whether a secret is stored.
const STORED: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Call Slack',
  activityState: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [
      ruleAction({
        type: 'http',
        id: '01J00000000000000000000001',
        body: '{"text":"hi"}',
        headers: [{ name: 'Authorization', value: '' }],
        hasSecret: true,
      }),
    ],
  },
  revision: 1,
  ...TIMESTAMPS,
})

const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

// The blank URL, header value and secret are sent as read: the server keeps the stored ones.
test('editing an http action sends it with its id, and its URL, header value and secret blank', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up'])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsListMockHandler(page([])),
    getSiteRulesGetMockHandler(STORED),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Request body')).toHaveValue('{"text":"hi"}')
  await expectAccessible()
  await expect.element(screen.getByLabelText('URL', { exact: true })).toHaveValue('')
  await expect
    .element(screen.getByLabelText('URL', { exact: true }))
    .toHaveAccessibleDescription('Stored. Leave empty to keep it.')
  await screen.getByLabelText('Request body').fill('{"text":"edited"}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...STORED, actions: [{ ...STORED.actions[0], body: '{"text":"edited"}' }] }])
})
