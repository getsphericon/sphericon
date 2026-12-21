import { Progress } from '@mantine/core'

import type { OpenRate } from '../../generated/site-orval/models.ts'

// An open rate drawn as a bar beside its value. The bar is striped, apart from the plain bars of
// the other rates: its figure has low confidence (ADR 0189). It repeats the value beside it, which
// carries the mark and its explanation, so it is hidden from assistive technology.
export function OpenFigureBar({ figure }: { figure: OpenRate }) {
  return <Progress value={figure.value * 100} size="sm" striped color="grape" aria-hidden />
}
