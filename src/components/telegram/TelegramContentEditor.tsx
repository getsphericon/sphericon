import {
  ActionIcon,
  Box,
  Button,
  Grid,
  Group,
  Input,
  Stack,
  Switch,
  Text,
  Textarea,
  TextInput,
} from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { channelTags, insertTag, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { MESSAGE_WIDTH } from '../../utils/messageWidth.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TELEGRAM_MAX_BUTTONS, telegramLimit } from '../../utils/telegramContent.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { MessagePreview } from '../MessagePreview.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'
import { TelegramUnsubscribeControl } from './TelegramUnsubscribeControl.tsx'

// The width of a row's remove action (ActionIcon's default size), kept by the caption row so its
// columns stand over the inputs'.
const REMOVE_WIDTH = 28

interface Props {
  value: TelegramContentValue
  onChange: (next: TelegramContentValue) => void
  // What the surface binds beyond the Channel's tags (an Automation's: automationTags).
  bound?: BoundTags
}

// TelegramContentEditor edits a Telegram message (ADR 0078), as an SMS's editor does its text
// (SmsContentEditor): the text with its actions in a row over it, as an email's editor has them
// (EmailMessageEditor), the merge-tag picker and the Preview for a sample Contact, and under it a
// counter that knows which limit applies. Then the image, with the link-preview switch while there
// is none (a photo's caption has no preview), and the buttons under the message: the link buttons,
// one row each, and the unsubscribe button, last as the bot sends it. The Automation step and the
// Broadcast use it; it holds no state of its own.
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
    // As narrow as Telegram draws a message (MESSAGE_WIDTH), however wide the page around it.
    <Stack gap="sm" maw={MESSAGE_WIDTH}>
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
                <MessagePreview>
                  <TelegramPreview content={value} />
                </MessagePreview>
              </Group>
              {input}
            </Stack>
          )}
          // A message of up to 4,096 characters is written here, in a column as narrow as Telegram's:
          // the field starts tall and grows with the text, so the whole message stays in sight.
          autosize
          minRows={16}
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
      {value.imageUrl.trim() === '' ? (
        <Switch
          label={t(($) => $.telegramEditor.linkPreview)}
          checked={value.linkPreview}
          onChange={(e) => patch({ linkPreview: e.currentTarget.checked })}
        />
      ) : null}

      {/* The link buttons are rows of one shape: a caption row over their columns, then each row's
          inputs, named by its number. */}
      <Stack gap="xs">
        <Text size="sm" fw={500}>
          {t(($) => $.telegramEditor.buttonsLabel)}
        </Text>
        {value.buttons.length === 0 ? null : (
          <Stack gap={4}>
            <Grid gap="xs">
              <Grid.Col span={{ base: 5, sm: 4 }}>
                <Input.Label labelElement="div">
                  {t(($) => $.telegramEditor.buttonLabelColumn)}
                </Input.Label>
              </Grid.Col>
              <Grid.Col span="auto">
                <Input.Label labelElement="div">
                  {t(($) => $.telegramEditor.buttonUrlColumn)}
                </Input.Label>
              </Grid.Col>
              <Grid.Col span="content">
                <Box w={REMOVE_WIDTH} />
              </Grid.Col>
            </Grid>
            {value.buttons.map((button, i) => (
              // oxlint-disable-next-line react/no-array-index-key -- a button holds only controlled fields, and the content's buttons carry no id
              <Grid key={i} gap="xs" align="center">
                <Grid.Col span={{ base: 5, sm: 4 }}>
                  <TextInput
                    aria-label={t(($) => $.telegramEditor.buttonLabel, { n: i + 1 })}
                    placeholder={t(($) => $.telegramEditor.buttonLabelPlaceholder)}
                    value={button.label}
                    onChange={(e) => setButton(i, { label: e.currentTarget.value })}
                  />
                </Grid.Col>
                <Grid.Col span="auto">
                  <TextInput
                    aria-label={t(($) => $.telegramEditor.buttonUrl, { n: i + 1 })}
                    placeholder="https://"
                    value={button.url}
                    onChange={(e) => setButton(i, { url: e.currentTarget.value })}
                  />
                </Grid.Col>
                <Grid.Col span="content">
                  <ActionIcon
                    variant="subtle"
                    color="red"
                    aria-label={t(($) => $.telegramEditor.removeButton, { n: i + 1 })}
                    onClick={() => patch({ buttons: value.buttons.filter((_, j) => j !== i) })}
                  >
                    <IconTrash size={16} />
                  </ActionIcon>
                </Grid.Col>
              </Grid>
            ))}
          </Stack>
        )}
        <Group>
          <Button
            variant="default"
            leftSection={<IconPlus size={14} />}
            disabled={value.buttons.length >= TELEGRAM_MAX_BUTTONS}
            onClick={() => patch({ buttons: [...value.buttons, { label: '', url: '' }] })}
          >
            {t(($) => $.telegramEditor.addButton)}
          </Button>
        </Group>
        <TelegramUnsubscribeControl
          label={value.unsubscribeButton}
          onChange={(unsubscribeButton) => patch({ unsubscribeButton })}
        />
      </Stack>
    </Stack>
  )
}
