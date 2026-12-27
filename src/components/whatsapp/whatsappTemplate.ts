import type {
  WhatsAppContent,
  WhatsAppTemplate,
  WhatsAppTemplateVariable,
} from '../../generated/site-orval/models.ts'

// A message that names no template yet.
export const NO_TEMPLATE: WhatsAppContent = {
  templateName: '',
  templateLanguage: '',
  body: [],
  buttons: [],
}

// One name can have a template per language, so a template is picked by both. A name has no newline.
export const templateKey = (name: string, language: string): string => `${name}\n${language}`

const blank = ({ placeholder, parameterName }: WhatsAppTemplateVariable) => ({
  placeholder,
  parameterName,
  value: '',
})

// The content a template takes, every value blank for the author to write (ADR 0078): the body's
// variables in the template's order, the text header's variable, the file of a media header and the
// suffix of each URL button that has a variable.
export function contentOfTemplate(template: WhatsAppTemplate): WhatsAppContent {
  const headerVariable = template.header?.variables[0]
  const mediaKind = template.header?.mediaKind
  return {
    templateName: template.name,
    templateLanguage: template.language,
    body: template.body.variables.map(blank),
    ...(headerVariable && { headerText: blank(headerVariable) }),
    ...(mediaKind && { headerMedia: { kind: mediaKind, url: '' } }),
    buttons: template.buttons.flatMap(({ index, url, variables }) =>
      variables.map(({ parameterName }) => ({ index, parameterName, url, suffix: '' })),
    ),
  }
}

// The template's text with each variable replaced by its value, in the variables' order. A variable
// with no value keeps its braces, as the template shows it.
export function filledText(
  text: string,
  variables: readonly WhatsAppTemplateVariable[],
  values: readonly string[],
): string {
  let out = text
  for (const [i, { placeholder }] of variables.entries()) {
    const value = values[i]
    if (value) {
      out = out.replaceAll(`{{${placeholder}}}`, () => value)
    }
  }
  return out
}

// Whether the values are as many as the template takes: Meta keeps the template and can change it
// after the message was written, and a value has only its place to go by.
export const takesValues = (
  { body, buttons }: WhatsAppTemplate,
  values: { body: readonly string[]; buttons: readonly string[] },
): boolean =>
  body.variables.length === values.body.length &&
  buttons.filter((button) => button.variables.length > 0).length === values.buttons.length

// Whether a suffix is a full link, the destination of a button whose suffix is tracked.
export const isLink = (value: string): boolean => /^https?:\/\//.test(value.trim())

// Whether a suffix, as the author writes it, is a link or a Liquid expression that may render one.
export const mayBeLink = (source: string): boolean => isLink(source) || /^\s*\{[{%]/.test(source)

// Whether a template has quick replies and none of them unsubscribes, as the server marks them.
export const lacksOptOut = ({ buttons }: WhatsAppTemplate): boolean => {
  const replies = buttons.filter((button) => button.kind === 'quick_reply')
  return replies.length > 0 && replies.every((button) => !button.optOut)
}

// Whether a suffix, as the author writes it, holds the unsubscribe link.
export const usesUnsubscribeLink = (source: string): boolean =>
  /\{\{-?\s*unsubscribe_url\b/.test(source)
