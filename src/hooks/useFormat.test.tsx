import { QueryClientProvider, useQueryClient } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { StrictMode } from 'react'
import { expect, onTestFinished, test } from 'vitest'
import { render } from 'vitest-browser-react'

import type { SiteUserResource } from '../generated/site-orval/models.ts'
import {
  getSiteUserGetMeQueryKey,
  getSiteUserGetMeQueryOptions,
  getSiteUserGetMeUrl,
} from '../generated/site-orval/site-user/site-user.ts'
import { testId } from '../test/payloads.ts'
import { trackQueryClient } from '../test/queryClients.ts'
import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { worker } from '../test/worker.ts'
import { formatDateTime } from '../utils/datetime.ts'
import { useFormat, useRegionalFormat, useTimeZone } from './useFormat.ts'

const AT = '2026-03-08T00:00:00Z'
const LOAD = 'Load profile'
// Midday in the browser's own zone, so the day reads the same wherever the test runs.
const NOON = '2026-03-08T12:00:00'

const me: SiteUserResource = {
  id: testId(1),
  name: 'John',
  email: 'info@getsphericon.com',
  emailVerified: true,
  timezone: 'Asia/Tokyo',
  regionalFormat: null,
  signupSurveyDue: false,
  organizations: [],
  createdAt: '2026-01-01T00:00:00Z',
}

function Harness({ profile = me }: { profile?: SiteUserResource }) {
  const queryClient = useQueryClient()
  const { formatDateTime: format } = useFormat()
  return (
    <>
      <output>{format(AT)}</output>
      <button
        type="button"
        onClick={() => {
          queryClient.setQueryData(getSiteUserGetMeQueryKey(), profile)
        }}
      >
        {LOAD}
      </button>
    </>
  )
}

// Without a cached profile the browser's zone holds; once the profile is in the cache its User
// time zone (ADR 0068) does, and the callers re-render.
test('formats in the browser zone until the cached profile names a zone', async () => {
  const screen = await renderWithProviders(<Harness />)

  await expect.element(screen.getByRole('status')).toHaveTextContent(formatDateTime(AT, 'en'))

  await screen.getByRole('button', { name: LOAD }).click()

  await expect
    .element(screen.getByRole('status'))
    .toHaveTextContent(formatDateTime(AT, 'en', 'Asia/Tokyo'))
  expect(formatDateTime(AT, 'en', 'Asia/Tokyo')).toContain('9:00')
})

// The Regional format (#1010) comes from the same cached profile: the Instance's language holds
// until it names one, then every caller writes dates and times in it, in the User's time zone,
// without a reload.
test('writes dates in the Instance language until the cached profile names a Regional format', async () => {
  const screen = await renderWithProviders(<Harness profile={{ ...me, regionalFormat: 'de-DE' }} />)

  await expect.element(screen.getByRole('status')).toHaveTextContent(formatDateTime(AT, 'en'))

  await screen.getByRole('button', { name: LOAD }).click()

  await expect.element(screen.getByRole('status')).toHaveTextContent('08.03.2026 09:00:00')
})

function Figures() {
  const queryClient = useQueryClient()
  const format = useFormat()
  const figures = [format.formatDate(NOON), format.formatNumber(1_234.5)]
  return (
    <>
      <output>{figures.join(' | ')}</output>
      <button
        type="button"
        onClick={() => {
          queryClient.setQueryData(getSiteUserGetMeQueryKey(), {
            ...me,
            timezone: null,
            regionalFormat: 'de-DE',
          })
        }}
      >
        {LOAD}
      </button>
    </>
  )
}

// Every figure the hook writes follows the Regional format of the cached profile: a date and a
// number stand for the rest.
test('writes dates and numbers in the cached Regional format', async () => {
  const screen = await renderWithProviders(<Figures />)
  const shown = () => screen.getByRole('status').element().textContent

  await expect.poll(shown).toBe('03/08/2026 | 1,234.5')

  await screen.getByRole('button', { name: LOAD }).click()

  await expect.poll(shown).toBe('08.03.2026 | 1.234,5')
})

// An empty Regional format follows the Instance's language (ADR 0096, ADR 0381): on a Russian
// Instance a User who chose none reads dates and numbers as Russian writes them.
test('writes dates and numbers as the Instance language does while no Regional format is chosen', async () => {
  Reflect.set(window, '__APP_LOCALE__', 'ru')
  onTestFinished(() => {
    Reflect.deleteProperty(window, '__APP_LOCALE__')
  })

  const screen = await renderWithProviders(<Figures />)

  await expect
    .poll(() => screen.getByRole('status').element().textContent)
    .toBe('08.03.2026 | 1\u{a0}234,5')
})

function ProfileReaders() {
  useTimeZone()
  useRegionalFormat()
  return null
}

// The readers take the profile from the cache and never load it, so they never cancel the load a
// guard awaits either. As query observers they did: the last one to leave while the profile was
// on its way (StrictMode leaves and comes back on every mount in development) aborted the request,
// and the route showed "The page could not be loaded".
test('a profile reader that leaves while the profile loads does not cancel the load', async () => {
  const { promise: answered, resolve: answer } = Promise.withResolvers<undefined>()
  worker.use(
    http.get(getSiteUserGetMeUrl(), async () => {
      await answered
      return HttpResponse.json(me)
    }),
  )
  const queryClient = makeQueryClient()
  trackQueryClient(queryClient)

  const loading = queryClient.query(getSiteUserGetMeQueryOptions())
  const screen = await render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <ProfileReaders />
      </QueryClientProvider>
    </StrictMode>,
  )
  await screen.unmount()
  answer(undefined)

  await expect(loading).resolves.toStrictEqual(me)
})
