import { ActionIcon, Box, Divider, Grid, Group, Input, Stack, Text } from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AddRowButton } from '../../forms/AddRowButton.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { withFieldGroup } from '../../forms/useAppForm.ts'
import { useRowRemoval } from '../../forms/useRowRemoval.ts'
import { useUploadImage } from '../../hooks/useUploadImage.ts'
import { channelTags, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { TELEGRAM_MAX_BUTTONS, telegramLimit } from '../../utils/telegramContent.ts'
import { Icon } from '../Icon.tsx'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import type { TelegramTextEditorHandle } from '../TelegramTextEditor.tsx'
import { TelegramContentPreview } from './TelegramContentPreview.tsx'
import { TelegramTextLoader } from './TelegramTextLoader.tsx'
import { TelegramUnsubscribeControl } from './TelegramUnsubscribeControl.tsx'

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

// A blank Telegram message, the shape the fields are typed by, and what a surface gives them: the
// tags it binds beyond the Channel's (an Automation's: automationTags).
const noTelegram: TelegramContentValue = {
  text: '',
  imageUrl: '',
  buttons: [],
  linkPreview: true,
  unsubscribeButton: '',
}
const noProps: { bound: BoundTags } = { bound: NOTHING_BOUND }

// TelegramContentEditor is the fields of a Telegram message (ADR 0078), for every form that holds
// one: a Broadcast maps them under its `content`, an Automation step holds them at its top level. On
// the left the text, formatted as Telegram shows it (TelegramTextEditor) with the image over it, the
// merge-tag picker and the Preview for a sample Contact in a row above, as an email's editor has its
// actions (EmailMessageEditor), and under it a counter that knows which limit applies, red over it.
// On the right, its top at the text's top, the link-preview checkbox while there is no image (a
// photo's caption has no preview), and the buttons under the message: the link buttons, one row
// each, and the unsubscribe button, last as the bot sends it. The counter is a measure: an input
// shows only the form's error at its path, from the schema or a refusal of the server (ADR 0203).
// It holds no state of the message's, only the handle of the text editor its picker inserts through.
export const TelegramContentEditor = withFieldGroup({
  defaultValues: noTelegram,
  props: noProps,
  render: function Render({ group, bound }) {
    const { t } = useTranslation()
    const { addRef, removeProps } = useRowRemoval()
    const text = useSelector(group.store, (state) => state.values.text)
    const imageUrl = useSelector(group.store, (state) => state.values.imageUrl)
    const limit = telegramLimit(imageUrl)
    const { upload, ready } = useUploadImage()
    // The text editor's handle, set once its chunk has loaded: the picker waits for it.
    const [editor, setEditor] = useState<TelegramTextEditorHandle | null>(null)
    // The image's address is asked for only where nothing is uploaded, and a photo's caption has no
    // link preview: with an uploaded image the first section is empty, and so is its divider.
    const askImage = ready && upload === null
    const askPreview = imageUrl.trim() === ''

    return (
      // The text on the left, as wide as Telegram draws a message, and what goes with it on the
      // right: the image, the link preview and the buttons. The columns follow the editor's own
      // width, not the window's: an Automation step's panel is narrow on any screen, and stacks them.
      // The text's actions are a row of their own over the columns, so the right column's top is the
      // text's, not the actions'; both grids share their breakpoints and gap, so their columns line
      // up.
      <Stack gap="xs">
        <Grid type="container" breakpoints={CONTAINER_BREAKPOINTS} gap="xl">
          <Grid.Col span={{ base: 12, sm: 7 }}>
            <Group justify="flex-end" gap="xs">
              <MergeTagMenu
                tags={channelTags('telegram', bound)}
                sources={bound.sources}
                size="compact-sm"
                disabled={editor === null}
                onInsert={(tag) => editor?.insertTag(tag)}
              />
              <TelegramContentPreview content={() => group.state.values} />
            </Group>
          </Grid.Col>
        </Grid>
        <Grid type="container" breakpoints={CONTAINER_BREAKPOINTS} gap="xl">
          <Grid.Col span={{ base: 12, sm: 7 }}>
            {/* The editor takes how it uploads when it is made: it waits for the Workspace. It
                draws the image and sets it, so it holds the image's field too; without an input
                of its own, the image's error shows under the text. */}
            {!ready ? (
              <BlockSkeleton />
            ) : (
              <group.AppField name="imageUrl">
                {(image) => (
                  <group.AppField name="text">
                    {(field) => (
                      <>
                        <TelegramTextLoader
                          ref={setEditor}
                          initial={field.state.value}
                          onChange={field.handleChange}
                          error={shownError(field.state.meta)}
                          image={image.state.value}
                          onImage={image.handleChange}
                          upload={upload}
                          footer={
                            <Group justify="flex-end">
                              <Text size="sm" c={text.length > limit ? 'red' : 'dimmed'}>
                                {t(($) => $.telegramEditor.counter, {
                                  length: text.length,
                                  limit,
                                })}
                              </Text>
                            </Group>
                          }
                        />
                        {askImage ? null : <image.ErrorText />}
                      </>
                    )}
                  </group.AppField>
                )}
              </group.AppField>
            )}
          </Grid.Col>

          <Grid.Col span={{ base: 12, sm: 5 }}>
            <Stack gap="lg">
              {askImage || askPreview ? (
                <>
                  <Stack gap="xs">
                    {/* An instance with no storage for uploads takes the image by its address. */}
                    {askImage ? (
                      <group.AppField name="imageUrl">
                        {(field) => (
                          <field.TextField
                            label={t(($) => $.telegramEditor.imageLabel)}
                            description={t(($) => $.telegramEditor.imageHint)}
                            placeholder="https://"
                          />
                        )}
                      </group.AppField>
                    ) : null}
                    {askPreview ? (
                      <group.AppField name="linkPreview">
                        {(field) => (
                          <field.CheckboxField label={t(($) => $.telegramEditor.linkPreview)} />
                        )}
                      </group.AppField>
                    ) : null}
                  </Stack>
                  <Divider />
                </>
              ) : null}

              {/* The link buttons are rows of one shape: a caption row over their columns, then
                  each row's inputs, named by its number. The add action sits at the end of the
                  caption's row, out of the inputs' way. */}
              <group.AppField name="buttons" mode="array">
                {(buttons) => (
                  <Stack gap="xs">
                    <Group justify="space-between">
                      <Text size="sm" variant="strong">
                        {t(($) => $.telegramEditor.buttonsLabel)}
                      </Text>
                      <AddRowButton
                        ref={addRef}
                        size="compact-sm"
                        leftSection={<Icon icon={IconPlus} />}
                        limitReason={
                          buttons.state.value.length >= TELEGRAM_MAX_BUTTONS
                            ? t(($) => $.telegramEditor.buttonsLimitReached, {
                                limit: TELEGRAM_MAX_BUTTONS,
                              })
                            : undefined
                        }
                        onAdd={() => buttons.pushValue({ label: '', url: '' })}
                      >
                        {t(($) => $.telegramEditor.addButton)}
                      </AddRowButton>
                    </Group>
                    {buttons.state.value.length === 0 ? null : (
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
                        {buttons.state.value.map((_, i) => (
                          // oxlint-disable-next-line react/no-array-index-key -- a button's fields are named by its place in the form (`buttons[0].label`), and the content's buttons carry no id
                          <Grid key={i} gap="xs" align="center">
                            <Grid.Col span={5}>
                              <group.AppField name={`buttons[${i}].label`}>
                                {(field) => (
                                  <field.TextField
                                    aria-label={t(($) => $.telegramEditor.buttonLabel, {
                                      n: i + 1,
                                    })}
                                    placeholder={t(($) => $.telegramEditor.buttonLabelPlaceholder)}
                                  />
                                )}
                              </group.AppField>
                            </Grid.Col>
                            <Grid.Col span="auto">
                              <group.AppField name={`buttons[${i}].url`}>
                                {(field) => (
                                  <field.TextField
                                    aria-label={t(($) => $.telegramEditor.buttonUrl, { n: i + 1 })}
                                    placeholder="https://"
                                  />
                                )}
                              </group.AppField>
                            </Grid.Col>
                            <Grid.Col span="content">
                              <ActionIcon
                                variant="subtle"
                                aria-label={t(($) => $.telegramEditor.removeButton, { n: i + 1 })}
                                {...removeProps(buttons, i)}
                              >
                                <Icon icon={IconTrash} />
                              </ActionIcon>
                            </Grid.Col>
                          </Grid>
                        ))}
                      </Stack>
                    )}
                    <buttons.ErrorText />
                  </Stack>
                )}
              </group.AppField>

              <Divider />

              <group.AppField name="unsubscribeButton">
                {() => <TelegramUnsubscribeControl />}
              </group.AppField>
            </Stack>
          </Grid.Col>
        </Grid>
      </Stack>
    )
  },
})
