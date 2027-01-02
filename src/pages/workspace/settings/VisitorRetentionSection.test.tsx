import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteSetVisitorRetentionInput,
  SiteVisitorRetentionResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetVisitorRetentionMockHandler,
  getSiteWorkspacesPreviewVisitorRetentionMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesSetVisitorRetentionUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { worker } from '../../../test/worker.ts'
import { VisitorRetentionSection } from './VisitorRetentionSection.tsx'

const workspace = workspacePayload({ id: '1', permissions: ['workspace:update'] })

const kept = (
  visitorRetention: SiteVisitorRetentionResource['visitorRetention'],
): SiteVisitorRetentionResource => ({ visitorRetention, revision: 3 })

test('a shorter period says how many visitors it deletes, and is saved after the person agrees', async () => {
  const sent: SiteSetVisitorRetentionInput[] = []
  worker.use(
    getSiteWorkspacesGetVisitorRetentionMockHandler(kept('13m')),
    getSiteWorkspacesPreviewVisitorRetentionMockHandler({ visitors: 1204 }),
    http.put<{ workspaceId: string }, SiteSetVisitorRetentionInput>(
      getSiteWorkspacesSetVisitorRetentionUrl(':workspaceId'),
      recording(sent, kept('3m')),
    ),
  )
  const { screen } = await renderWithRouter(<VisitorRetentionSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'Edit how long unidentified visitors are kept' }).click()
  await screen.getByRole('radio', { name: '3 months', exact: true }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  const confirmation = screen.getByRole('dialog', { name: 'Delete unidentified visitors sooner?' })
  await expect.element(confirmation).toMatchTextContent('1,204 visitors are past this period now')
  await expectAccessible()
  expect(sent).toEqual([])
  await confirmation.getByRole('button', { name: 'Change' }).click()

  await expect.poll(() => sent).toEqual([{ visitorRetention: '3m', revision: 3 }])
})

test('the period saved is the one whose visitors were counted', async () => {
  const sent: SiteSetVisitorRetentionInput[] = []
  const gate = requestGate()
  worker.use(
    getSiteWorkspacesGetVisitorRetentionMockHandler(kept('13m')),
    getSiteWorkspacesPreviewVisitorRetentionMockHandler(async () => {
      await gate.hold()
      return { visitors: 5 }
    }),
    http.put<{ workspaceId: string }, SiteSetVisitorRetentionInput>(
      getSiteWorkspacesSetVisitorRetentionUrl(':workspaceId'),
      recording(sent, kept('6m')),
    ),
  )
  const { screen } = await renderWithRouter(<VisitorRetentionSection workspace={workspace} />)
  await screen.getByRole('button', { name: 'Edit how long unidentified visitors are kept' }).click()
  await screen.getByRole('radio', { name: '6 months' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await screen.getByRole('radio', { name: '1 month', exact: true }).click({ force: true })
  gate.release()
  const confirmation = screen.getByRole('dialog', { name: 'Delete unidentified visitors sooner?' })
  await confirmation.getByRole('button', { name: 'Change' }).click()

  await expect.poll(() => sent).toEqual([{ visitorRetention: '6m', revision: 3 }])
})

test.each(['25 months', '1 month'])(
  'a form discarded while it checks the period in force does nothing with %s',
  async (period) => {
    const sent: SiteSetVisitorRetentionInput[] = []
    const gate = requestGate()
    worker.use(
      getSiteWorkspacesGetVisitorRetentionMockHandler(kept('13m')),
      getSiteWorkspacesPreviewVisitorRetentionMockHandler({ visitors: 5 }),
      http.put<{ workspaceId: string }, SiteSetVisitorRetentionInput>(
        getSiteWorkspacesSetVisitorRetentionUrl(':workspaceId'),
        recording(sent, kept('25m')),
      ),
    )
    const { screen, queryClient } = await renderWithRouter(
      <VisitorRetentionSection workspace={workspace} />,
    )
    const edit = screen.getByRole('button', {
      name: 'Edit how long unidentified visitors are kept',
    })
    await edit.click()
    await screen.getByRole('radio', { name: period, exact: true }).click()
    worker.use(
      getSiteWorkspacesGetVisitorRetentionMockHandler(async () => {
        await gate.hold()
        return kept('13m')
      }),
    )
    await screen.getByRole('button', { name: 'Save' }).click()
    await gate.received

    await screen.getByRole('button', { name: 'Close' }).click()
    await screen.getByRole('button', { name: 'Leave' }).click()
    await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
    gate.release()
    await expect.poll(() => queryClient.isFetching()).toBe(0)

    await edit.click()
    await expect.element(screen.getByRole('radio', { name: '13 months' })).toBeChecked()
    await expect
      .element(screen.getByRole('dialog', { name: 'Delete unidentified visitors sooner?' }))
      .not.toBeInTheDocument()
    expect(sent).toEqual([])
  },
)
