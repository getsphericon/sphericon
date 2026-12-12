// What the count and window inputs of the Event and Order editors share.

// The least a number the contract takes, as the input's min.
export function least(min: number | null): { min?: number } {
  return min === null ? {} : { min }
}

// A count or a window holds a few digits: the inputs keep to them, so the units sit beside.
export const NUMBER_WIDTH = 72

// A typed number, or nothing for a cleared input.
export function typed(input: unknown): number | undefined {
  return typeof input === 'number' ? input : undefined
}
