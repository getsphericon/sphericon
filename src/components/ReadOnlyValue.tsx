import { HighlightedCode } from './HighlightedCode.tsx'

// ReadOnlyValue is a value to copy, in HighlightedCode: selectable, with its copy button
// inside the block, named apart from the buttons of the other blocks. CodeHighlight keeps each
// line on one line and scrolls sideways, but a DKIM key has no spaces and the agent prompt is
// prose, so its code wraps instead, anywhere if it must: the one style it takes no prop for.
export function ReadOnlyValue({ value, copyLabel }: { value: string; copyLabel: string }) {
  return (
    <HighlightedCode
      code={value}
      copyLabel={copyLabel}
      styles={{ code: { whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' } }}
    />
  )
}
