import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { formBlockURL } from '@sphericon/analytics/form-document'
import type { TFunction } from 'i18next'
import { createContext } from 'react'

export const CanvasStep = createContext<'capture' | 'success'>('capture')

export function starterDocument(
  t: TFunction,
  theme: FormDocument['root']['props']['theme'],
): FormDocument {
  return {
    root: {
      props: {
        theme,
        capture: [
          { type: 'Heading', props: { id: 'heading', text: t(($) => $.onsiteForms.headline) } },
          { type: 'Email', props: { id: 'email', label: t(($) => $.onsiteForms.emailBlock) } },
          {
            type: 'Button',
            props: { id: 'submit', label: t(($) => $.onsiteForms.submit), action: 'submit' },
          },
        ],
        success: [
          { type: 'Heading', props: { id: 'thank-you', text: t(($) => $.onsiteForms.thankYou) } },
        ],
      },
    },
    content: [],
  }
}

export function stepLabel(t: TFunction, step: 'capture' | 'success') {
  return step === 'capture'
    ? t(($) => $.onsiteForms.captureStep)
    : t(($) => $.onsiteForms.successStep)
}

function plainText(props: FormBlock['props']): string {
  if ('text' in props) {
    return props.text
  }
  return 'alt' in props ? props.alt : props.label
}

const plainTextMarkup = /<(?:[a-z/!?])[^>]*>/iu

export function documentError(t: TFunction, document: FormDocument): string | undefined {
  const { capture, success } = document.root.props
  if (capture.length > 50 || success.length > 50) {
    return t(($) => $.onsiteForms.tooManyBlocks)
  }
  for (const step of ['capture', 'success'] as const) {
    for (const block of document.root.props[step]) {
      const { props } = block
      const value = plainText(props)
      if ('url' in props && !formBlockURL(props.url)) {
        return t(($) => $.onsiteForms.invalidBlockUrl, {
          block: blockLabel(t, block.type),
          step: stepLabel(t, step).toLowerCase(),
        })
      }
      const limit = block.type === 'Text' || block.type === 'Permission' ? 2000 : 200
      if (
        !value.trim() ||
        (value.match(/./gsu)?.length ?? 0) > limit ||
        plainTextMarkup.test(value)
      ) {
        return t(($) => $.onsiteForms.invalidBlock, {
          block: blockLabel(t, block.type),
          step: stepLabel(t, step).toLowerCase(),
          limit,
        })
      }
    }
  }
  if (capture.filter((block) => block.type === 'Email').length !== 1) {
    return t(($) => $.onsiteForms.missingEmail)
  }
  if (capture.filter((block) => block.type === 'Button').length !== 1) {
    return t(($) => $.onsiteForms.missingSubmit)
  }
  if (success.length === 0) {
    return t(($) => $.onsiteForms.missingSuccess)
  }
  return undefined
}

export function blockLabel(t: TFunction, block: FormBlock['type']) {
  return {
    Heading: t(($) => $.onsiteForms.heading),
    Text: t(($) => $.onsiteForms.blockText),
    Email: t(($) => $.onsiteForms.emailBlock),
    FirstName: t(($) => $.onsiteForms.firstNameBlock),
    Permission: t(($) => $.onsiteForms.permissionBlock),
    Button: t(($) => $.onsiteForms.buttonBlock),
    Image: t(($) => $.onsiteForms.imageBlock),
    UrlButton: t(($) => $.onsiteForms.urlButtonBlock),
    CloseButton: t(($) => $.onsiteForms.closeButtonBlock),
  }[block]
}
