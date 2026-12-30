import { Button, Paper, Stack, Textarea, TextInput } from '@mantine/core'
import type { PaperProps } from '@mantine/core'
import { createUsePuck } from '@puckeditor/core'
import type { SlotComponent } from '@puckeditor/core'
import { FormBlockView } from '@sphericon/analytics/form-blocks'
import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { h, render } from 'preact'
import { useContext, useEffect, useLayoutEffect, useRef } from 'react'
import type { ChangeEvent, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteOnsiteFormFormat } from '../../generated/site-orval/models.ts'
import { CanvasFieldError, CanvasFormat, CanvasStep } from './document.ts'

const useCanvas = createUsePuck()

export function BlockInput({
  label,
  name,
  value,
  onChange,
  readOnly,
  multiline,
}: {
  label: string
  name: string
  value: string
  onChange: (value: string) => void
  readOnly?: boolean | undefined
  multiline: boolean
}) {
  const blockId = useCanvas((state) => {
    const block: { props: { id: string } } | null = state.selectedItem
    return block?.props.id
  })
  const fieldError = useContext(CanvasFieldError)
  const error = blockId === undefined ? undefined : fieldError(blockId, name)
  const Input = multiline ? Textarea : TextInput
  return (
    <Input
      label={label}
      value={value}
      readOnly={readOnly ?? false}
      error={error && <span role="alert">{error}</span>}
      onChange={(event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
        onChange(event.currentTarget.value)
      }
    />
  )
}

export function CanvasLeaf({ block }: { block: FormBlock }) {
  const ref = useRef<HTMLDivElement>(null)
  // Preact diffs each new block into the tree it drew before, which is taken down with the leaf.
  useEffect(() => {
    const mount = ref.current
    return () => {
      if (mount) {
        render(null, mount)
      }
    }
  }, [])
  useEffect(() => {
    if (ref.current) {
      render(h(FormBlockView, { block }), ref.current)
    }
  }, [block])
  // Puck handles selecting and moving blocks. The canvas controls are only visual.
  return <div ref={ref} inert />
}

// The box the tracker draws a format in (packages/analytics/src/formPopup.ts): a popup over the
// middle of the page, a slide-in at its corner, a bar across it and an embedded form inside it.
const shapes = {
  popup: { maw: 480, mx: 'auto', shadow: 'xl', withBorder: true, radius: 'md' },
  'slide-in': { maw: 320, ml: 'auto', shadow: 'xl', withBorder: true, radius: 'md' },
  bar: { w: '100%', shadow: 'sm', withBorder: true, radius: 0 },
  embedded: { w: '100%', withBorder: true, radius: 0 },
} satisfies Record<SiteOnsiteFormFormat, PaperProps>

export function FormCanvas({
  capture: Capture,
  success: Success,
  theme,
}: {
  theme: FormDocument['root']['props']['theme']
  capture: SlotComponent
  success: SlotComponent
}) {
  const step = useContext(CanvasStep)
  const format = useContext(CanvasFormat)
  const { t } = useTranslation()
  return (
    <Paper
      {...shapes[format]}
      bg={theme.background}
      c={theme.text}
      p="lg"
      component="section"
      data-format={format}
    >
      <Stack gap="xs">
        <div hidden={step !== 'capture'}>
          <Capture />
        </div>
        <div hidden={step !== 'success'}>
          <Success />
        </div>
        <Button variant="default" w="fit-content" disabled>
          {t(($) => $.actions.close)}
        </Button>
      </Stack>
    </Paper>
  )
}

// Puck's iframe override runs in the canvas document, where it can name the outer frame.
export function CanvasFrame({ document, children }: { document?: Document; children: ReactNode }) {
  const { t } = useTranslation()
  const title = t(($) => $.onsiteForms.canvas)
  useEffect(() => {
    document?.defaultView?.frameElement?.setAttribute('title', title)
  }, [document, title])
  return <div>{children}</div>
}

// Supply the missing accessibility attributes on Puck 0.24’s canvas controls.
export function CanvasChrome({ children }: { children: ReactNode }) {
  const root = useRef<HTMLDivElement>(null)
  const { t } = useTranslation()
  const zoomLabel = t(($) => $.onsiteForms.zoom)
  useLayoutEffect(() => {
    const container = root.current
    if (!container) {
      return undefined
    }
    const labelControls = () => {
      container
        .querySelector('[data-puck-viewport-controls] select')
        ?.setAttribute('aria-label', zoomLabel)
      container.querySelector('nav > ul')?.setAttribute('tabindex', '0')
      container.querySelector('span[aria-label="loading"]')?.setAttribute('role', 'status')
    }
    labelControls()
    const observer = new MutationObserver(labelControls)
    observer.observe(container, { childList: true, subtree: true })
    return () => observer.disconnect()
  }, [zoomLabel])
  return <div ref={root}>{children}</div>
}
