import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { TelegramContentEditor } from '../../../components/telegram/TelegramContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateTelegramBroadcastInput as zSiteUpdateTelegramBroadcastInput } from '../../../generated/site-orval/forms.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'

// The Telegram edit form holds the Broadcast as Telegram's endpoint reads it (ADR 0203, ADR 0210):
// its name, its message, its Segment and its Integration. Telegram's update schema checks them; a
// Save sends them as they are.
export type TelegramBroadcastValues = z.input<typeof zSiteUpdateTelegramBroadcastInput>

// The shape the form's parts are typed by (withForm): a blank Telegram draft.
const blankTelegram: TelegramBroadcastValues = {
  name: '',
  variants: [
    {
      channel: 'telegram',
      text: '',
      imageUrl: '',
      buttons: [],
      linkPreview: true,
      unsubscribeButton: '',
    },
  ],
  segmentId: null,
  topicId: null,
  integrationId: null,
}

// A Telegram Broadcast's editor: the shared checklist, its From row the bot it sends through, then
// its message. It reaches the Segment's Contacts who have a Binding on the bot, so the Send cap
// counts that reach.
export const TelegramBroadcastForm = withForm({
  defaultValues: blankTelegram,
  validators: { onDynamic: zSiteUpdateTelegramBroadcastInput, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('telegram', integrationId)
    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...checklist}
        note={t(($) => $.broadcasts.segmentNoteTelegram)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['integrationId'],
          panel: (
            <form.AppField name="integrationId">
              {() => (
                <SenderSelect
                  channel="telegram"
                  options={sender.options}
                  selected={sender.selected}
                />
              )}
            </form.AppField>
          ),
        }}
      >
        <TelegramContentEditor
          form={form}
          fields={{
            text: 'variants[0].text',
            imageUrl: 'variants[0].imageUrl',
            buttons: 'variants[0].buttons',
            linkPreview: 'variants[0].linkPreview',
            unsubscribeButton: 'variants[0].unsubscribeButton',
          }}
          bound={NOTHING_BOUND}
        />
      </BroadcastShell>
    )
  },
})
