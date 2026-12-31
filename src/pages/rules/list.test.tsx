import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import type { SiteRuleResource } from '../../generated/site-orval/models.ts'
import { getSiteRulesListUrl } from '../../generated/site-orval/site-rules/site-rules.ts'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { requestTarget } from '../../test/recording.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'

const WELCOME: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(1),
  name: 'Tag signups',
  activityState: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [
      { selection: { kind: 'customer', action: 'signed_up' } },
      { selection: { kind: 'customer', action: 'trial_started' } },
    ],
    actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
  },
  revision: 1,
  ...TIMESTAMPS,
})
const LIVE: SiteRuleResource = ruleRead({
  ...WELCOME,
  id: testId(2),
  name: 'Untag churned',
  activityState: 'active',
  live: WELCOME.draft,
  draft: null,
})

// The whole app, as a person opens the list: the route's loader and the page read one list (the
// search of the URL), so the page finds it in the cache and asks for nothing more.
test('opening the list at a page asks for that page once', async () => {
  const requests: string[] = []
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), ({ request }) => {
      requests.push(requestTarget(request))
      return HttpResponse.json({ ...page([WELCOME], 11), page: 2, pageSize: 10, totalPages: 2 })
    }),
  )

  await renderApp('/workspaces/101/rules?page=2')

  await expect.element(browserPage.getByRole('row', { name: /Tag signups/ })).toBeVisible()
  await idle()
  await expectAccessible()
  expect(requests).toEqual(['GET /ui/workspaces/101/rules?page=2&pageSize=10&sort=updatedAt'])
})

test('the next page keeps the rows on screen until its list is in', async () => {
  const gate = requestGate()
  // The list of each page, answered once it is ready: the second is held until the test lets it go.
  const pages = new Map<string | null, { list: object; ready: () => unknown }>([
    [
      '1',
      {
        list: { ...page([WELCOME], 11), pageSize: 10, totalPages: 2 },
        ready: () => undefined,
      },
    ],
    [
      '2',
      { list: { ...page([LIVE], 11), page: 2, pageSize: 10, totalPages: 2 }, ready: gate.hold },
    ],
  ])
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), async ({ request }) => {
      const { list, ready } = answerOf(pages, new URL(request.url).searchParams.get('page'))
      await ready()
      return HttpResponse.json(list)
    }),
  )
  await renderApp('/workspaces/101/rules')
  const first = browserPage.getByRole('row', { name: /Tag signups/ })
  await expect.element(first).toBeVisible()

  await browserPage.getByRole('button', { name: 'Next page' }).click()
  await gate.received
  try {
    await expect.element(first).toBeVisible()
  } finally {
    gate.release()
  }

  await expect.element(browserPage.getByRole('row', { name: /Untag churned/ })).toBeVisible()
  await expect.element(first).not.toBeInTheDocument()
})
