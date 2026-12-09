import {
  ActionIcon,
  Button,
  Group,
  Modal,
  Stack,
  Switch,
  Text,
  Textarea,
  TextInput,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye, IconTrash } from '@tabler/icons-react'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { channelTags, insertTag, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TELEGRAM_MAX_BUTTONS, telegramLimit } from '../../utils/telegramContent.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'
import { TelegramUnsubscribeControl } from './TelegramUnsubscribeControl.tsx'

interface Props {
  value: TelegramContentValue
  onChange: (next: TelegramContentValue) => void
  // What the surface binds beyond the Channel's tags (an Automation's: automationTags).
  bound?: BoundTags
}

// TelegramContentEditor edits a Telegram message (ADR 0078): the text with its actions in a row over
// it, as an email's editor has them (EmailMessageEditor): the merge-tag picker and the Preview for a
// sample Contact. Then a counter that knows which limit applies, an image URL, the link buttons, the
// link-preview toggle and the unsubscribe button. The Automation step and the Broadcast use it; it
// holds no state of its own.
export function TelegramContentEditor({ value, onChange, bound = NOTHING_BOUND }: Props) {
  const { t } = useTranslation()
  const field = useRef<HTMLTextAreaElement>(null)
  const limit = telegramLimit(value.imageUrl)
  const over = value.text.length > limit
  const patch = (next: Partial<TelegramContentValue>) => onChange({ ...value, ...next })

  const insert = (tag: string) => {
    patch({ text: insertTag(value.text, field.current, tag) })
  }
  const setButton = (index: number, next: Partial<TelegramContentValue['buttons'][number]>) =>
    patch({ buttons: value.buttons.map((b, i) => (i === index ? { ...b, ...next } : b)) })

  return (
    <Stack gap="sm">
      <Stack gap="xs">
        <Textarea
          ref={field}
          label={t(($) => $.telegramEditor.textLabel)}
          description={t(($) => $.telegramEditor.textHint)}
          // The row of actions sits between the hint and the text, right over what it acts on.
          inputContainer={(input) => (
            <Stack gap="xs">
              <Group justify="flex-end" gap="xs">
                <MergeTagMenu
                  tags={channelTags('telegram', bound)}
                  sources={bound.sources}
                  size="compact-sm"
                  onInsert={insert}
                />
                <TelegramPreviewButton content={value} />
              </Group>
              {input}
            </Stack>
          )}
          autosize
          minRows={4}
          maxRows={10}
          value={value.text}
          error={
            over
              ? t(($) => $.telegramEditor.tooLong, {
                  limit,
                  what: t(($) =>
                    value.imageUrl.trim() === ''
                      ? $.telegramEditor.whatText
                      : $.telegramEditor.whatCaption,
                  ),
                })
              : undefined
          }
          onChange={(e) => patch({ text: e.currentTarget.value })}
        />
        <Group justify="flex-end">
          <Text size="sm" c={over ? 'red' : 'dimmed'}>
            {t(($) => $.telegramEditor.counter, { length: value.text.length, limit })}
          </Text>
        </Group>
      </Stack>

      <TextInput
        label={t(($) => $.telegramEditor.imageLabel)}
        description={t(($) => $.telegramEditor.imageHint)}
        placeholder="https://"
        value={value.imageUrl}
        onChange={(e) => patch({ imageUrl: e.currentTarget.value })}
      />

      <Stack gap="xs">
        <Text size="sm" fw={500}>
          {t(($) => $.telegramEditor.buttonsLabel)}
        </Text>
        {value.buttons.map((button, i) => (
          // oxlint-disable-next-line react/no-array-index-key -- a button holds only controlled fields, and the content's buttons carry no id
          <Group key={i} gap="xs" align="flex-end" wrap="nowrap">
            <TextInput
              aria-label={t(($) => $.telegramEditor.buttonLabel, { n: i + 1 })}
              placeholder={t(($) => $.telegramEditor.buttonLabelPlaceholder)}
              value={button.label}
              onChange={(e) => setButton(i, { label: e.currentTarget.value })}
            />
            <TextInput
              aria-label={t(($) => $.telegramEditor.buttonUrl, { n: i + 1 })}
              placeholder="https://"
              value={button.url}
              onChange={(e) => setButton(i, { url: e.currentTarget.value })}
            />
            <ActionIcon
              variant="subtle"
              color="red"
              aria-label={t(($) => $.telegramEditor.removeButton, { n: i + 1 })}
              onClick={() => patch({ buttons: value.buttons.filter((_, j) => j !== i) })}
            >
              <IconTrash size={16} />
            </ActionIcon>
          </Group>
        ))}
        <Button
          variant="default"
          disabled={value.buttons.length >= TELEGRAM_MAX_BUTTONS}
          onClick={() => patch({ buttons: [...value.buttons, { label: '', url: '' }] })}
        >
          {t(($) => $.telegramEditor.addButton)}
        </Button>
      </Stack>

      <Switch
        label={t(($) => $.telegramEditor.linkPreview)}
        checked={value.linkPreview}
        onChange={(e) => patch({ linkPreview: e.currentTarget.checked })}
      />
      <TelegramUnsubscribeControl
        label={value.unsubscribeButton}
        onChange={(unsubscribeButton) => patch({ unsubscribeButton })}
      />
    </Stack>
  )
}

// The Preview of the message as it is written, for a sample Contact, in a modal as email's is
// (EmailPreview): the editor above it stays as long as what it edits.
function TelegramPreviewButton({ content }: { content: TelegramContentValue }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<IconEye size={14} />}
        onClick={open}
      >
        {t(($) => $.telegramEditor.previewButton)}
      </Button>
      <Modal opened={opened} onClose={close} title={t(($) => $.telegramEditor.previewTitle)}>
        <TelegramPreview content={content} />
      </Modal>
    </>
  )
}
