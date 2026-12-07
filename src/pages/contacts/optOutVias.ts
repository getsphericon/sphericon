import { useTranslation } from 'react-i18next'

import type { OptOutVia } from '../../generated/site/types.gen.ts'

// useOptOutVias names how a person stopped, as a cell of a table.
export function useOptOutVias(): Record<OptOutVia, string> {
  const { t } = useTranslation()
  return {
    link: t(($) => $.contacts.optOutViaLink),
    one_click: t(($) => $.contacts.optOutViaOneClick),
    manual: t(($) => $.contacts.optOutViaManual),
    imported: t(($) => $.contacts.optOutViaImported),
    // The ways of SMS and Telegram; the type covers every Channel.
    keyword: t(($) => $.contacts.optOutViaKeyword),
    button: t(($) => $.contacts.optOutViaButton),
    block: t(($) => $.contacts.optOutViaBlock),
    refused_send: t(($) => $.contacts.optOutViaRefusedSend),
  }
}
