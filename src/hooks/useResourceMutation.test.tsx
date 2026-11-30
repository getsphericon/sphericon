import { useQuery } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { expect, test } from 'vitest'

import {
  siteSegmentsListQueryKey,
  siteSegmentsUpdateMutationKey,
  siteTagsListQueryKey,
  siteTemplatesListQueryKey,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { useResourceMutation } from './useResourceMutation.ts'

const SAVE = 'Save'

// The generated keys carry their operation's tags in their first element.
const path = { workspaceId: 'w1' }
const segmentsKey = siteSegmentsListQueryKey({ path })
const templatesKey = siteTemplatesListQueryKey({ path })
const tagsKey = siteTagsListQueryKey({ path })

interface Fetches {
  segments: () => Promise<string>
  templates: () => Promise<string>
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
  invalidate?: QueryKey[] | false
  onDone?: () => void
  refused?: boolean
  rereadOnError?: boolean
}) {
  const segments = useQuery({ queryKey: segmentsKey, queryFn: fetches.segments })
  const templates = useQuery({ queryKey: templatesKey, queryFn: fetches.templates })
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
      <output>{templates.data}</output>
      <output>{tags.data}</output>
      <button type="button" onClick={() => save.mutate()}>
        {SAVE}
      </button>
    </>
  )
}

function resources() {
  const data = {
    segments: 'original segments',
    templates: 'original templates',
    tags: 'original tags',
  }
  const fetches = {
    segments: async () => Promise.resolve(data.segments),
    templates: async () => Promise.resolve(data.templates),
    tags: async () => Promise.resolve(data.tags),
  }
  return { data, fetches }
}

test('a mutation refreshes the queries of its own tag and no others', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} />)
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, {
    segments: 'updated segments',
    templates: 'updated templates',
    tags: 'updated tags',
  })

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
})

test('a listed query of another resource is refreshed too', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(
    <Harness fetches={fetches} invalidate={[templatesKey]} />,
  )
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, {
    segments: 'updated segments',
    templates: 'updated templates',
    tags: 'updated tags',
  })

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated templates')).toBeVisible()
  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
})

test('invalidate false refreshes nothing', async () => {
  const { data, fetches } = resources()
  const done = Promise.withResolvers<undefined>()
  const screen = await renderWithProviders(
    <Harness fetches={fetches} invalidate={false} onDone={() => done.resolve(undefined)} />,
  )
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, {
    segments: 'updated segments',
    templates: 'updated templates',
    tags: 'updated tags',
  })

  await screen.getByRole('button', { name: SAVE }).click()

  await done.promise
  await expect.element(screen.getByText('original segments')).toBeVisible()
})

test('a refused mutation refreshes nothing', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(<Harness fetches={fetches} refused />)
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, {
    segments: 'updated segments',
    templates: 'updated templates',
    tags: 'updated tags',
  })

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('Error')).toBeVisible()
  await expect.element(screen.getByText('original segments')).toBeVisible()
})

test('rereadOnError refreshes on a refusal what a success would, and still says why', async () => {
  const { data, fetches } = resources()
  const screen = await renderWithProviders(
    <Harness fetches={fetches} invalidate={[templatesKey]} refused rereadOnError />,
  )
  await expect.element(screen.getByText('original segments')).toBeVisible()
  await expect.element(screen.getByText('original templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  Object.assign(data, {
    segments: 'updated segments',
    templates: 'updated templates',
    tags: 'updated tags',
  })

  await screen.getByRole('button', { name: SAVE }).click()

  await expect.element(screen.getByText('updated segments')).toBeVisible()
  await expect.element(screen.getByText('updated templates')).toBeVisible()
  await expect.element(screen.getByText('original tags')).toBeVisible()
  await expect.element(screen.getByText('Error')).toBeVisible()
})
