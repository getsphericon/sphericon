import { Group, Stack, Switch, Text, Textarea } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteSmsBroadcastContent } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { channelTags, insertTag, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { MESSAGE_WIDTH } from '../../utils/messageWidth.ts'
import { measureSms, smsLimitOf, tooLongForSms } from '../../utils/smsParts.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { MessagePreview } from '../MessagePreview.tsx'
import { SmsPreview } from './SmsPreview.tsx'

// SmsContent is an SMS's Message content: the text, and whether its links go out as short tracked
// links (ADR 0083).
export type SmsContent = Omit<SiteSmsBroadcastContent, 'channel'>

interface Props {
  value: SmsContent
  onChange: (next: SmsContent) => void
  // What the surface binds beyond the Channel's tags (an Automation's: automationTags).
  bound?: BoundTags
}

// SmsContentEditor edits an SMS (ADR 0078): one plain text with its actions in a row over it, as an
// email's editor has them (EmailMessageEditor): the merge-tag picker and the Preview. Then the switch
// that keeps its links as written. Nothing is appended to it, so an opt-out line is the author's to
// write, with `unsubscribe_url` if they want a link. A counter shows the text's characters,
// encoding and segments as it goes out: each link of a tracked text counted as the Workspace's
// short link (`shortLinkLength`, as written until the Workspace loads). A text longer than the
// provider sends in its encoding (`smsMaxLength`) is flagged, as the save refuses it. It holds no
// state of its own.
export function SmsContentEditor({ value, onChange, bound = NOTHING_BOUND }: Props) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const linkLength = workspace?.shortLinkLength ?? 0
  const field = useRef<HTMLTextAreaElement>(null)
  const size = measureSms(value.text, value.linkTracking ? linkLength : 0)
  const tooLong = workspace ? tooLongForSms(size, workspace.smsMaxLength) : false

  const insert = (tag: string) => {
    onChange({ ...value, text: insertTag(value.text, field.current, tag) })
  }

  return (
    // As narrow as a message is drawn (MESSAGE_WIDTH), however wide the page around it.
    <Stack gap="xs" maw={MESSAGE_WIDTH}>
      <Textarea
        ref={field}
        // No label over the text, as email's editor has none: the row of actions stands over it,
        // and the field is named for assistive technology alone.
        aria-label={t(($) => $.messageEditor.label)}
        inputContainer={(input) => (
          <Stack gap="xs">
            <Group justify="flex-end" gap="xs">
              <MergeTagMenu
                tags={channelTags('sms', bound)}
                sources={bound.sources}
                size="compact-sm"
                onInsert={insert}
              />
              <MessagePreview>
                <SmsPreview text={value.text} />
              </MessagePreview>
            </Group>
            {input}
          </Stack>
        )}
        // The field grows with the text, so the whole message stays in sight, as Telegram's does.
        autosize
        minRows={6}
        value={value.text}
        onChange={(e) => onChange({ ...value, text: e.currentTarget.value })}
      />
      <Group justify="flex-end">
        <Text size="sm" c={tooLong ? 'red' : 'dimmed'}>
          {t(($) => $.smsEditor.counter, {
            characters: t(($) => $.smsEditor.characters, { count: size.characters }),
            encoding: size.encoding,
            segments: t(($) => $.smsEditor.segments, { count: size.parts }),
          })}
        </Text>
      </Group>
      {tooLong ? (
        <Text size="sm" c="red">
          {t(($) => $.smsEditor.tooLong, {
            limit: workspace ? smsLimitOf(size, workspace.smsMaxLength) : 0,
            encoding: size.encoding,
          })}
        </Text>
      ) : null}
      <Switch
        label={t(($) => $.smsEditor.linkTracking)}
        description={t(($) => $.smsEditor.linkTrackingHint)}
        checked={value.linkTracking}
        onChange={(e) => onChange({ ...value, linkTracking: e.currentTarget.checked })}
      />
    </Stack>
  )
}
