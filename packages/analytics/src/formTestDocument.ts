import type { FormBlock, FormDocument } from './formBlocks.tsx'

export function formTestDocument(title: string, fields: FormBlock[] = []): FormDocument {
  return {
    root: {
      props: {
        theme: { background: '#ffffff', text: '#172b4d', accent: '#1459c7', accentText: '#ffffff' },
        capture: [{ type: 'Heading', props: { id: 'heading', text: title } }, ...fields],
        success: [{ type: 'Text', props: { id: 'done', text: 'Thank you.' } }],
      },
    },
    content: [],
  }
}

export const signupFields: FormBlock[] = [
  { type: 'Email', props: { id: 'email', label: 'Email' } },
  { type: 'Button', props: { id: 'submit', label: 'Submit', action: 'submit' } },
]
