import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  getSiteBroadcastSeriesResourceMock,
  getSiteTelegramBroadcastSeriesDefinitionMock,
  getSiteTelegramBroadcastSeriesResourceMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import type { SiteTelegramBroadcastSeriesResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastSeriesRevertMockHandler,
  getSiteTelegramBroadcastSeriesGetMockHandler,
  getSiteTelegramBroadcastSeriesUpdateMockHandler,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.msw.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcast-series/$broadcastSeriesId/edit.tsx'
import { broadcastReads, EVERYONE } from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { TelegramSeriesEditPage } from './editSeries.tsx'

const PARAMS = { workspaceId: '101', broadcastSeriesId: '7' }

// The series as it is read with the text in its message: the draft's, then the live version's.
function seriesOf(
  text: string,
  versions: Pick<SiteTelegramBroadcastSeriesResource, 'draftVersion' | 'publicationDecision'>,
) {
  return getSiteTelegramBroadcastSeriesResourceMock({
    id: PARAMS.broadcastSeriesId,
    channel: 'telegram',
    activityState: 'active',
    archivedAt: null,
    liveVersion: 1,
    liveSegment: null,
    revision: 3,
    definition: getSiteTelegramBroadcastSeriesDefinitionMock({
      feedUrl: 'https://blog.example.com/feed.xml',
      maxItems: 5,
      schedule: {
        recurrence: 'weekly',
        localTime: '09:00',
        weekdays: ['monday'],
        dayOfMonth: null,
      },
      segmentId: EVERYONE.id,
      topicId: null,
      integrationId: null,
      content: {
        channel: 'telegram',
        text,
        imageUrl: '',
        buttons: [],
        linkPreview: true,
        unsubscribeButton: '',
      },
    }),
    ...versions,
  })
}

// The text editor keeps a document of its own: after a Revert it is of the live version, so the next
// edit does not write the dropped draft back.
test('an edit after Revert starts from the live message', async () => {
  const saved: string[] = []
  const live = seriesOf('Live message', {
    draftVersion: null,
    publicationDecision: 'nothingToPublish',
  })
  let stored = seriesOf('Dropped draft', { draftVersion: 2, publicationDecision: 'publish' })
  worker.use(
    getSiteTelegramBroadcastSeriesGetMockHandler(() => stored),
    getSiteTelegramBroadcastSeriesUpdateMockHandler(async ({ request }) => {
      const body = await request.clone().json()
      saved.push(body.definition.content.text)
      return live
    }),
    getSiteBroadcastSeriesRevertMockHandler(() => {
      stored = live
      return getSiteBroadcastSeriesResourceMock({ id: PARAMS.broadcastSeriesId })
    }),
    getSiteWorkspacesListMockHandler([workspace({ id: PARAMS.workspaceId })]),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
    ...broadcastReads(),
  )
  const { screen } = await renderWithRouter(
    <TelegramSeriesEditPage />,
    routeMount(editRoute, PARAMS),
  )
  const message = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(message).toHaveTextContent('Dropped draft')
  await expectAccessible()

  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()
  await expect.element(message).toHaveTextContent('Live message')
  await message.click()
  await userEvent.keyboard('{End}!')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => saved).toEqual(['Live message!'])
})
