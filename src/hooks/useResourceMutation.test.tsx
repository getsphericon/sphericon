import { useQuery } from '@tanstack/react-query'
import { expect, test } from 'vitest'

import {
  siteSegmentsListQueryKey,
  siteSegmentsUpdateMutationKey,
  siteTagsListQueryKey,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { useResourceMutation } from './useResourceMutation.ts'

const SAVE = 'Save'

const path = { workspaceId: 'w1' }
const segmentsKey = siteSegmentsListQueryKey({ path })
const tagsKey = siteTagsListQueryKey({ path })

interface Fetches {
  segments: () => Promise<string>
  tags: () => Promise<string>
}

function Harness({
  fetches,
  invalidate,
  onDone,
  refused = false,
  rereadOnError,
}: {
  fetches: Fetches
  invalidate?: false
  onDone?: () => void
  refused?: boolean
  rereadOnError?: boolean
}) {
  const segments = useQuery({ queryKey: segmentsKey, queryFn: fetches.segments })
  const tags = useQuery({ queryKey: tagsKey, queryFn: fetches.tags })
  const save = useResourceMutation({
    mutation: {
      mutationKey: siteSegmentsUpdateMutationKey(),
      mutationFn: async () =>
        refused ? Promise.reject(new Error('refused')) : Promise.resolve('saved'),
    },
    ...(invalidate === undefined ? {} : { invalidate }),
    ...(rereadOnError === undefined ? {} : { rereadOnError }),
    errorTitle: 'Error',
    ...(onDone ? { onDone } : {}),
  })
  return (
    <>
      <output>{segments.data}</output>
      <output>{tags.data}</output>
      <button type="button" onClick={() => save.mutate()}>
        {SAVE}
      </button>
    </>
  )
}

function resources() {
  const data = { segments: 'original segments', tags: 'original tags' }
  const fetches = {
    segments: async () => Promise.resolve(data.segments),
    tags: async () => Promise.resolve(data.tags),
  }
  return { data, fetches }
}

async function changeStored(screen: Awaited<ReturnType<typeof renderWithProviders>>, data: object) {
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, { segments: 'updated segments', tags: 'updated tags' })
}

test('a mutation refreshes every query, those of other resources too', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} />)
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('updated tags')).toBeVisible()
})

test('onDone runs once the queries on screen have read the change', async () => {
  const { data, fetches } = resources()
  const queryClient = makeQueryClient()
  const seen = Promise.withResolvers<unknown>()
  const screen = await renderWithProviders(
    <Harness fetches={fetches} onDone={() => seen.resolve(queryClient.getQueryData(tagsKey))} />,
    queryClient,
  )
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  expect(await seen.promise).toBe('updated tags')
})

test('invalidate false refreshes nothing', async () => {
  const { data, fetches } = resources()
  const done = Promise.withResolvers<undefined>()
  const screen = await renderWithProviders(
    <Harness fetches={fetches} invalidate={false} onDone={() => done.resolve(undefined)} />,
  )
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await done.promise
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
})

test('a refused mutation refreshes nothing', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} refused />)
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('Error')).toBeVisible()
  await expect.element(screen.getByText('original segments')).toBeVisible()
})

test('rereadOnError refreshes every query on a refusal, and still says why', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} refused rereadOnError />)
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('updated tags')).toBeVisible()
  await expect.element(screen.getByText('Error')).toBeVisible()
})
