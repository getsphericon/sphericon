import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteConfirmationPage } from '../generated/site-orval/models.ts'
import {
  getSitePublicConfirmationsReadUrl,
  getSitePublicConfirmationsPerformUrl,
  getSitePublicConfirmationsCreateRenewalUrl,
} from '../generated/site-orval/site-consent/site-consent.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { hex } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { ConfirmSubscription } from './confirm.tsx'

const page = (expired: boolean): SiteConfirmationPage => ({
  expired,
  workspaceName: 'Acme',
  brand: {
    accentColor: hex('1a73e8'),
    textColor: hex('202124'),
    backgroundColor: hex('ffffff'),
    bodyFont: 'Arial, sans-serif',
    buttonTextColor: hex('ffffff'),
    buttonRadius: 4,
    logoUrl: '',
  },
})

test('pressing Confirm performs the confirmation through the contract and thanks the user', async () => {
  const calls: string[] = []
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json(page(false)),
    ),
    http.post<{ token: string }>(getSitePublicConfirmationsPerformUrl(':token'), () => {
      calls.push('performed')
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="tok-1" />)

  await expect.element(screen.getByRole('button', { name: 'Confirm subscription' })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Confirm subscription' }).click()

  await expect.element(screen.getByText('Subscription confirmed')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Thank you — you will receive email from Acme'))
    .toBeInTheDocument()
  expect(calls).toEqual(['performed'])
})

test('shows the error state when the confirmation fails', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json(page(false)),
    ),
    http.post<{ token: string }>(getSitePublicConfirmationsPerformUrl(':token'), () =>
      siteRefusal(500, { fields: {}, form: 'Internal Server Error' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="tok-1" />)

  await screen.getByRole('button', { name: 'Confirm subscription' }).click()

  await expect.element(screen.getByText('Confirmation failed')).toBeInTheDocument()
})

test('a link that expires before the button is pressed offers a new one', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json(page(false)),
    ),
    http.post<{ token: string }>(getSitePublicConfirmationsPerformUrl(':token'), () =>
      siteRefusal(410, { fields: {}, form: 'Gone' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="tok-1" />)

  await screen.getByRole('button', { name: 'Confirm subscription' }).click()

  await expect.element(screen.getByText('Link expired')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Send a new link' })).toBeInTheDocument()
})

test('a rate-limited confirmation shows the localized too-many-requests message', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json(page(false)),
    ),
    http.post<{ token: string }>(getSitePublicConfirmationsPerformUrl(':token'), () =>
      siteRefusal(429, { fields: {}, form: 'Too Many Requests' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="tok-1" />)

  await screen.getByRole('button', { name: 'Confirm subscription' }).click()

  await expect
    .element(screen.getByText('Too many requests. Please wait a minute and try again.'))
    .toBeInTheDocument()
})

test('an expired link asks for a new one instead of confirming', async () => {
  const calls: string[] = []
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json(page(true)),
    ),
    http.post<{ token: string }>(getSitePublicConfirmationsCreateRenewalUrl(':token'), () => {
      calls.push('renewed')
      return HttpResponse.json({ outcome: 'sent' })
    }),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="tok-1" />)

  await expect.element(screen.getByText('Link expired')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Confirm subscription' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Send a new link' }).click()

  await expect.element(screen.getByText('Check your inbox')).toBeInTheDocument()
  expect(calls).toEqual(['renewed'])
})

test('a page without a token says the link is not valid', async () => {
  const { screen } = await renderWithRouter(<ConfirmSubscription />)

  await expect.element(screen.getByText('Link not valid')).toBeInTheDocument()
})

test('a token the server refuses says the link is not valid', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicConfirmationsReadUrl(':token'), () =>
      siteRefusal(400, { fields: {}, code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmSubscription token="garbage" />)

  await expect.element(screen.getByText('Link not valid')).toBeInTheDocument()
})
