import { http, HttpResponse } from 'msw'
import type { ComponentProps } from 'react'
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
import { page, testId } from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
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

// The section with the retention control and callbacks a test does not read; a test passes its own.
async function renderSection(props: Partial<ComponentProps<typeof AuditLogSection>> = {}) {
  return renderWithRouter(
    <AuditLogSection
      workspaceId={WORKSPACE_ID}
      onFilterChange={vi.fn<() => void>()}
      onPageChange={vi.fn<() => void>()}
      canConfigureRetention
      {...props}
    />,
  )
}

type Screen = Awaited<ReturnType<typeof renderSection>>['screen']

// A filter's chip: its text is the filter's name and then its value.
const chip = (screen: Screen, name: string) =>
  screen.getByRole('button', { name: new RegExp(`^${name}`) })

// The select a chip opens.
async function openChip(screen: Screen, name: string) {
  await chip(screen, name).click()
  return screen.getByRole('combobox', { name })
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
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const { screen } = await renderSection()

  await expect.element(chip(screen, 'Action')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('John', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: "Changed a member's role" }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('membership Mary')).toBeInTheDocument()
})

test('names the credential an agent or a script acted with beside its User', async () => {
  worker.use(
    getSiteAuditListMockHandler(
      page([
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
      ]),
    ),
  )
  const { screen } = await renderSection()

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
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const { screen } = await renderSection()

  await expect.element(screen.getByText('admin', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('role', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('member', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('admin', { exact: true })).toBeInTheDocument()
})

test('shows a sensitive field as changed only', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry({ diff: { secret: 'changed' } })])))
  const { screen } = await renderSection()

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('secret', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('changed', { exact: true })).toBeInTheDocument()
})

test('sends the applied filter to the list and to the export', async () => {
  const queries: string[] = []
  let exported = ''
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), ({ request }) => {
      queries.push(new URL(request.url).search)
      return HttpResponse.json(page([entry()]))
    }),
    http.get<{ workspaceId: string }>(getSiteAuditExportUrl(':workspaceId'), ({ request }) => {
      exported = new URL(request.url).search
      return new HttpResponse('id\n', {
        headers: {
          'Content-Type': 'text/csv',
          'Content-Disposition': 'attachment; filename="audit.csv"',
        },
      })
    }),
  )
  const filter = { targetType: 'integration', targetId: testId(5), ip: '10.0.0.1' }
  const { screen } = await renderSection({ filter })

  await expect
    .poll(() =>
      queries.some(
        (q) => q.includes('targetType=integration') && q.includes(`targetId=${testId(5)}`),
      ),
    )
    .toBe(true)
  expect(queries.some((q) => q.includes('ip=10.0.0.1'))).toBe(true)
  await expect.element(chip(screen, 'Target type')).toHaveTextContent('Target typeintegration')

  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect.poll(() => exported).toContain('targetType=integration')
  expect(exported).toContain(`targetId=${testId(5)}`)
})

test('choosing an actor or an action among those of the log applies it at once', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderSection({ filter: { ip: '10.0.0.1' }, onFilterChange })

  await openChip(screen, 'Actor')
  await screen.getByRole('option', { name: 'Jane' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    ip: '10.0.0.1',
    actorKind: 'user',
    actorId: testId(2),
  })

  await openChip(screen, 'Action')
  await screen.getByRole('option', { name: /Changed a sender/ }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ ip: '10.0.0.1', action: 'integration.update' })
})

test('a filter the log no longer holds stays selected', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const { screen } = await renderSection({
    filter: { actorKind: 'user', actorId: testId(9), action: 'contact.delete' },
  })

  await expect.element(chip(screen, 'Actor')).toHaveTextContent(`Actor${testId(9)}`)
  await expect.element(chip(screen, 'Action')).toHaveTextContent('ActionDeleted a contact')
  await openChip(screen, 'Actor')
  await expect
    .element(screen.getByRole('option', { name: `API token #${testId(77)}` }))
    .toBeInTheDocument()
})

test('the system as the actor filter is named, though it has no id', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const { screen } = await renderSection({ filter: { actorKind: 'system' } })

  await expect.element(chip(screen, 'Actor')).toHaveTextContent('ActorSystem')
})

test('a period preset narrows the log to its days', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderSection({ filter: { ip: '10.0.0.1' }, onFilterChange })

  await screen.getByRole('button', { name: 'Period' }).click()
  await screen.getByRole('button', { name: 'Last 7 days' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({
    ip: '10.0.0.1',
    from: expect.any(String),
    to: expect.any(String),
  })
})

test('a chip removes its filter, and reset clears every filter', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderSection({
    filter: { targetType: 'integration', targetId: testId(5) },
    onFilterChange,
  })

  await screen.getByRole('button', { name: `Remove Target #${testId(5)}` }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ targetType: 'integration' })

  await screen.getByRole('button', { name: 'Clear filters' }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({})
})

test('a value of an entry narrows the log to the entries sharing it', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry({ requestId: 'req-1', ip: '10.0.0.1' })])))
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderSection({
    filter: { action: 'membership.update' },
    onFilterChange,
  })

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

test.each([402, 403])('renders nothing when the API answers %i', async (status) => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () =>
      siteRefusal(status, { fields: {}, form: 'refused' }),
    ),
  )
  const { screen } = await renderSection()

  await expect.element(chip(screen, 'Action')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).not.toBeInTheDocument()
})

test('shows the retention window and saves a new one', async () => {
  const saved: unknown[] = []
  worker.use(
    getSiteAuditListMockHandler(page([entry()])),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      recording(saved, { retentionDays: null, revision: 1 }),
    ),
  )
  const { screen } = await renderSection()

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
  await expect.poll(() => saved).toEqual([{ retentionDays: 30, revision: 1 }])
})

test('an empty retention window keeps the log forever', async () => {
  const saved: unknown[] = []
  worker.use(
    getSiteAuditListMockHandler(page([entry()])),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      recording(saved, { retentionDays: null, revision: 1 }),
    ),
  )
  const { screen } = await renderSection()

  await screen.getByRole('button', { name: 'Change retention' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Keep the log for (days)').fill('')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => saved).toEqual([{ retentionDays: null, revision: 1 }])
})

test('a failed retention save is reported', async () => {
  worker.use(
    getSiteAuditListMockHandler(page([entry()])),
    getSiteAuditGetRetentionMockHandler({ retentionDays: null, revision: 1 }),
    http.put<{ workspaceId: string }, SiteAuditRetentionInput>(
      getSiteAuditSetRetentionUrl(':workspaceId'),
      () => siteRefusal(400, { fields: {}, form: 'bad window' }),
    ),
  )
  const { screen } = await renderSection()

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
    getSiteAuditListMockHandler(page([entry()])),
    http.get<{ workspaceId: string }>(
      getSiteAuditGetRetentionUrl(':workspaceId'),
      ({ request }) => {
        retentionRequests.push(requestTarget(request))
        return siteRefusal(402, { fields: {}, form: 'no' })
      },
    ),
  )
  const { screen } = await renderSection()

  await expect.element(chip(screen, 'Action')).toBeInTheDocument()
  await expect
    .poll(() => retentionRequests)
    .toEqual([`GET /ui/workspaces/${WORKSPACE_ID}/audit-entries/retention`])
  await expect
    .element(screen.getByRole('button', { name: 'Change retention' }))
    .not.toBeInTheDocument()
})

test('a change shows an empty side as empty and a number as written', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry({ diff: { note: { from: '', to: 42 } } })])))
  const { screen } = await renderSection({ canConfigureRetention: false })

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('empty', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('42', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Change retention' }))
    .not.toBeInTheDocument()
})

test('an entry without a diff or a name falls back gracefully', async () => {
  worker.use(
    getSiteAuditListMockHandler(
      page([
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
        entry({ id: testId(6), actor: { id: null, name: null, kind: 'api_token' } }),
        entry({ id: testId(7), actor: { id: null, name: null, kind: 'user' } }),
        entry({ id: testId(8), actor: { kind: 'api_token', id: testId(12), name: 'CI deploy' } }),
      ]),
    ),
  )
  const { screen } = await renderSection()

  await expect.element(screen.getByText(`API token #${testId(7)}`)).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'System' })).toBeInTheDocument()
  await expect.element(screen.getByText(`tag #${testId(9)}`)).toBeInTheDocument()
  await expect.element(screen.getByText('CI deploy', { exact: true })).toBeInTheDocument()
  // An actor with neither name nor id is named by its kind.
  await expect.element(screen.getByText('API token #', { exact: true })).toBeInTheDocument()
  await expect
    .element(
      screen
        .getByRole('row')
        .filter({ hasText: "Changed a member's role" })
        .filter({ hasNotText: 'API token #' })
        .first(),
    )
    .toBeInTheDocument()
})

test('the action filter finds an action by its words or by its code, and filters by the code', async () => {
  worker.use(getSiteAuditListMockHandler(page([entry()])))
  const onFilterChange = vi.fn<(filter: AuditFilter) => void>()
  const { screen } = await renderSection({ onFilterChange })
  const action = await openChip(screen, 'Action')

  await action.fill('role')
  await expect
    .element(screen.getByRole('option', { name: /Changed a member's role/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: /Changed a sender/ }))
    .not.toBeInTheDocument()

  await action.fill('integration.up')
  await expect
    .element(screen.getByRole('option', { name: /Changed a member's role/ }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: /Changed a sender/ }).click()
  expect(onFilterChange).toHaveBeenLastCalledWith({ action: 'integration.update' })
})
