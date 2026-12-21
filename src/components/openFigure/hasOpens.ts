import type { OpenCount } from '../../generated/site-orval/models.ts'

// hasOpens tells whether an open count is above zero. A rate over opened, as click-to-open is, has
// no earlier value to change from when the period before opened nothing.
export function hasOpens(figure: OpenCount): boolean {
  return figure.value > 0
}
