import { Group, Stack, Text } from '@mantine/core'
import { measureSms, tooLongForSms } from '@sphericon/sms'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type { SiteSmsBroadcastVariant } from '../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { channelTags, insertTag, NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { MESSAGE_WIDTH } from '../../utils/messageWidth.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { MergeTagMenu } from '../MergeTagMenu.tsx'
import { SmsPreview } from './SmsPreview.tsx'

// SmsContent is an SMS's Message content: the text, and whether its links go out as short tracked
// links (ADR 0083).
export type SmsContent = Omit<SiteSmsBroadcastVariant, 'channel' | 'id'>

// A blank SMS, the shape the fields are typed by, and what a surface gives them: the tags it binds
// beyond the Channel's (an Automation's: automationTags).
const noSms: SmsContent = { text: '', linkTracking: true }
const noProps: { bound: BoundTags } = { bound: NOTHING_BOUND }

// SmsContentEditor is the fields of an SMS (ADR 0078), for every form that holds one; a form renders
// them with `fields={{ text: 'variants[0].text', linkTracking: 'variants[0].linkTracking' }}` (a Broadcast)
// or at its own top level (an Automation step). One plain text with its actions in a row over it, as
// an email's editor has them (EmailMessageEditor): the merge-tag picker and the Preview. Then the
// checkbox that keeps its links as written. Nothing is appended to it, so an opt-out line is the
// author's to write, with `unsubscribe_url` if they want a link. A counter shows the text's
// characters, encoding and segments as it goes out: each link of a tracked text counted as the
// Workspace's short link (`shortLinkLength`, as written until the Workspace loads), red over what the
// provider sends in its encoding (`smsMaxLength`). The counter is a measure: an input shows only the
// form's error at its path, from the schema or a refusal of the server (ADR 0203).
export const SmsContentEditor = withFieldGroup({
  defaultValues: noSms,
  props: noProps,
  render: function Render({ group, bound }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const { data: workspace } = useQuery(workspaceOptions(workspaceId))
    const text = useSelector(group.store, (state) => state.values.text)
    const linkTracking = useSelector(group.store, (state) => state.values.linkTracking)
    const linkLength = workspace?.shortLinkLength ?? 0
    const input = useRef<HTMLTextAreaElement>(null)
    const size = measureSms(text, linkTracking ? linkLength : 0)
    const limits = workspace?.smsMaxLength
    const tooLong = limits && tooLongForSms(size, { 'GSM-7': limits.gsm7, 'UCS-2': limits.ucs2 })

    return (
      // As narrow as a message is drawn (MESSAGE_WIDTH), however wide the page around it.
      <Stack gap="xs" maw={MESSAGE_WIDTH}>
        <group.AppField name="text">
          {(field) => (
            <field.TextareaField
              ref={input}
              // No label over the text, as email's editor has none: the row of actions stands over
              // it, and the field is named for assistive technology alone.
              aria-label={t(($) => $.messageEditor.label)}
              inputContainer={(textarea) => (
                <Stack gap="xs">
                  <Group justify="flex-end" gap="xs">
                    <MergeTagMenu
                      tags={channelTags('sms', bound)}
                      sources={bound.sources}
                      size="compact-sm"
                      onInsert={(tag) =>
                        field.handleChange(insertTag(field.state.value, input.current, tag))
                      }
                    />
                    <SmsPreview content={() => ({ text, linkTracking })} />
                  </Group>
                  {textarea}
                </Stack>
              )}
              // The field grows with the text, so the whole message stays in sight, as Telegram's
              // does.
              autosize
              minRows={6}
            />
          )}
        </group.AppField>
        <Group justify="flex-end">
          <Text size="sm" c={tooLong ? 'red' : 'dimmed'}>
            {t(($) => $.smsEditor.counter, {
              characters: t(($) => $.smsEditor.characters, { count: size.characters }),
              encoding: size.encoding,
              segments: t(($) => $.smsEditor.segments, { count: size.parts }),
            })}
          </Text>
        </Group>
        <group.AppField name="linkTracking">
          {(field) => (
            <field.CheckboxField
              label={t(($) => $.smsEditor.linkTracking)}
              description={t(($) => $.smsEditor.linkTrackingHint)}
            />
          )}
        </group.AppField>
      </Stack>
    )
  },
})
