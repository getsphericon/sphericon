import { Box, Button, Group, Stack, Text } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

// What the frame may fetch until a Member shows the images: inline styles and data: images, and
// nothing from a server, so an image, a CSS background, a stylesheet or a font of the message
// tells no one that it was opened (ADR 0132).
const POLICY = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'">`

const DOCTYPE = /^\s*<!doctype[^>]*>/i

// The message with the policy first in its head. A doctype stays before it, or the message would
// render in quirks mode; the parser puts a meta that opens the document into the head.
function withoutRemoteContent(html: string): string {
  const doctype = DOCTYPE.exec(html)?.[0] ?? ''
  return doctype + POLICY + html.slice(doctype.length)
}

// An email's HTML, whose content someone outside the Workspace may have written, in a frame that
// runs no script and loads nothing from a server until a Member shows the images. Every `srcDoc`
// is this frame's: the ast-grep rule `remote-image-loads-on-click` refuses any other.
export function MessageFrame({ html, title }: { html: string; title: string }) {
  const { t } = useTranslation()
  const [shown, setShown] = useState(false)
  return (
    <Stack gap="xs">
      {shown ? null : (
        <Group justify="space-between" wrap="nowrap">
          <Text size="sm" c="dimmed">
            {t(($) => $.remoteImages.hidden)}
          </Text>
          <Button variant="default" size="xs" onClick={() => setShown(true)}>
            {t(($) => $.remoteImages.show)}
          </Button>
        </Group>
      )}
      {/* sandbox="" grants nothing: no scripts, no same-origin, no forms. */}
      <Box
        component="iframe"
        title={title}
        srcDoc={shown ? html : withoutRemoteContent(html)}
        sandbox=""
        w="100%"
        h={600}
        bg="white"
        bd="1px solid var(--mantine-color-default-border)"
      />
    </Stack>
  )
}
