import { h, render } from 'preact'

import type { FormSubmission } from './formSubmit.ts'
import { FormView } from './formView.tsx'
import type { FormContent, SiteOnsiteFormFormat } from './generated/forms/types.gen.ts'

const sheets = new WeakMap<Document, CSSStyleSheet>()

function sheetFor(doc: Document): CSSStyleSheet {
  const existing = sheets.get(doc)
  if (existing) {
    return existing
  }
  const Sheet = doc.defaultView?.CSSStyleSheet ?? CSSStyleSheet
  const sheet = new Sheet()
  sheet.replaceSync(`
    :host { all: initial; color-scheme: light dark; }
    dialog { font: 16px/1.5 system-ui, sans-serif; }
    dialog[data-format="slide-in"] { position: fixed; inset: auto 16px 16px auto; margin: 0; }
    dialog[data-format="bar"] { position: fixed; inset: 0 0 auto; width: auto; margin: 0; }
    dialog[data-format="embedded"] { position: static; margin: 0; }
    [data-teaser] { position: fixed; inset: auto 16px 16px auto; }
  `)
  sheets.set(doc, sheet)
  return sheet
}

export function renderForm(
  content: FormContent,
  {
    format,
    mount,
    teaser,
    canOpen,
  }: {
    format: SiteOnsiteFormFormat
    mount: HTMLElement
    teaser?: boolean
    canOpen?: () => boolean
  },
  submission: FormSubmission,
): HTMLDialogElement {
  const doc = mount.ownerDocument
  const host = doc.createElement('div')
  const shadow = host.attachShadow({ mode: 'open' })
  shadow.adoptedStyleSheets = [sheetFor(doc)]
  const dialog = doc.createElement('dialog')
  dialog.setAttribute('aria-label', content.title)
  dialog.dataset.format = format
  shadow.append(dialog)
  render(h(FormView, { content, submission, close: () => dialog.close() }), dialog)
  dialog.addEventListener(
    'close',
    () => {
      render(null, dialog)
      host.remove()
    },
    { once: true },
  )
  mount.append(host)
  const open = () => {
    dialog.dataset.presented = 'true'
    if (format === 'popup') {
      dialog.showModal()
    } else {
      dialog.show()
    }
  }
  if (teaser) {
    const button = doc.createElement('button')
    button.type = 'button'
    button.dataset.teaser = ''
    button.textContent = content.title
    button.addEventListener(
      'click',
      () => {
        button.remove()
        if (canOpen?.()) {
          open()
        } else {
          dialog.dispatchEvent(new Event('close'))
        }
      },
      { once: true },
    )
    shadow.append(button)
  } else {
    open()
  }
  return dialog
}
