import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  getSiteTopicChoicesListMockHandler,
  getSiteTopicsGetMockHandler,
} from '../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteTopicsGetUrl } from '../generated/site-orval/site-topics/site-topics.ts'
import { page, testId } from '../test/payloads.ts'
import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { worker } from '../test/worker.ts'
import { TopicSelect } from './TopicSelect.tsx'

function choices({
  workspaceId,
  search,
  archived,
}: {
  workspaceId: string
  search: string | null
  archived: boolean
}) {
  if (workspaceId === '102') {
    return page([{ id: testId(2), name: 'News', archived: false }])
  }
  return page(archived || search ? [] : [{ id: testId(1), name: 'Promotions', archived: false }])
}

test('a saved topic survives search and reflects archive and workspace changes', async () => {
  const id = testId(1)
  let archived = false
  worker.use(
    http.get(`*${getSiteTopicsGetUrl('102', id)}`, () =>
      HttpResponse.json({ fields: {}, form: 'Topic not found' }, { status: 404 }),
    ),
    getSiteTopicsGetMockHandler(() => ({ id, name: 'Promotions', archived })),
    getSiteTopicChoicesListMockHandler(({ request, params }) =>
      choices({
        workspaceId: params.workspaceId,
        search: new URL(request.url).searchParams.get('search'),
        archived,
      }),
    ),
  )
  const queryClient = makeQueryClient()
  const onChange = vi.fn<() => void>()
  const select = (workspaceId: string) => (
    <TopicSelect workspaceId={workspaceId} label="Topic" value={id} onChange={onChange} />
  )
  const screen = await renderWithProviders(select('101'), queryClient)
  const input = screen.getByRole('combobox', { name: 'Topic' })

  await expect.element(input).toHaveValue('Promotions')
  await input.fill('nothing')
  await expect.element(screen.getByText('No matching topics')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(input).toHaveValue('Promotions')

  archived = true
  await queryClient.invalidateQueries()
  await expect.element(input).toHaveValue('Promotions (archived)')
  await expect.element(input).toHaveAccessibleDescription(/Choose a kept topic/)
  await input.click()
  await expect.element(screen.getByText('No matching topics')).toBeVisible()

  await screen.rerender(select('102'))
  await expect.element(input).toHaveAccessibleDescription(/selected topic is unavailable/)
  await expect.element(input).toHaveValue('')
  await expect.element(screen.getByRole('option', { name: 'News' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /Promotions/ })).not.toBeInTheDocument()
  expect(onChange).not.toHaveBeenCalled()
})
