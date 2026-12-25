// The fixed words of an On-site form, the ones its author does not write. A form speaks the
// browser's language (ADR 0381): the first it prefers that is written here, by language alone
// ("ru-RU" is Russian), and English when none is. `{{name}}` marks what a phrase is filled with.

const en = {
  didYouMean: 'Did you mean {{email}}?',
  useSuggested: 'Use suggested email',
  keepTyped: 'Keep email as typed',
  closed: 'This form is no longer accepting submissions.',
  failed: 'The form could not be submitted. Try again.',
  close: 'Close',
  form: 'Form',
}

export type FormPhrases = typeof en

export const formPhrases: Record<'en' | 'ru' | 'es', FormPhrases> = {
  en,
  ru: {
    didYouMean: 'Возможно, вы имели в виду {{email}}?',
    useSuggested: 'Использовать предложенный адрес',
    keepTyped: 'Оставить адрес как есть',
    closed: 'Эта форма больше не принимает ответы.',
    failed: 'Не удалось отправить форму. Попробуйте ещё раз.',
    close: 'Закрыть',
    form: 'Форма',
  },
  es: {
    didYouMean: '¿Quisiste decir {{email}}?',
    useSuggested: 'Usar el correo sugerido',
    keepTyped: 'Dejar el correo como está',
    closed: 'Este formulario ya no admite envíos.',
    failed: 'No se pudo enviar el formulario. Inténtalo de nuevo.',
    close: 'Cerrar',
    form: 'Formulario',
  },
}

function isWritten(language: string): language is keyof typeof formPhrases {
  return Object.hasOwn(formPhrases, language)
}

export function browserPhrases(): FormPhrases {
  for (const tag of navigator.languages) {
    // Not Intl.Locale: it throws on a tag some browsers send (`en-US@posix`), and the form with it.
    const language = tag.toLowerCase().split('-', 1)[0] ?? ''
    if (isWritten(language)) {
      return formPhrases[language]
    }
  }
  return en
}
