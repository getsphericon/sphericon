import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { worker } from '../../../src/test/worker.ts'
import { renderForm } from './formPopup.ts'
import { initTracking, track } from './index.ts'

const formChallenge = http.get('/forms/challenge', async () => {
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode('test0'))
  const challenge = Array.from(new Uint8Array(hash), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('')
  return HttpResponse.json({
    algorithm: 'SHA-256',
    salt: 'test',
    challenge,
    signature: 'test',
    maxNumber: 0,
  })
})

test('loads the published popup with tracking denied and keeps its answers when a refresh replaces it', async () => {
  const key = 'ck_public_form'
  const requests: string[] = []
  let publishedVersion = '82'
  const config = () =>
    HttpResponse.json(
      {
        requireTrackerConsent: true,
        forms: [
          { id: '51', version: publishedVersion, audience: 'everyone', format: 'popup', rules: {} },
        ],
      },
      { headers: { Age: '59' } },
    )
  const submit = inTurn(
    () => new HttpResponse(null, { status: 400 }),
    () => new HttpResponse(null, { status: 204 }),
  )
  const runtime = new URL('./formDisplay.ts', import.meta.url)
  worker.use(
    http.get('/forms/config', ({ request }) => {
      requests.push(`config:${request.cache}:${new URL(request.url).searchParams.get('key')}`)
      return config()
    }),
    http.get('/forms/display.js', () => {
      requests.push('display')
      return new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
        headers: { 'Content-Type': 'text/javascript' },
      })
    }),
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      requests.push(`content:${query.get('key')}:${query.get('id')}:${query.get('version')}`)
      return HttpResponse.json({
        id: '51',
        version: '82',
        content: {
          title: 'Join the newsletter',
          email: true,
          permissionStatement: 'Send me the newsletter',
        },
      })
    }),
    formChallenge,
    http.post('/forms/submit', async ({ request }) => {
      const payload = await request.json()
      expect(payload).not.toHaveProperty('visitorId')
      expect(payload).toMatchObject({
        key,
        id: '51',
        version: '82',
        email: 'visitor@example.com',
        permission: true,
      })
      return submit()
    }),
    http.post('https://track.example/collect/*', () => HttpResponse.error()),
  )
  window._omq = [['setTrackerConsent', 'denied']]
  initTracking({
    collectKey: key,
    baseUrl: 'https://track.example',
    formUrl: window.location.origin,
  })
  track('page_view')

  const dialog = page.getByRole('dialog', { name: 'Join the newsletter' })
  await expect.element(dialog).toBeVisible()
  const popupRequests = [`config:default:${key}`, 'display', `content:${key}:51:82`]
  expect(requests).toEqual(popupRequests)
  expect(document.cookie).not.toContain('om_vid_ck_public_form=')
  await dialog.getByLabelText('Email').fill('visitor@example.com')
  publishedVersion = '83'
  await vi.waitFor(() => expect(requests).toEqual([...popupRequests, `config:no-cache:${key}`]), {
    timeout: 3000,
  })
  await expect.element(dialog).toBeVisible()
  await expect.element(dialog.getByLabelText('Email')).toHaveValue('visitor@example.com')
  await dialog.getByLabelText('Send me the newsletter').click()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
})

test('shows a final message when the displayed version is closed', async () => {
  worker.use(
    formChallenge,
    http.post('/forms/submit', () => new HttpResponse(null, { status: 410 })),
  )
  const onComplete = vi.fn<() => void>()
  renderForm(
    { title: 'Sign up', email: true },
    { format: 'popup', mount: document.body },
    { origin: window.location.origin, key: 'ck_public_form', id: '51', version: '82', onComplete },
  )
  const dialog = page.getByRole('dialog', { name: 'Sign up' })
  await dialog.getByLabelText('Email').fill('visitor@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect
    .element(dialog.getByRole('alert'))
    .toHaveTextContent('This form is no longer accepting submissions.')
  await expect.element(dialog.getByLabelText('Email')).toHaveValue('visitor@example.com')
  await expect.element(dialog.getByRole('button', { name: 'Submit' })).toBeDisabled()
  expect(onComplete).not.toHaveBeenCalled()
  await dialog.getByRole('button', { name: 'Close' }).click()
})
