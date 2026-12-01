import { Code } from '@mantine/core'
import type { CodeProps } from '@mantine/core'

// CodeBlock is the block of code of every page: a payload, a snippet to copy, a record to add. A
// long line scrolls it sideways, and a scrolling region that holds nothing focusable is reachable
// by keyboard only when it takes focus itself (WCAG 2.1.1, axe's scrollable-region-focusable).
export function CodeBlock(props: Omit<CodeProps, 'block'>) {
  return <Code {...props} block tabIndex={0} />
}
