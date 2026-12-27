import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteRuleResource, SiteUpdateRuleInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsListUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteRulesGetMockHandler } from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import { getSiteRulesUpdateUrl } from '../../generated/site-orval/site-rules/site-rules.ts'
import { getSiteTopicsGetMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  eventActions,
  page,
  liveAutomation,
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
  triggerEvents: [{ selection: { kind: 'customer', action: 'marketing_turned_off' } }],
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
    getSiteEventsActionsMockHandler(eventActions(['marketing_turned_off'])),
    getSiteEventsListMockHandler(page([])),
    getSiteAutomationsListMockHandler(page([])),
    getSiteCustomFieldsListMockHandler(page([])),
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

async function switchToRecordOptOut(screen: Screen) {
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Record opt-out' }).click()
}

test('a record opt-out action leaves everything on email and saves the channel and the source', async () => {
  serve(STORED)
  const bodies = recordSaves()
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
  serve(STORED)
  const bodies = recordSaves()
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

test('a record opt-out action on WhatsApp takes everything only', async () => {
  serve(STORED)
  const bodies = recordSaves()
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await switchToRecordOptOut(screen)
  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name: 'WhatsApp' }).click()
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
        actions: [
          { type: 'record_opt_out', optOutChannel: 'whatsapp', optOutSourceKind: 'everything' },
        ],
      },
    ])
})

// The lists serve the kept rows, and with `archived=true` the archived ones, as the API does.
function serveLists(kept: object[], archived: object[]) {
  const answer = ({ request }: { request: Request }) =>
    HttpResponse.json(
      page(new URL(request.url).searchParams.get('archived') === 'true' ? archived : kept),
    )
  worker.use(http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), answer))
}

test('a saved record opt-out of an archived Topic shows its name', async () => {
  serve(
    ruleRead({
      ...STORED,
      draft: {
        ...DRAFT,
        actions: [
          ruleAction({
            type: 'record_opt_out',
            optOutSourceKind: 'topic',
            optOutTopicId: testId(31),
          }),
        ],
      },
    }),
  )
  worker.use(
    getSiteTopicsGetMockHandler({
      id: testId(31),
      name: 'Old promotions',
      archived: true,
    }),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('combobox', { name: 'Topic' }))
    .toHaveValue('Old promotions (archived)')
})

test('a saved record opt-out of an archived Automation shows its name', async () => {
  serve(
    ruleRead({
      ...STORED,
      draft: {
        ...DRAFT,
        actions: [
          ruleAction({
            type: 'record_opt_out',
            optOutSourceKind: 'automation',
            optOutAutomationId: testId(9),
          }),
        ],
      },
    }),
  )
  serveLists(
    [],
    [liveAutomation({ id: testId(9), name: 'Old flow', archivedAt: TIMESTAMPS.createdAt })],
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('combobox', { name: 'Automation' }))
    .toHaveValue('Old flow (archived)')
})
