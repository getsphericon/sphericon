import { queryOptions, useMutation, useQuery } from '@tanstack/react-query'
import { expect, test } from 'vitest'

import {
  getSiteSegmentsUpdateMutationKey,
  getSiteSegmentsListQueryKey,
} from './generated/site-orval/site-segments/site-segments.ts'
import { getSiteTagsListQueryKey } from './generated/site-orval/site-tags/site-tags.ts'
import { useMutationFeedback } from './hooks/useMutationFeedback.ts'
import { makeQueryClient, renderWithProviders } from './test/renderWithProviders.tsx'

const SAVE = 'Save'

const path = { workspaceId: 'w1' }
const segmentsKey = getSiteSegmentsListQueryKey(path.workspaceId)
const tagsKey = getSiteTagsListQueryKey(path.workspaceId)

interface Fetches {
  segments: () => Promise<string>
  tags: () => Promise<string>
}

function Harness({
  fetches,
  invalidate,
  onDone,
  refused = false,
}: {
  fetches: Fetches
  invalidate?: false
  onDone?: () => void
  refused?: boolean
}) {
  const segments = useQuery(queryOptions({ queryKey: segmentsKey, queryFn: fetches.segments }))
  const tags = useQuery(queryOptions({ queryKey: tagsKey, queryFn: fetches.tags }))
  const feedback = useMutationFeedback()
  const save = useMutation({
    mutationKey: getSiteSegmentsUpdateMutationKey(),
    mutationFn: async () =>
      refused ? Promise.reject(new Error('refused')) : Promise.resolve('saved'),
    ...(invalidate === undefined ? {} : { meta: { invalidates: invalidate } }),
    onError: (error) => feedback.error(error, 'Error'),
    ...(onDone ? { onSuccess: onDone } : {}),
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

test('a refused mutation refreshes every query that holds data, and still says why', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} refused />)
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('updated tags')).toBeVisible()
  await expect.element(screen.getByText('Error')).toBeVisible()
})

// A query that holds no data (a refused probe) goes back to pending when it is read again, and the
// loading state it drives would unmount the refused form: a refusal leaves it alone.
test('a refused mutation leaves a query that holds no data alone', async () => {
  const { data, fetches } = resources()
  // Each read of the probe, by the data it was asked for when it ran.
  const probes: string[] = []
  const failed = Promise.withResolvers<undefined>()
  // The server of the probe: its state is not the query's, as a real server's is not.
  const probe = async () => {
    probes.push(data.segments)
    failed.resolve(undefined)
    return Promise.reject(new Error('signed out'))
  }
  function Probe() {
    useQuery(queryOptions({ queryKey: ['probe'], queryFn: probe }))
    return null
  }
  const screen = await renderWithProviders(
    <>
      <Probe />
      <Harness fetches={fetches} refused />
    </>,
  )
  await failed.promise
  await changeStored(screen, data)

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  expect(probes).toEqual(['original segments'])
})
