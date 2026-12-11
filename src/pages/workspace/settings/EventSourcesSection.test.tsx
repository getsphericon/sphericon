import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteEventSourcesCreate,
  handleSiteEventSourcesList,
  handleSiteEventSourcesRegenerate,
} from '../../../generated/site/msw.gen.ts'
import type { SiteEventSourceResource } from '../../../generated/site/types.gen.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { worker } from '../../../test/worker.ts'
import { EventSourcesSection } from './EventSourcesSection.tsx'

const segment: SiteEventSourceResource = {
  id: testId(7),
  platform: 'segment',
  keyPrefix: 'abcdefghij12',
  regeneratedAt: null,
  createdAt: TIMESTAMPS.createdAt,
}

test('creates the Segment Event source and shows its URL and Key once', async () => {
  let listed: SiteEventSourceResource[] = []
  worker.use(
    handleSiteEventSourcesList(() => HttpResponse.json(listed)),
    handleSiteEventSourcesCreate(() => {
      listed = [segment]
      return HttpResponse.json(
        { key: 'omes_abcdefghij12_secret', resource: segment },
        { status: 201 },
      )
    }),
  )

  const { screen } = await renderWithRouter(<EventSourcesSection workspaceId="101" />)

  await screen.getByRole('button', { name: 'Create Segment Event source' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_abcdefghij12_secret')
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue(`${window.location.origin}/sources/segment`)
  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeInTheDocument()
  await expectAccessible()
})

test('the Key is not shown again on a fresh load', async () => {
  worker.use(handleSiteEventSourcesList({ body: [segment] }))

  const { screen } = await renderWithRouter(<EventSourcesSection workspaceId="101" />)

  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Copy this Key now/)).not.toBeInTheDocument()
})

test('regenerating asks first and then shows the new Key', async () => {
  worker.use(
    handleSiteEventSourcesList({ body: [segment] }),
    handleSiteEventSourcesRegenerate(() =>
      HttpResponse.json({
        key: 'omes_klmnopqrst34_fresh',
        resource: { ...segment, keyPrefix: 'klmnopqrst34' },
      }),
    ),
  )

  const { screen } = await renderWithRouter(<EventSourcesSection workspaceId="101" />)

  await screen.getByRole('button', { name: 'Regenerate Key' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Regenerate Key' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
})
