import { queryOptions, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { QueryBoundary } from './QueryBoundary.tsx'

// A load that fails the first time it is asked and succeeds after that. `answers` keeps what each
// load answered, in order.
function failingOnce() {
  const answers: string[] = []
  return {
    answers,
    load: async () => {
      const answer = answers.includes('boom') ? 'loaded' : 'boom'
      answers.push(answer)
      // Settled a tick later, as a request is.
      await Promise.resolve()
      if (answer === 'boom') {
        throw new Error('boom')
      }
      return answer
    },
  }
}

function Loaded({ load }: { load: () => Promise<string> }) {
  const { data } = useSuspenseQuery(queryOptions({ queryKey: ['boundary-test'], queryFn: load }))
  return <p>{data}</p>
}

// The test's own controls: no user reads them, so they are not translated.
const TOGGLE = 'Toggle'
const LOADING = 'Loading'

function Toggled({ load }: { load: () => Promise<string> }) {
  const [shown, setShown] = useState(true)
  return (
    <>
      <button type="button" onClick={() => setShown((value) => !value)}>
        {TOGGLE}
      </button>
      {shown ? (
        <QueryBoundary fallback={<p>{LOADING}</p>} errorTitle="Failed to load">
          <Loaded load={load} />
        </QueryBoundary>
      ) : null}
    </>
  )
}

test('a failed load shows the alert, and the retry fetches it again', async () => {
  const source = failingOnce()
  const screen = await renderWithProviders(<Toggled load={source.load} />)

  await expect.element(screen.getByText('Failed to load').first()).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Try again' }).click()

  await expect.element(screen.getByText('loaded')).toBeInTheDocument()
  const answers = source.answers
  expect(answers).toEqual(['boom', 'loaded'])
})

test('a failure still cached is fetched again when the boundary is shown again', async () => {
  const source = failingOnce()
  const screen = await renderWithProviders(<Toggled load={source.load} />)
  await expect.element(screen.getByText('Failed to load').first()).toBeInTheDocument()

  await screen.getByRole('button', { name: 'Toggle' }).click()
  await screen.getByRole('button', { name: 'Toggle' }).click()

  await expect.element(screen.getByText('loaded')).toBeInTheDocument()
  const answers = source.answers
  expect(answers).toEqual(['boom', 'loaded'])
})
