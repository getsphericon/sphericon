import type {
  WhatsAppContent,
  WhatsAppTemplate,
  WhatsAppTemplateVariable,
} from '../../generated/site-orval/models.ts'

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
    buttons: template.buttons.flatMap(({ index, variables }) =>
      variables.map(({ parameterName }) => ({ index, parameterName, suffix: '' })),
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
