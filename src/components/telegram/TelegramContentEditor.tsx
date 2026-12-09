import {
  ActionIcon,
  Box,
  Button,
  Divider,
  Grid,
  Group,
  Input,
  Stack,
  Switch,
  Text,
  TextInput,
} from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { lazy, Suspense, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useUploadImage } from '../../hooks/useUploadImage.ts'
import { channelTags, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TELEGRAM_MAX_BUTTONS, telegramLimit } from '../../utils/telegramContent.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { MessagePreview } from '../MessagePreview.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import type { TelegramTextEditorHandle } from '../TelegramTextEditor.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'
import { TelegramUnsubscribeControl } from './TelegramUnsubscribeControl.tsx'

// The text editor's code is its own chunk: it loads when a Telegram message is first edited.
const TelegramTextEditor = lazy(async () =>
  import('../TelegramTextEditor.tsx').then((m) => ({ default: m.TelegramTextEditor })),
)

// The widths of the editor's own box the columns answer to (Grid's container queries): side by
// side from 880px, the page's width on a laptop, never in an Automation step's 420px panel.
const CONTAINER_BREAKPOINTS = {
  xs: '660px',
  sm: '880px',
  md: '1100px',
  lg: '1300px',
  xl: '1500px',
}

// The width of a row's remove action (ActionIcon's default size), kept by the caption row so its
// columns stand over the inputs'.
const REMOVE_WIDTH = 28

interface Props {
  value: TelegramContentValue
  onChange: (next: TelegramContentValue) => void
  // What the surface binds beyond the Channel's tags (an Automation's: automationTags).
  bound?: BoundTags
}

// TelegramContentEditor edits a Telegram message (ADR 0078). On the left the text, formatted as
// Telegram shows it (TelegramTextEditor) with the image over it, the merge-tag picker and the
// Preview for a sample Contact in a row above, as an email's editor has its actions
// (EmailMessageEditor), and under it a counter that knows which limit applies. On the right, its
// top at the text's top, the link-preview switch while there is no image (a photo's caption has no
// preview), and the buttons under the message: the link buttons, one row each, and the unsubscribe
// button, last as the bot sends it. The Automation step and the Broadcast use it; it holds no state
// of the message's, only the handle of the text editor its picker inserts through.
export function TelegramContentEditor({ value, onChange, bound = NOTHING_BOUND }: Props) {
  const { t } = useTranslation()
  const limit = telegramLimit(value.imageUrl)
  const over = value.text.length > limit
  const patch = (next: Partial<TelegramContentValue>) => onChange({ ...value, ...next })
  const { upload, ready } = useUploadImage()
  // The text editor's handle, set once its chunk has loaded: the picker waits for it.
  const [text, setText] = useState<TelegramTextEditorHandle | null>(null)
  // The image's address is asked for only where nothing is uploaded, and a photo's caption has no
  // link preview: with an uploaded image the first section is empty, and so is its divider.
  const askImage = ready && upload === null
  const askPreview = value.imageUrl.trim() === ''

  const setButton = (index: number, next: Partial<TelegramContentValue['buttons'][number]>) =>
    patch({ buttons: value.buttons.map((b, i) => (i === index ? { ...b, ...next } : b)) })

  const tooLong = over
    ? t(($) => $.telegramEditor.tooLong, {
        limit,
        what: t(($) =>
          value.imageUrl.trim() === '' ? $.telegramEditor.whatText : $.telegramEditor.whatCaption,
        ),
      })
    : undefined

  return (
    // The text on the left, as wide as Telegram draws a message, and what goes with it on the right:
    // the image, the link preview and the buttons. The columns follow the editor's own width, not
    // the window's: an Automation step's panel is narrow on any screen, and stacks them. The text's
    // actions are a row of their own over the columns, so the right column's top is the text's,
    // not the actions'; both grids share their breakpoints and gap, so their columns line up.
    <Stack gap="xs">
      <Grid type="container" breakpoints={CONTAINER_BREAKPOINTS} gap="xl">
        <Grid.Col span={{ base: 12, sm: 7 }}>
          <Group justify="flex-end" gap="xs">
            <MergeTagMenu
              tags={channelTags('telegram', bound)}
              sources={bound.sources}
              size="compact-sm"
              disabled={text === null}
              onInsert={(tag) => text?.insertTag(tag)}
            />
            <MessagePreview>
              <TelegramPreview content={value} />
            </MessagePreview>
          </Group>
        </Grid.Col>
      </Grid>
      <Grid type="container" breakpoints={CONTAINER_BREAKPOINTS} gap="xl">
        <Grid.Col span={{ base: 12, sm: 7 }}>
          {/* The editor takes how it uploads when it is made: it waits for the Workspace. */}
          <Suspense fallback={<BlockSkeleton />}>
            {!ready ? (
              <BlockSkeleton />
            ) : (
              <TelegramTextEditor
                ref={setText}
                initial={value.text}
                onChange={(next) => patch({ text: next })}
                error={tooLong}
                image={value.imageUrl}
                onImage={(imageUrl) => patch({ imageUrl })}
                upload={upload}
                footer={
                  <Group justify="flex-end">
                    <Text size="sm" c={over ? 'red' : 'dimmed'}>
                      {t(($) => $.telegramEditor.counter, { length: value.text.length, limit })}
                    </Text>
                  </Group>
                }
              />
            )}
          </Suspense>
        </Grid.Col>

        <Grid.Col span={{ base: 12, sm: 5 }}>
          <Stack gap="lg">
            {askImage || askPreview ? (
              <>
                <Stack gap="xs">
                  {/* An instance with no storage for uploads takes the image by its address. */}
                  {askImage ? (
                    <TextInput
                      label={t(($) => $.telegramEditor.imageLabel)}
                      description={t(($) => $.telegramEditor.imageHint)}
                      placeholder="https://"
                      value={value.imageUrl}
                      onChange={(e) => patch({ imageUrl: e.currentTarget.value })}
                    />
                  ) : null}
                  {askPreview ? (
                    <Switch
                      label={t(($) => $.telegramEditor.linkPreview)}
                      checked={value.linkPreview}
                      onChange={(e) => patch({ linkPreview: e.currentTarget.checked })}
                    />
                  ) : null}
                </Stack>
                <Divider />
              </>
            ) : null}

            {/* The link buttons are rows of one shape: a caption row over their columns, then each row's
          inputs, named by its number. The add action sits at the end of the caption's row, out of the
          inputs' way. */}
            <Stack gap="xs">
              <Group justify="space-between">
                <Text size="sm" fw={500}>
                  {t(($) => $.telegramEditor.buttonsLabel)}
                </Text>
                <Button
                  variant="light"
                  size="compact-sm"
                  leftSection={<IconPlus size={14} />}
                  disabled={value.buttons.length >= TELEGRAM_MAX_BUTTONS}
                  onClick={() => patch({ buttons: [...value.buttons, { label: '', url: '' }] })}
                >
                  {t(($) => $.telegramEditor.addButton)}
                </Button>
              </Group>
              {value.buttons.length === 0 ? null : (
                <Stack gap={4}>
                  <Grid gap="xs">
                    <Grid.Col span={5}>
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
                      <Grid.Col span={5}>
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
                          onClick={() =>
                            patch({ buttons: value.buttons.filter((_, j) => j !== i) })
                          }
                        >
                          <IconTrash size={16} />
                        </ActionIcon>
                      </Grid.Col>
                    </Grid>
                  ))}
                </Stack>
              )}
            </Stack>

            <Divider />

            <TelegramUnsubscribeControl
              label={value.unsubscribeButton}
              onChange={(unsubscribeButton) => patch({ unsubscribeButton })}
            />
          </Stack>
        </Grid.Col>
      </Grid>
    </Stack>
  )
}
