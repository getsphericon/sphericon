import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AuditEntryResource,
  SiteAuditRetentionInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAuditGetRetentionMockHandler,
  getSiteAuditFacetsMockHandler,
  getSiteAuditListMockHandler,
} from '../../generated/site-orval/site-audit/site-audit.msw.ts'
import {
  getSiteAuditListUrl,
  getSiteAuditExportUrl,
  getSiteAuditSetRetentionUrl,
  getSiteAuditGetRetentionUrl,
} from '../../generated/site-orval/site-audit/site-audit.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import type { AuditFilter } from '../../utils/auditFilter.ts'
import { AuditLogSection } from './AuditLogSection.tsx'

const WORKSPACE_ID = '101'

function entry(over: Partial<AuditEntryResource> = {}): AuditEntryResource {
  return {
    id: testId(2),
    occurredAt: '2026-01-02T03:04:05Z',
    actor: { kind: 'user', id: testId(1), name: 'John' },
    action: 'membership.update',
    target: { type: 'membership', id: testId(3), name: 'Mary' },
    diff: { role: { from: 'member', to: 'admin' } },
    requestId: null,
    ip: null,
    userAgent: null,
    credential: null,
    ...over,
  }
}

// With audit:configure the section reads the retention window; tests that care override it.
beforeEach(() => {
  worker.use(
    getSiteAuditGetRetentionMockHandler({ retentionDays: 90, revision: 1 }),
    getSiteAuditFacetsMockHandler({
      actors: [
        { name: null, kind: 'api_token', id: testId(77) },
        { kind: 'user', id: testId(2), name: 'Jane' },
      ],
      actions: ['integration.update', 'membership.update'],
      targetTypes: ['integration', 'membership'],
    }),
  )
})

test('lists who changed what, with the change', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Action' })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('John', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: "Changed a member's role" }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('membership Mary')).toBeInTheDocument()
})

test('names the credential an agent or a script acted with beside its User', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        entry({
          id: testId(4),
          actor: { kind: 'user', id: testId(1), name: 'Mel' },
          credential: {
            kind: 'agent_connection',
            tokenId: testId(9),
            tokenName: 'Example Agent',
            clientName: 'Example Agent',
            clientHost: 'agent.example',
          },
        }),
        entry({
          id: testId(5),
          actor: { kind: 'user', id: testId(1), name: 'Mel' },
          credential: {
            kind: 'agent_connection',
            tokenId: testId(8),
            tokenName: null,
            clientName: 'Fixture Connector',
            clientHost: null,
          },
        }),
        entry({
          id: testId(6),
          actor: { kind: 'user', id: testId(1), name: 'Mel' },
          credential: {
            kind: 'personal_token',
            tokenId: testId(7),
            tokenName: 'import script',
            clientName: null,
            clientHost: null,
          },
        }),
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect
    .element(screen.getByText('via Example Agent (agent.example)', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('via Fixture Connector (no host)', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('via Personal token import script', { exact: true }))
    .toBeInTheDocument()
})

test('expands an entry to its before/after diff', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('admin', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('role', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('member', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('admin', { exact: true })).toBeInTheDocument()
})

test('shows a sensitive field as changed only', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [entry({ diff: { secret: 'changed' } })],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('secret', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('changed', { exact: true })).toBeInTheDocument()
})

test('an actor known by neither name nor id is named by its kind', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        entry({ id: testId(6), actor: { id: null, name: null, kind: 'api_token' } }),
        entry({ id: testId(7), actor: { id: null, name: null, kind: 'user' } }),
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('API token #', { exact: true })).toBeInTheDocument()
  await expect
    .element(
      screen
        .getByRole('row')
        .filter({ hasText: "Changed a member's role" })
        .filter({ hasNotText: 'API token #' }),
    )
    .toBeInTheDocument()
})

test('an applied actor the log no longer holds stays selectable', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ actorKind: 'user', actorId: testId(99) }}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Actor' })).toHaveValue(testId(99))
})

test('sends the applied filter to the list and to the export', async () => {
  const queries: string[] = []
  let exported = ''
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), ({ request }) => {
      queries.push(new URL(request.url).search)
      return HttpResponse.json({ items: [entry()] })
    }),
    http.get<{ workspaceId: string }>(getSiteAuditExportUrl(':workspaceId'), ({ request }) => {
      exported = new URL(request.url).search
      return new HttpResponse('id\n', { headers: { 'content-type': 'text/csv' } })
    }),
  )
  const filter = { targetType: 'integration', targetId: testId(5), ip: '10.0.0.1' }
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={filter}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect
    .poll(() =>
      queries.some(
        (q) => q.includes('targetType=integration') && q.includes(`targetId=${testId(5)}`),
      ),
    )
    .toBe(true)
  expect(queries.some((q) => q.includes('ip=10.0.0.1'))).toBe(true)
  await expect
    .element(screen.getByRole('combobox', { name: 'Target type' }))
    .toHaveValue('integration')

  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect.poll(() => exported).toContain('targetType=integration')
  expect(exported).toContain(`targetId=${testId(5)}`)
})

test('choosing an actor or an action among those of the log applies it at once', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ ip: '10.0.0.1' }}
      onFilterChange={onFilterChange}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('combobox', { name: 'Actor' }).click()
  await screen.getByRole('option', { name: 'Jane' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    ip: '10.0.0.1',
    actorKind: 'user',
    actorId: testId(2),
  })

  await screen.getByRole('combobox', { name: 'Action' }).click()
  await screen.getByRole('option', { name: /Changed an integration/ }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ ip: '10.0.0.1', action: 'integration.update' })
})

test('a filter the log no longer holds stays selected', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ actorKind: 'user', actorId: testId(9), action: 'contact.delete' }}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Actor' })).toHaveValue(testId(9))
  await expect
    .element(screen.getByRole('combobox', { name: 'Action' }))
    .toHaveValue('Deleted a contact')
  await screen.getByRole('combobox', { name: 'Actor' }).click()
  await expect
    .element(screen.getByRole('option', { name: `API token #${testId(77)}` }))
    .toBeInTheDocument()
})

test('the system as the actor filter is named, though it has no id', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ actorKind: 'system' }}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Actor' })).toHaveValue('System')
})

test('a period preset narrows the log to its days', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ ip: '10.0.0.1' }}
      onFilterChange={onFilterChange}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('button', { name: 'Period' }).click()
  await screen.getByRole('button', { name: 'Last 7 days' }).click()
  // On a narrow screen the picker opens as a drawer, which applies the pick on Save.
  await screen.getByRole('button', { name: 'Save' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    ip: '10.0.0.1',
    from: expect.any(String),
    to: expect.any(String),
  })
})

test('a chip removes its filter, and reset clears every filter', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ targetType: 'integration', targetId: testId(5) }}
      onFilterChange={onFilterChange}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('button', { name: `Remove Target #${testId(5)}` }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ targetType: 'integration' })

  await screen.getByRole('button', { name: 'Clear filters' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({})
})

test('a value of an entry narrows the log to the entries sharing it', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [entry({ requestId: 'req-1', ip: '10.0.0.1' })],
    }),
  )
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ action: 'membership.update' }}
      onFilterChange={onFilterChange}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('button', { name: 'membership Mary' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    action: 'membership.update',
    targetType: 'membership',
    targetId: testId(3),
  })

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await screen.getByRole('button', { name: 'req-1' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    action: 'membership.update',
    requestId: 'req-1',
  })
})

test('says so when the filter matches nothing', async () => {
  worker.use(
    getSiteAuditListMockHandler({ items: [], page: 1, pageSize: 25, totalItems: 0, totalPages: 0 }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      filter={{ ip: '1.2.3.4' }}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('No entries match the filters')).toBeInTheDocument()
})

test('shows the empty state', async () => {
  worker.use(
    getSiteAuditListMockHandler({ items: [], page: 1, pageSize: 25, totalItems: 0, totalPages: 0 }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('No audited changes yet')).toBeInTheDocument()
})

test("asks for the page it is given, of the contract's size, and shows the total", async () => {
  const asked: (string | null)[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      asked.push([query.get('page'), query.get('pageSize')])
      return HttpResponse.json({
        items: [entry({ id: testId(3), action: 'membership.delete' })],
        page: 2,
        pageSize: 25,
        totalItems: 26,
        totalPages: 2,
      })
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      page={2}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('Removed a member')).toBeInTheDocument()
  expect(asked).toContainEqual(['2', '25'])
})

test.each([402, 403])('renders nothing when the API answers %i', async (status) => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () =>
      siteRefusal(status, { fields: {}, form: 'refused' }),
    ),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Action' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).not.toBeInTheDocument()
})

test('exports the log as CSV through the generated client', async () => {
  const exportRequests: string[] = []
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    http.get<{ workspaceId: string }>(getSiteAuditExportUrl(':workspaceId'), ({ request }) => {
      exportRequests.push(requestTarget(request))
      return new HttpResponse('id,action\n2,membership.update\n', {
        headers: { 'content-type': 'text/csv' },
      })
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention={false}
    />,
  )

  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect
    .poll(() => exportRequests)
    .toEqual([`GET /site/workspaces/${WORKSPACE_ID}/audit-entries/export`])
})

test('shows the retention window and saves a new one', async () => {
  let saved: unknown
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    getSiteAuditGetRetentionMockHandler({ retentionDays: 90, revision: 1 }),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      async ({ request }) => {
        saved = await request.json()
        return HttpResponse.json({ retentionDays: null, revision: 1 })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect
    .element(screen.getByText('Entries older than 90 days are removed automatically'))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Change retention' }).click()
  const dialog = screen.getByRole('dialog')
  const input = dialog.getByLabelText('Keep the log for (days)')
  await expect.element(input).toHaveValue('90')
  await expectAccessible()
  await input.fill('30')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => saved).toEqual({ retentionDays: 30, revision: 1 })
})

test('an empty retention window keeps the log forever', async () => {
  let saved: unknown
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    getSiteAuditGetRetentionMockHandler({ retentionDays: 90, revision: 1 }),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      async ({ request }) => {
        saved = await request.json()
        return HttpResponse.json({ retentionDays: null, revision: 1 })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await screen.getByRole('button', { name: 'Change retention' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Keep the log for (days)').fill('')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => saved).toEqual({ retentionDays: null, revision: 1 })
})

test('a failed retention save is reported', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    getSiteAuditGetRetentionMockHandler({ retentionDays: null, revision: 1 }),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      () => siteRefusal(400, { fields: {}, form: 'bad window' }),
    ),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('Entries are kept forever')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Change retention' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Keep the log for (days)').fill('5')
  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByText('Could not save the retention')).toBeInTheDocument()
})

test('the retention control is not offered without its license', async () => {
  const retentionRequests: string[] = []
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
    http.get<{ workspaceId: string }>(
      getSiteAuditGetRetentionUrl(':workspaceId'),
      ({ request }) => {
        retentionRequests.push(requestTarget(request))
        return siteRefusal(402, { fields: {}, form: 'no' })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('combobox', { name: 'Action' })).toBeInTheDocument()
  await expect
    .poll(() => retentionRequests)
    .toEqual([`GET /site/workspaces/${WORKSPACE_ID}/audit-entries/retention`])
  await expect
    .element(screen.getByRole('button', { name: 'Change retention' }))
    .not.toBeInTheDocument()
})

test('a change shows an empty side as empty and a number as written', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [entry({ diff: { note: { from: '', to: 42 } } })],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention={false}
    />,
  )

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('empty', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('42', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Change retention' }))
    .not.toBeInTheDocument()
})

test('a hold change is attributed to Sphericon staff', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        entry({
          id: testId(8),
          actor: { id: null, kind: 'staff', name: 'Sphericon staff' },
          action: 'hold.create',
          target: { id: null, type: 'hold', name: 'review' },
          diff: null,
        }),
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByRole('cell', { name: 'Sphericon staff' })).toBeInTheDocument()
})

test('an entry without a diff or a name falls back gracefully', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        entry({
          id: testId(3),
          actor: { name: null, kind: 'api_token', id: testId(7) },
          target: { name: null, type: 'tag', id: testId(9) },
          diff: null,
        }),
        entry({
          id: testId(4),
          actor: { id: null, name: null, kind: 'system' },
          target: { id: null, name: null, type: 'webhook_endpoint' },
        }),
        entry({
          id: testId(5),
          actor: { name: null, kind: 'user', id: testId(2) },
          diff: { a: { from: null, to: '' }, b: { from: { x: 1 }, to: 2 } },
        }),
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText(`API token #${testId(7)}`)).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'System' })).toBeInTheDocument()
  await expect.element(screen.getByText(`tag #${testId(9)}`)).toBeInTheDocument()
})

test('names an API token actor by its name when it has one', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [entry({ actor: { kind: 'api_token', id: testId(12), name: 'CI deploy' } })],
    }),
  )
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )

  await expect.element(screen.getByText('CI deploy', { exact: true })).toBeInTheDocument()
})

test('the action filter finds an action by its words or by its code, and filters by the code', async () => {
  worker.use(
    getSiteAuditListMockHandler({
      items: [entry()],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={onFilterChange}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
    />,
  )
  const action = screen.getByRole('combobox', { name: 'Action' })

  await action.fill('role')
  await expect
    .element(screen.getByRole('option', { name: /Changed a member's role/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: /Changed an integration/ }))
    .not.toBeInTheDocument()

  await action.fill('integration.up')
  await expect
    .element(screen.getByRole('option', { name: /Changed a member's role/ }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: /Changed an integration/ }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ action: 'integration.update' })
})
