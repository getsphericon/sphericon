import { expect, test } from 'vitest'

import { changeFrom, formatChange, formatPointChange, pointsChange, shareChange } from './change.ts'

test('a change is a share of the previous period', () => {
  const grew = changeFrom(6, 4)
  const fell = changeFrom(1, 4)
  const gone = changeFrom(0, 4)

  expect(grew).toBe(0.5)
  expect(fell).toBe(-0.75)
  expect(gone).toBe(-1)
})

test('a rise from a negative figure is a rise', () => {
  const lessRefunded = changeFrom(-500, -1000)
  const intoProfit = changeFrom(1000, -1000)
  const moreRefunded = changeFrom(-2000, -1000)

  expect(lessRefunded).toBe(0.5)
  expect(intoProfit).toBe(2)
  expect(moreRefunded).toBe(-1)
})

test('a change from a period with none has no share', () => {
  const fromNone = changeFrom(3, 0)

  expect(fromNone).toBeNull()
})

test('a change is shown with its sign, and no change without one', () => {
  const up = formatChange(6, 4, 'en')
  const down = formatChange(4, 5, 'en')
  const flat = formatChange(4, 4, 'en')
  const fromNone = formatChange(4, 0, 'en')

  expect(up).toBe('+50%')
  expect(down).toBe('-20%')
  expect(flat).toBe('0%')
  expect(fromNone).toBeNull()
})

test('a rate changes by the points between the two rates, not by a share of the earlier one', () => {
  const up = formatPointChange(0.3, 0.2, 'en')
  const down = formatPointChange(0.25, 0.5, 'en')
  const fromNone = formatPointChange(0.05, 0, 'en')
  const flat = formatPointChange(0.4, 0.4, 'en')
  const fraction = formatPointChange(0.256, 0.25, 'en')

  expect(up).toBe('+10')
  expect(down).toBe('-25')
  expect(fromNone).toBe('+5')
  expect(flat).toBe('0')
  expect(fraction).toBe('+0.6')
})

test('a change shown as a Stat.Diff keeps its sign and is rounded to what is displayed', () => {
  const up = shareChange(6, 4)
  const flat = shareChange(4, 4)
  const tiny = shareChange(100001, 100000)
  const fromNone = shareChange(4, 0)
  const points = pointsChange(0.3, 0.2)
  const tinyPoints = pointsChange(0.40004, 0.4)

  expect(up).toEqual({ value: 0.5, points: false })
  expect(flat).toEqual({ value: 0, points: false })
  expect(tiny).toEqual({ value: 0, points: false })
  expect(fromNone).toBeNull()
  expect(points).toEqual({ value: 10, points: true })
  expect(tinyPoints).toEqual({ value: 0, points: true })
})
