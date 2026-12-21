import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteEngagementTrackingDefaultResource,
  SiteSetEngagementTrackingDefaultInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetEngagementTrackingDefaultMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesSetEngagementTrackingDefaultUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { worker } from '../../../test/worker.ts'
import { EngagementTrackingDefaultSection } from './EngagementTrackingDefaultSection.tsx'

const workspace = (over: Partial<SiteWorkspaceResource> = {}): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    revision: 3,
    permissions: ['workspace:update'],
    role: 'admin',
    ...over,
  })

// The singleton the section reads and saves.
const tracking = (
  engagementTrackingDefault: SiteEngagementTrackingDefaultResource['engagementTrackingDefault'],
): SiteEngagementTrackingDefaultResource => ({ engagementTrackingDefault, revision: 3 })

test('turning the tracking default to dont_track says what it withdraws, then sends it', async () => {
  const sent: SiteSetEngagementTrackingDefaultInput[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteWorkspacesGetEngagementTrackingDefaultMockHandler(tracking('track')),
    http.put<{ workspaceId: string }, SiteSetEngagementTrackingDefaultInput>(
      getSiteWorkspacesSetEngagementTrackingDefaultUrl(':workspaceId'),
      recording(sent, tracking('dont_track')),
    ),
  )

  const { screen } = await renderWithRouter(
    <EngagementTrackingDefaultSection workspace={workspace()} />,
  )

  await expect
    .element(screen.getByText('Track: every recipient is tracked unless they refused'))
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Track only those who agree' }).click()
  await expect
    .element(screen.getByText(/messages already sent to recipients who did not grant/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/the opens and clicks recorded of them are kept/))
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Change' }).click()

  await expect.poll(() => sent).toEqual([{ engagementTrackingDefault: 'dont_track' }])
})

test('a member sees the tracking default and cannot change it', async () => {
  const member = workspace({
    permissions: [],
    role: 'member',
    engagementTrackingDefault: 'dont_track',
  })
  worker.use(
    getSiteWorkspacesListMockHandler([member]),
    getSiteWorkspacesGetEngagementTrackingDefaultMockHandler(tracking('dont_track')),
  )

  const { screen } = await renderWithRouter(<EngagementTrackingDefaultSection workspace={member} />)

  await expect
    .element(screen.getByText("Don't track: only recipients who granted their consent are tracked"))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: /Track/ })).not.toBeInTheDocument()
})
