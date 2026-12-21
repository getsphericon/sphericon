import { http, HttpResponse } from 'msw'
import { useState } from 'react'
import { expect, test } from 'vitest'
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
  function Selection({ workspaceId }: { workspaceId: string }) {
    const [selected, setSelected] = useState<string | null>(id)
    return (
      <>
        <TopicSelect
          workspaceId={workspaceId}
          label="Topic"
          value={selected}
          onChange={(choice) => setSelected(choice?.id ?? null)}
        />
        <output aria-label="Saved topic">{selected}</output>
      </>
    )
  }
  const screen = await renderWithProviders(<Selection workspaceId="101" />, queryClient)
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

  await screen.rerender(<Selection workspaceId="102" />)
  await expect.element(input).toHaveAccessibleDescription(/selected topic is unavailable/)
  await expect.element(input).toHaveValue('')
  await expect.element(screen.getByRole('option', { name: 'News' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /Promotions/ })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('status', { name: 'Saved topic' })).toHaveTextContent(id)
})
