import { expect, test } from 'vitest'

import type { PathComparison } from '../generated/site/types.gen.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { PathComparisonFigure, PathComparisonMark } from './PathComparisonFigure.tsx'

const SIDE = { count: 400, successes: 40, value: 0.1 }

function comparison(overrides: Partial<PathComparison>): PathComparison {
  return {
    figure: 'goal_rate',
    control: { pathId: 'control', ...SIDE },
    path: { pathId: 'variant', ...SIDE },
    difference: 0.006,
    lower: -0.02,
    upper: 0.032,
    status: 'not_significant',
    ...overrides,
  }
}

test('says a comparison is collecting, with the estimate it already has', async () => {
  const screen = await renderWithProviders(
    <PathComparisonFigure comparison={comparison({ status: 'collecting' })} />,
  )

  await expect.element(screen.getByText('Collecting')).toBeInTheDocument()
  await expect.element(screen.getByText('+0.6 points')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('img', { name: '95% interval -2 to +3.2 points' }))
    .toBeInTheDocument()
})

test('says a difference whose interval holds zero is not significant, with no direction', async () => {
  const screen = await renderWithProviders(<PathComparisonFigure comparison={comparison({})} />)

  await expect.element(screen.getByText('Not significant')).toBeInTheDocument()
  await expect.element(screen.getByText('Better')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Worse')).not.toBeInTheDocument()
})

test('marks a significantly better path', async () => {
  const screen = await renderWithProviders(
    <PathComparisonFigure
      comparison={comparison({
        status: 'significant',
        direction: 'better',
        difference: 0.2,
        lower: 0.1,
        upper: 0.3,
      })}
    />,
  )

  await expect.element(screen.getByText('Better')).toBeInTheDocument()
  await expect.element(screen.getByText('+20 points')).toBeInTheDocument()
})

test('marks a significantly worse path', async () => {
  const screen = await renderWithProviders(
    <PathComparisonFigure
      comparison={comparison({
        status: 'significant',
        direction: 'worse',
        difference: -0.2,
        lower: -0.3,
        upper: -0.1,
      })}
    />,
  )

  await expect.element(screen.getByText('Worse')).toBeInTheDocument()
  await expect.element(screen.getByText('-20 points')).toBeInTheDocument()
})

test('draws no interval while its bounds are absent', async () => {
  const screen = await renderWithProviders(
    <PathComparisonFigure
      comparison={{
        figure: 'goal_rate',
        control: { pathId: 'control', ...SIDE },
        path: { pathId: 'variant', ...SIDE },
        difference: 0.006,
        status: 'collecting',
      }}
    />,
  )

  await expect.element(screen.getByRole('img', { name: 'No interval yet' })).toBeInTheDocument()
})

test('shows the canvas mark only once the difference is significant', async () => {
  const quiet = await renderWithProviders(<PathComparisonMark comparison={comparison({})} />)
  await expect.element(quiet.getByText('Better')).not.toBeInTheDocument()

  const marked = await renderWithProviders(
    <PathComparisonMark comparison={comparison({ status: 'significant', direction: 'better' })} />,
  )
  await expect.element(marked.getByText('Better')).toBeInTheDocument()
})

test('shows a Revenue per recipient difference as money in the Reporting currency', async () => {
  const screen = await renderWithProviders(
    <PathComparisonFigure
      currency="USD"
      comparison={comparison({
        figure: 'revenue_per_recipient',
        status: 'significant',
        direction: 'better',
        difference: 1090,
        lower: 400,
        upper: 1780,
      })}
    />,
  )

  await expect.element(screen.getByText('$10.90 per recipient')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('img', { name: '95% interval $4.00 to $17.80 per recipient' }))
    .toBeInTheDocument()
})
