import { Button, Stack } from '@mantine/core'
import type { SlotComponent } from '@puckeditor/core'
import { FormBlockView } from '@sphericon/analytics/form-blocks'
import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { h, render } from 'preact'
import { useContext, useEffect, useLayoutEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CanvasStep } from './document.ts'

export function CanvasLeaf({ block }: { block: FormBlock }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const mount = ref.current
    if (!mount) {
      return undefined
    }
    render(h(FormBlockView, { block }), mount)
    return () => render(null, mount)
  }, [block])
  // Puck handles selecting and moving blocks. The canvas controls are only visual.
  return <div ref={ref} inert />
}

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
  const { t } = useTranslation()
  return (
    <Stack bg={theme.background} c={theme.text} p="lg" gap="xs" component="section">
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
