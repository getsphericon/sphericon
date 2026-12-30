import { useSelector } from '@tanstack/react-form'
import { isEqual, omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { TelegramContentEditor } from '../../../components/telegram/TelegramContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  SiteUpdateTelegramBroadcastInput as zSiteUpdateTelegramBroadcastInput,
  siteUpdateTelegramBroadcastInputVariantsMax,
} from '../../../generated/site-orval/forms.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { refusedVariants } from '../refusedVariants.ts'
import { SenderSelect } from '../SenderSelect.tsx'
import { SPLIT_SETTINGS, splitTestProps, SplitTestSettings } from '../SplitTestSettings.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { VariantTabs } from '../VariantTabs.tsx'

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
  testShare: null,
  winnerMetric: null,
  testDuration: null,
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
  props: { ...checklistProps, ...splitTestProps },
  render: function Render({ form, splitTestDefaults, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('telegram', integrationId)
    const count = useSelector(form.store, (state) => state.values.variants.length)
    const refused = useSelector(
      form.store,
      (state) => refusedVariants(state.fieldMeta, state.values.variants.length),
      { compare: isEqual },
    )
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
        <VariantTabs
          count={count}
          max={siteUpdateTelegramBroadcastInputVariantsMax}
          refused={refused}
          settings={
            <SplitTestSettings
              form={form}
              fields={SPLIT_SETTINGS}
              splitTestDefaults={splitTestDefaults}
            />
          }
          onAdd={() => {
            const last = form.state.values.variants.at(-1)
            if (last) {
              form.pushFieldValue('variants', omit(last, ['id']))
            }
          }}
          onRemove={(index) => void form.removeFieldValue('variants', index)}
          render={(index) => (
            <TelegramContentEditor
              form={form}
              fields={{
                text: `variants[${index}].text`,
                imageUrl: `variants[${index}].imageUrl`,
                buttons: `variants[${index}].buttons`,
                linkPreview: `variants[${index}].linkPreview`,
                unsubscribeButton: `variants[${index}].unsubscribeButton`,
              }}
              bound={NOTHING_BOUND}
            />
          )}
        />
      </BroadcastShell>
    )
  },
})
