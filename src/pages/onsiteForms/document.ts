import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { FormStep, formBlockURL } from '@sphericon/analytics/form-document'
import type { SelectorParam, TFunction } from 'i18next'
import { createContext } from 'react'

import type { Refusal } from '../../forms/refusals.ts'
import { onsiteFormRules } from '../../generated/onsiteFormRules.gen.ts'
import { SiteOnsiteFormPurpose } from '../../generated/site-orval/models.ts'
import type {
  SiteOnsiteFormAfterSubmit,
  SiteOnsiteFormFormat,
} from '../../generated/site-orval/models.ts'

export const CanvasStep = createContext<FormStep>('capture')

export const CanvasFormat = createContext<SiteOnsiteFormFormat>('popup')

/** Whether a document holds an answer control, which makes it a form and not a banner. */
function hasAnswerControl(document: FormDocument): boolean {
  return document.root.props.capture.some((block) => 'single' in onsiteFormRules.blocks[block.type])
}

/** Whether the server's publication rules ask this form for the email, the submit button and the
 * success step: always for the formats it names, and else once the form has an answer control. */
export function asksSignup(format: SiteOnsiteFormFormat, document: FormDocument): boolean {
  return (
    onsiteFormRules.signupFormats.some((asked) => asked === format) || hasAnswerControl(document)
  )
}

/** What follows a submit of a form that asks for an email, as the review before Publish has it; null for
 * a form that asks for none. */
export function afterSubmitOf(
  { root }: FormDocument,
  requireVerifiedAddress: boolean,
): SiteOnsiteFormAfterSubmit | null {
  return root.props.capture.some(({ type }) => type === 'Email')
    ? {
        confirmationEmail: requireVerifiedAddress,
        checkInbox: root.props.success.some(({ type }) => type === 'CheckInbox'),
      }
    : null
}

export function starterDocument(
  t: TFunction,
  theme: FormDocument['root']['props']['theme'],
  purpose: SiteOnsiteFormPurpose,
): FormDocument {
  if (purpose === SiteOnsiteFormPurpose.notice) {
    return {
      root: {
        props: {
          theme,
          capture: [
            {
              type: 'Heading',
              props: { id: 'heading', text: t(($) => $.onsiteForms.bannerHeadline) },
            },
            {
              type: 'UrlButton',
              props: { id: 'link', label: t(($) => $.onsiteForms.bannerButton), url: '' },
            },
          ],
          success: [],
        },
      },
      content: [],
    }
  }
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
          // The heading stays true with the block under it hidden (ADR 0428).
          { type: 'Heading', props: { id: 'thank-you', text: t(($) => $.onsiteForms.thankYou) } },
          {
            type: 'CheckInbox',
            props: { id: 'check-inbox', text: t(($) => $.onsiteForms.checkInboxText) },
          },
        ],
      },
    },
    content: [],
  }
}

export function stepLabel(t: TFunction, step: FormStep) {
  return step === 'capture'
    ? t(($) => $.onsiteForms.captureStep)
    : t(($) => $.onsiteForms.successStep)
}

const markup = new RegExp(onsiteFormRules.markup, 'u')

export const CanvasFieldError = createContext<
  (blockId: string, field: string) => string | undefined
>(() => undefined)

export function documentErrors(
  t: TFunction,
  format: SiteOnsiteFormFormat,
  document: FormDocument,
): Refusal[] {
  const issues: Refusal[] = []
  const controls = new Set<string>()
  for (const step of Object.values(FormStep)) {
    const blocks = document.root.props[step]
    const path = `content.root.props.${step}`
    if (blocks.length > onsiteFormRules.maxBlocks) {
      issues.push({
        path,
        message: t(($) => $.onsiteForms.tooManyBlocks, { limit: onsiteFormRules.maxBlocks }),
      })
    }
    for (const [index, block] of blocks.entries()) {
      const at = `${path}[${index}]`
      const rule = onsiteFormRules.blocks[block.type]
      const label = blockLabel(t, block.type)
      if ('single' in rule && controls.has(block.type)) {
        issues.push({ path: at, message: t(($) => $.onsiteForms.duplicateBlock, { block: label }) })
      }
      controls.add(block.type)
      issues.push(...blockFieldErrors(t, block, { at, step }))
    }
  }
  if (!asksSignup(format, document)) {
    return issues
  }
  for (const [type, rule] of Object.entries(onsiteFormRules.blocks)) {
    if ('required' in rule && !controls.has(type)) {
      issues.push({
        path: `content.root.props.${FormStep.capture}`,
        message:
          type === 'Email'
            ? t(($) => $.onsiteForms.missingEmail)
            : t(($) => $.onsiteForms.missingSubmit),
      })
    }
  }
  if (
    document.root.props.success.every(({ type }) => 'conditional' in onsiteFormRules.blocks[type])
  ) {
    issues.push({
      path: `content.root.props.${FormStep.success}`,
      message: t(($) => $.onsiteForms.missingSuccess),
    })
  }
  return issues
}

function blockFieldErrors(
  t: TFunction,
  block: FormBlock,
  { at, step }: { at: string; step: FormStep },
): Refusal[] {
  const params = { block: blockLabel(t, block.type), step: stepLabel(t, step).toLowerCase() }
  const issues: Refusal[] = []
  const props: Readonly<Record<string, string>> = block.props
  const rules: Readonly<Record<string, { maxLength: number; pattern?: string }>> =
    onsiteFormRules.blocks[block.type].fields
  for (const [name, rule] of Object.entries(rules)) {
    const value = props[name] ?? ''
    const path = `${at}.props.${name}`
    if (name === 'url') {
      if (!formBlockURL(value)) {
        issues.push({ path, message: t(($) => $.onsiteForms.invalidBlockUrl, params) })
      }
    } else if (
      (rule.pattern !== undefined && !new RegExp(rule.pattern, 'u').test(value)) ||
      (value.match(/./gsu)?.length ?? 0) > rule.maxLength ||
      markup.test(value)
    ) {
      issues.push({
        path,
        message: t(($) => $.onsiteForms.invalidBlock, { ...params, limit: rule.maxLength }),
      })
    }
  }
  return issues
}

const blockLabels = {
  Heading: ($) => $.onsiteForms.heading,
  Text: ($) => $.onsiteForms.blockText,
  Email: ($) => $.onsiteForms.emailBlock,
  FirstName: ($) => $.onsiteForms.firstNameBlock,
  Permission: ($) => $.onsiteForms.permissionBlock,
  Button: ($) => $.onsiteForms.buttonBlock,
  Image: ($) => $.onsiteForms.imageBlock,
  UrlButton: ($) => $.onsiteForms.urlButtonBlock,
  CloseButton: ($) => $.onsiteForms.closeButtonBlock,
  CheckInbox: ($) => $.onsiteForms.checkInboxBlock,
} satisfies Record<FormBlock['type'], SelectorParam>

export function blockLabel(t: TFunction, block: FormBlock['type']) {
  return t(blockLabels[block])
}
