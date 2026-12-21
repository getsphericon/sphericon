import {
  MaxPerDay as zMaxPerDay,
  MaxPerSecond as zMaxPerSecond,
} from '../../generated/site-orval/forms.ts'
import { boundsOf } from '../../utils/bounds.ts'

// The contract's bounds (TypeSpec -> zod) are the single source for the inputs' range.
export const PER_SECOND = boundsOf(zMaxPerSecond)
export const PER_DAY = boundsOf(zMaxPerDay)
