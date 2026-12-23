import {
  CodeHighlight,
  CodeHighlightAdapterProvider,
  createShikiAdapter,
} from '@mantine/code-highlight'
import type { CodeHighlightProps } from '@mantine/code-highlight'

// Shiki highlights every CodeHighlight, the adapter Mantine recommends; until it has loaded, a block
// shows its code as plain text. Its themes are Mantine's own, so it follows the color scheme. The
// JavaScript regex engine replaces the default Oniguruma WASM one, so onig.wasm is not shipped: it
// tokenised every sample of the app (bash, html, http, js and the seven SDK languages) identically.
// Every block asks for Shiki's one highlighter: each has an adapter provider of its own.
async function loadShiki() {
  const { getSingletonHighlighter, createJavaScriptRegexEngine } = await import('shiki')
  return getSingletonHighlighter({ langs: [], themes: [], engine: createJavaScriptRegexEngine() })
}

// A language's grammar loads the first time a block in it is shown, not with the highlighter.
const codeHighlightAdapter = createShikiAdapter(loadShiki, {
  resolveLanguage: (language) => language,
})

// HighlightedCode is Mantine's CodeHighlight under the adapter provider, so shiki and its WASM load
// on the pages that show a block of code, not with the app.
export function HighlightedCode(props: CodeHighlightProps) {
  return (
    <CodeHighlightAdapterProvider adapter={codeHighlightAdapter}>
      <CodeHighlight {...props} />
    </CodeHighlightAdapterProvider>
  )
}
