import { expect, test } from 'vitest'

import {
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteEventsList,
  handleSiteRulesGet,
  handleSiteRulesUpdate,
} from '../../generated/site/msw.gen.ts'
import type { SiteRuleResource } from '../../generated/site/types.gen.ts'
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
    handleSiteEventsActions({
      body: eventActions(['signed_up']),
    }),
    handleSiteCustomFieldsList({ body: page([]) }),
    handleSiteEventsList({ body: page([]) }),
    handleSiteRulesGet({ body: STORED }),
    handleSiteRulesUpdate(recording(bodies, STORED)),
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
