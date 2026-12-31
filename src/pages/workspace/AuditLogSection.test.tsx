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
} from '../../generated/site-orval/site-audit/site-audit.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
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

  await screen.getByRole('button', { name: 'Export CSV' }).click()
  await expect.poll(() => exported).toContain('targetType=integration')
  expect(exported).toContain(`targetId=${testId(5)}`)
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

  await screen.getByRole('button', { name: 'Change retention' }).click()
  const dialog = screen.getByRole('dialog')
  const input = dialog.getByLabelText('Keep the log for (days)')
  await expect.element(input).toHaveValue('90')
  await expectAccessible()
  await input.fill('30')
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => saved).toEqual([{ retentionDays: 30, revision: 1 }])
})
