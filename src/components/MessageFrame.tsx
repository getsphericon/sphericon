import { Button, Group, Paper, Stack, Text } from '@mantine/core'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

// What the frame may fetch until a Member shows the images: inline styles and data: images, and
// nothing from a server, so an image, a CSS background, a stylesheet or a font of the message
// tells no one that it was opened (ADR 0132).
const POLICY = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'">`

const DOCTYPE = /^\s*<!doctype[^>]*>/i

// The message with the policy first in its head. A doctype stays before it, or the message would
// render in quirks mode; the parser puts a meta that opens the document into the head.
function frameDocument(html: string, shown: boolean): string {
  const doctype = DOCTYPE.exec(html)?.[0] ?? ''
  const sizing = '<meta name="responsive-embedded-sizing" content="allow-origins=*">'
  return doctype + (shown ? '' : POLICY) + sizing + html.slice(doctype.length)
}

const loadsFromServer = (value: string | null) =>
  Boolean(value?.trim() && !/^\s*data:/i.test(value))

// Inspect an inert template so checking the notice never loads a resource. The frame's CSP
// enforces the policy independently of whether there is anything to show in the toolbar.
function hasRemoteContent(html: string): boolean {
  const template = document.createElement('template')
  template.innerHTML = html
  const content = template.content
  if (content.querySelector('[srcset], link[rel~="stylesheet"][href], svg image')) {
    return true
  }
  return (
    [...content.querySelectorAll('[src], [background], [poster]')].some((node) =>
      ['src', 'background', 'poster'].some((attr) => loadsFromServer(node.getAttribute(attr))),
    ) ||
    [...content.querySelectorAll('style, [style]')].some((node) =>
      /url\s*\(|@import|image-set\s*\(/i.test(node.getAttribute('style') ?? node.textContent),
    )
  )
}

// An email's HTML, whose content someone outside the Workspace may have written, in a frame that
// runs no script and loads nothing from a server until a Member shows the images. Every `srcDoc`
// is this frame's: the ast-grep rule `remote-image-loads-on-click` refuses any other.
export function MessageFrame({ html, title }: { html: string; title: string }) {
  const { t } = useTranslation()
  const [shownHtml, setShownHtml] = useState<string | null>(null)
  const shown = shownHtml === html
  const hasResources = useMemo(() => hasRemoteContent(html), [html])
  return (
    <Stack gap="xs">
      {!shown && hasResources ? (
        <Group gap="xs">
          <Text size="sm">{t(($) => $.remoteImages.hidden)}</Text>
          <Button size="compact-sm" variant="default" onClick={() => setShownHtml(html)}>
            {t(($) => $.remoteImages.show)}
          </Button>
        </Group>
      ) : null}
      {/* sandbox="" grants nothing: no scripts, no same-origin, no forms. */}
      <Paper
        component="iframe"
        title={title}
        srcDoc={frameDocument(html, shown)}
        sandbox=""
        w="100%"
        mah={600}
        styles={{ root: { frameSizing: 'content-height' } }}
        bg="white"
        withBorder
        radius={0}
      />
    </Stack>
  )
}
