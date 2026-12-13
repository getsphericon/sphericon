import { Stack, Switch, TextInput } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../forms/useBoundField.ts'
import { TELEGRAM_UNSUBSCRIBE_LIMIT } from '../../utils/telegramContent.ts'

// TelegramUnsubscribeControl edits the label of a Telegram message's unsubscribe button: a switch
// adds the button (its label starts as a default) and an input names it. It is bound to the field
// of the `AppField` it is rendered in, as the inputs of src/forms/fields.tsx are: the value is the
// label, '' for no button, as the API holds it, and the input shows the field's error.
export function TelegramUnsubscribeControl() {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string>()
  const label = field.state.value
  const on = label !== ''

  return (
    <Stack gap="xs">
      <Switch
        label={t(($) => $.telegramEditor.unsubscribeToggle)}
        description={t(($) => $.telegramEditor.unsubscribeHint)}
        checked={on}
        onChange={(e) =>
          field.handleChange(
            e.currentTarget.checked ? t(($) => $.telegramEditor.unsubscribeDefault) : '',
          )
        }
      />
      {on && (
        <TextInput
          label={t(($) => $.telegramEditor.unsubscribeLabel)}
          placeholder={t(($) => $.telegramEditor.unsubscribeDefault)}
          maxLength={TELEGRAM_UNSUBSCRIBE_LIMIT}
          name={field.name}
          value={label}
          onChange={(e) => field.handleChange(e.currentTarget.value)}
          onBlur={field.handleBlur}
          error={error}
        />
      )}
    </Stack>
  )
}
