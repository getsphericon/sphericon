import { createShikiAdapter } from '@mantine/code-highlight'

// Shiki highlights every CodeHighlight, the adapter Mantine recommends; until it has loaded, a block
// shows its code as plain text. Its themes are Mantine's own, so it follows the color scheme.
async function loadShiki() {
  const { createHighlighter } = await import('shiki')
  return createHighlighter({ langs: [], themes: [] })
}

// A language's grammar loads the first time a block in it is shown, not with the highlighter.
export const codeHighlightAdapter = createShikiAdapter(loadShiki, {
  resolveLanguage: (language) => language,
})
