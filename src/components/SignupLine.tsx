import { Anchor } from '@mantine/core'
import Markdown from 'react-markdown'
import type { Components } from 'react-markdown'

const components: Components = {
  a: ({ href, children }) => (
    <Anchor href={href} target="_blank" rel="noreferrer" inherit>
      {children}
    </Anchor>
  ),
}

// SignupLine is a Sign-up item's line as people see it (ADR 0407): text with the operator's own
// links, each opened in a new tab, so a form half filled in stays. The server saves nothing but text
// and https links; any other Markdown, in the preview of one not saved yet, shows as its text alone.
// The paragraph Markdown makes of the line is unwrapped too: what holds the line, a label or a cell, is
// the paragraph.
export function SignupLine({ line }: { line: string }) {
  return (
    <Markdown allowedElements={['a']} unwrapDisallowed components={components}>
      {line}
    </Markdown>
  )
}

// SignupLineText is the line's words without its links, for a row that is a link itself.
export function SignupLineText({ line }: { line: string }) {
  return (
    <Markdown allowedElements={[]} unwrapDisallowed>
      {line}
    </Markdown>
  )
}
