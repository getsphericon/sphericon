import { h, render } from 'preact'

import type { FormDocument } from './formBlocks.tsx'
import { browserPhrases } from './formPhrases.ts'
import { createFilling } from './formSubmit.ts'
import type { FormSubmission } from './formSubmit.ts'
import { FormView } from './formView.tsx'
import type { SiteOnsiteFormFormat } from './generated/forms/models.ts'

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
    dialog { font: 16px/1.5 system-ui, sans-serif; background: var(--sph-background); color: var(--sph-text); }
    form > label { display: block; margin-block: 8px; }
    label > input:not([type="checkbox"]) { display: block; font: inherit; }
    img { max-width: 100%; height: auto; }
    .form-extra { position: absolute; left: -10000px; }
    .form-url-button { display: inline-block; padding: 2px 8px; }
    .form-url-button, button[type="submit"] { background: var(--sph-accent); color: var(--sph-accent-text); }
    /* What is fixed to the window stands over the site's own header: a dialog shown without its modal
       state takes no place in the top layer. */
    dialog[data-format="slide-in"] { position: fixed; inset: auto 16px 16px auto; margin: 0; z-index: 2147483647; }
    dialog[data-format="bar"] { position: fixed; inset: 0 0 auto; width: auto; margin: 0; z-index: 2147483647; }
    dialog[data-format="embedded"] { position: static; margin: 0; }
    [data-teaser] { position: fixed; inset: auto 16px 16px auto; z-index: 2147483647; }
  `)
  sheets.set(doc, sheet)
  return sheet
}

export function renderForm(
  content: FormDocument,
  {
    format: requested,
    mount,
    onTeaserClick,
    onOpen,
  }: {
    format: SiteOnsiteFormFormat
    mount: HTMLElement
    /** Puts a Teaser before the form. It stays on the page until its one click is answered. */
    onTeaserClick?: ((answer: (opens: boolean) => void) => void) | undefined
    onOpen?: () => void
  },
  submission: FormSubmission,
): HTMLDialogElement {
  // A preview has no placement on the page, so it shows an embedded form as a popup.
  const format = submission.preview && requested === 'embedded' ? 'popup' : requested
  const doc = mount.ownerDocument
  const host = doc.createElement('div')
  const shadow = host.attachShadow({ mode: 'open' })
  shadow.adoptedStyleSheets = [sheetFor(doc)]
  const dialog = doc.createElement('dialog')
  const { capture, theme } = content.root.props
  const heading = capture.find((block) => block.type === 'Heading')
  const label = heading?.props.text ?? browserPhrases().form
  dialog.setAttribute('aria-label', label)
  dialog.style.setProperty('--sph-background', theme.background)
  dialog.style.setProperty('--sph-text', theme.text)
  dialog.style.setProperty('--sph-accent', theme.accent)
  dialog.style.setProperty('--sph-accent-text', theme.accentText)
  dialog.dataset.format = format
  shadow.append(dialog)
  const filling = submission.preview ? undefined : createFilling(submission)
  render(h(FormView, { content, submission, filling, close: () => dialog.close() }), dialog)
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
    if (format === 'popup') {
      dialog.showModal()
    } else {
      dialog.show()
    }
    dialog.dataset.presented = 'true'
    // The proof is ready by the time the Visitor submits, and the server times the filling from it.
    void filling?.show()
    onOpen?.()
  }
  if (onTeaserClick) {
    const button = doc.createElement('button')
    button.type = 'button'
    button.dataset.teaser = ''
    button.textContent = label
    button.addEventListener(
      'click',
      () => {
        onTeaserClick((opens) => {
          button.remove()
          if (opens) {
            open()
          } else {
            dialog.dispatchEvent(new Event('close'))
          }
        })
      },
      { once: true },
    )
    shadow.append(button)
  } else {
    open()
  }
  return dialog
}
