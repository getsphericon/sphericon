import { expect, test } from 'vitest'

import {
  handleSiteAutomationsList,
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

const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

const DRAFT = {
  number: 1,
  condition: EMPTY_CONDITION,
  triggerEvents: ['marketing_turned_off'],
  actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
}

const STORED: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Honor opt-outs',
  activityState: 'inactive',
  live: null,
  draft: DRAFT,
  revision: 1,
  ...TIMESTAMPS,
})

function serve(rule: SiteRuleResource) {
  worker.use(
    handleSiteEventsActions({ body: eventActions(['marketing_turned_off']) }),
    handleSiteEventsList({ body: page([]) }),
    handleSiteAutomationsList({ body: page([]) }),
    handleSiteCustomFieldsList({ body: page([]) }),
    handleSiteRulesGet({ body: rule }),
  )
}

async function switchToRecordOptOut(
  screen: Awaited<ReturnType<typeof renderWithRouter>>['screen'],
) {
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Record opt-out' }).click()
}

test('a record opt-out action leaves everything on email and saves the channel and the source', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(handleSiteRulesUpdate(recording(bodies, STORED)))
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToRecordOptOut(screen)
  await screen.getByRole('combobox', { name: 'Leaves' }).click()
  await screen.getByRole('option', { name: 'All broadcasts' }).click()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [
          { type: 'record_opt_out', optOutChannel: 'email', optOutSourceKind: 'broadcasts' },
        ],
      },
    ])
})

test('a record opt-out action on SMS takes everything only', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(handleSiteRulesUpdate(recording(bodies, STORED)))
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToRecordOptOut(screen)
  await screen.getByRole('combobox', { name: 'Leaves' }).click()
  await screen.getByRole('option', { name: 'All broadcasts' }).click()
  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name: 'SMS' }).click()
  await screen.getByRole('combobox', { name: 'Leaves' }).click()
  await expect
    .element(screen.getByRole('option', { name: 'All broadcasts' }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Everything' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [{ type: 'record_opt_out', optOutChannel: 'sms', optOutSourceKind: 'everything' }],
      },
    ])
})
