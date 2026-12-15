import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSitePublicUnsubscribesPerform } from '../generated/site/msw.gen.ts'
import { Route as unsubscribeRoute } from '../routes/unsubscribe.tsx'
import { Route as doneRoute } from '../routes/unsubscribed.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { problem } from '../test/problem.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { Unsubscribe } from './unsubscribe.tsx'
import { UnsubscribedPage } from './unsubscribed.tsx'

// The route's search requires the link's token; the page itself takes it as a prop.
const mount = {
  ...withSearch(routeMount(unsubscribeRoute), { token: 'tok-1' }),
  destinations: [{ route: doneRoute, ui: <UnsubscribedPage /> }],
}

test('pressing Unsubscribe performs the opt-out through the contract and offers unsubscribe-all', async () => {
  const calls: string[] = []
  worker.use(
    handleSitePublicUnsubscribesPerform(({ params }) => {
      calls.push(`performed ${params.token}`)
      return HttpResponse.json({ test: false })
    }),
  )
  const { screen, router } = await renderWithRouter(
    <Unsubscribe token="tok-1" all="https://app.example/e/u/everything" />,
    mount,
  )

  await screen.getByRole('button', { name: 'Unsubscribe' }).click()

  await expect
    .element(screen.getByText('You will no longer receive these emails'))
    .toBeInTheDocument()
  await expectAccessible()
  expect(router.state.location.pathname).toBe(doneRoute.to)
  expect(router.state.location.search).toEqual({ all: 'https://app.example/e/u/everything' })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  expect(calls).toEqual(['performed tok-1'])
})

test('shows the error state when the token is rejected', async () => {
  worker.use(handleSitePublicUnsubscribesPerform(() => problem(400, { code: 'invalid_reference' })))
  const { screen } = await renderWithRouter(<Unsubscribe token="tok-1" />, mount)

  await screen.getByRole('button', { name: 'Unsubscribe' }).click()

  await expect.element(screen.getByText('Unsubscribe failed')).toBeInTheDocument()
})

test("a text's link speaks of text messages, a Telegram message's of Telegram messages", async () => {
  worker.use(handleSitePublicUnsubscribesPerform(() => HttpResponse.json({ test: false })))
  const { screen } = await renderWithRouter(<Unsubscribe token="tok-1" channel="sms" />, mount)

  await expect
    .element(screen.getByText('Press the button below to stop receiving text messages from us'))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Unsubscribe' }).click()
  await expect
    .element(screen.getByText('You will no longer receive text messages from us'))
    .toBeInTheDocument()
})

test("a Telegram message's link offers to leave all Telegram messages", async () => {
  worker.use(handleSitePublicUnsubscribesPerform(() => HttpResponse.json({ test: false })))
  const { screen } = await renderWithRouter(
    <Unsubscribe token="tok-1" all="https://app.example/e/u/everything" channel="telegram" />,
    mount,
  )

  await screen.getByRole('button', { name: 'Unsubscribe' }).click()

  await expect
    .element(screen.getByText('You will no longer receive these Telegram messages'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Unsubscribe from all Telegram messages' }))
    .toHaveAttribute('href', 'https://app.example/e/u/everything')
})

test('the page of a test link says nothing was changed and offers no confirm button', async () => {
  const { screen } = await renderWithRouter(<Unsubscribe token="tok-1" test />, mount)

  await expect
    .element(
      screen.getByText('This was a test link. Nothing was changed and no one was unsubscribed.'),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Unsubscribe' })).not.toBeInTheDocument()
  await expectAccessible()
})
