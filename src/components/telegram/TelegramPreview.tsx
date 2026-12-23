import { Blockquote, Code, Image, Paper, Stack, Text } from '@mantine/core'
import { findLinks } from '@sphericon/message-links'
import type { ReactNode } from 'react'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { completeButtons } from '../../utils/telegramContent.ts'
import { CodeBlock } from '../CodeBlock.tsx'

function span(key: string, children: ReactNode[], props: Record<string, unknown>) {
  return (
    <Text key={key} component="span" inherit {...props}>
      {children}
    </Text>
  )
}

// What the preview does with each tag Telegram keeps; the rest is dropped as the server does.
function element(tag: string, key: string, children: ReactNode[]): ReactNode {
  switch (tag) {
    case 'b':
    case 'strong':
      return span(key, children, { fw: 700 })
    case 'i':
    case 'em':
      return span(key, children, { fs: 'italic' })
    case 'u':
    case 'ins':
      return span(key, children, { td: 'underline' })
    case 's':
    case 'strike':
    case 'del':
      return span(key, children, { td: 'line-through' })
    case 'a':
      // A link is shown as one, never followed from the preview.
      return span(key, children, { c: 'blue', td: 'underline' })
    case 'code':
      return <Code key={key}>{children}</Code>
    case 'pre':
      return <CodeBlock key={key}>{children}</CodeBlock>
    case 'blockquote':
      return <Blockquote key={key}>{children}</Blockquote>
    case 'tg-spoiler':
      return span(key, children, { bg: 'gray.7', c: 'gray.7' })
    default:
      return children
  }
}

function textNodes(text: string, key: string): ReactNode[] {
  const out: ReactNode[] = []
  for (const [i, line] of text.split('\n').entries()) {
    if (i > 0) {
      out.push(<br key={`${key}.${i}`} />)
    }
    out.push(line)
  }
  return out
}

function toNodes(parent: Node, prefix: string): ReactNode[] {
  const out: ReactNode[] = []
  for (const [i, node] of [...parent.childNodes].entries()) {
    const key = `${prefix}.${i}`
    if (node.nodeType === Node.TEXT_NODE) {
      out.push(...textNodes(node.textContent ?? '', key))
    } else if (node instanceof Element) {
      const tag = node.tagName.toLowerCase()
      if (tag === 'br') {
        out.push(<br key={key} />)
      } else if (tag !== 'script' && tag !== 'style') {
        out.push(element(tag, key, toNodes(node, key)))
      }
    }
  }
  return out
}

function webHost(href: string): string | null {
  const url = URL.parse(href)
  return url && (url.protocol === 'http:' || url.protocol === 'https:') ? url.host : null
}

// Follow telegramrender.Links in reading order. An anchor contributes its href only.
function firstLinkHost(parent: Element): string | null {
  for (const node of parent.childNodes) {
    if (node.nodeType === Node.TEXT_NODE) {
      for (const link of findLinks(node.textContent ?? '')) {
        const host = webHost(link)
        if (host) {
          return host
        }
      }
    } else if (
      node instanceof Element &&
      !node.matches('code, pre, script, style, template, head, title')
    ) {
      const host =
        node.localName === 'a' ? webHost(node.getAttribute('href') ?? '') : firstLinkHost(node)
      if (host) {
        return host
      }
    }
  }
  return null
}

// TelegramPreview approximates the message's bubble for the text it is given, as it is (the server
// renders a Preview's merge tags: TelegramContentPreview; a report shows them as written): the
// allowed formatting applied, the image above, the first link's preview under the text while it
// is on (where Telegram draws the page's card), and the buttons below, one per row, the unsubscribe
// button last as the bot sends it. It is a figure named as the Preview is titled.
export function TelegramPreview({ content }: { content: TelegramContentValue }) {
  const { t } = useTranslation()
  const { nodes, link } = useMemo(() => {
    const doc = new DOMParser().parseFromString(`<body>${content.text}</body>`, 'text/html')
    return { nodes: toNodes(doc.body, 'p'), link: firstLinkHost(doc.body) }
  }, [content.text])
  const buttons = completeButtons(content.buttons)
  // Telegram previews the first link of a text message; a photo's caption has no preview.
  const linkPreview = content.linkPreview && content.imageUrl.trim() === '' ? link : null

  return (
    <Stack
      component="figure"
      m={0}
      gap={4}
      maw={360}
      aria-label={t(($) => $.messageEditor.previewTitle)}
    >
      <Paper withBorder radius="md" p="sm" bg="var(--mantine-color-blue-light)">
        {content.imageUrl.trim() === '' ? null : (
          <Image src={content.imageUrl} alt="" radius="sm" mb="xs" />
        )}
        <Text size="sm">{nodes}</Text>
        {linkPreview === null ? null : (
          <Paper withBorder radius="sm" p="xs" mt="xs">
            <Text size="xs" variant="strong">
              {linkPreview}
            </Text>
            <Text size="xs">{t(($) => $.telegramEditor.linkPreviewCard)}</Text>
          </Paper>
        )}
      </Paper>
      {[...buttons.map((b) => b.label), content.unsubscribeButton]
        .filter((label) => label !== '')
        .map((label, i) => (
          // oxlint-disable-next-line react/no-array-index-key -- the labels are only read, in their order, and two may be alike
          <Paper key={i} withBorder radius="sm" py={4} px="sm" ta="center">
            <Text size="sm" c="blue">
              {label}
            </Text>
          </Paper>
        ))}
    </Stack>
  )
}
