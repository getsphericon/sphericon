import { ActionIcon, CopyButton, TextInput, Tooltip } from '@mantine/core'
import type { TextInputProps } from '@mantine/core'
import { IconCheck, IconCopy } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from './Icon.tsx'

interface CopyFieldProps extends Omit<TextInputProps, 'value' | 'readOnly' | 'rightSection'> {
  // What the field shows and a click on its button puts on the clipboard.
  value: string
}

// CopyField is a read-only field with a copy button inside, Mantine's documented CopyButton with
// an ActionIcon: the value stays selectable, and a long one scrolls within the field instead of
// widening the page.
export function CopyField({ value, ...input }: CopyFieldProps) {
  const { t } = useTranslation()
  // A field with a label names it on its button, so the buttons of several fields differ.
  const copyLabel =
    typeof input.label === 'string'
      ? t(($) => $.settings.copyValue, { value: input.label })
      : t(($) => $.settings.copy)
  return (
    <TextInput
      readOnly
      value={value}
      {...input}
      rightSection={
        <CopyButton value={value}>
          {({ copied, copy }) => (
            <Tooltip label={copied ? t(($) => $.settings.copied) : t(($) => $.settings.copy)}>
              <ActionIcon
                variant="subtle"
                color={copied ? 'teal' : 'gray'}
                onClick={copy}
                aria-label={copyLabel}
              >
                {copied ? <Icon icon={IconCheck} /> : <Icon icon={IconCopy} />}
              </ActionIcon>
            </Tooltip>
          )}
        </CopyButton>
      }
    />
  )
}
