import { Box, CloseButton, DataList, Divider, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useChannelLabels } from '../../../components/sending-setup/useChannelLabels.ts'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { AddRowButton } from '../../../forms/AddRowButton.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useRowRemoval } from '../../../forms/useRowRemoval.ts'
import {
  FrequencyCapMaxMessages as zFrequencyCapMaxMessages,
  FrequencyCapPeriodMinutes as zFrequencyCapPeriodMinutes,
  SiteReplaceSendingRulesInput as zSiteReplaceSendingRulesInput,
} from '../../../generated/site-orval/forms.ts'
import type {
  FrequencyCap,
  FrequencyCapChannel,
  SiteSendingWindow,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetSendingRulesSuspenseQueryOptions,
  useSiteWorkspacesReplaceSendingRules,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { boundsOf, maxItemsOf } from '../../../utils/bounds.ts'
import { countryName, countryOptions } from '../../../utils/countries.ts'
import { weekdayName } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'
import { hasSendingWindow } from '../../../utils/sendingRules.ts'
import {
  CAP_CHANNELS,
  dayRuns,
  newCap,
  newWindow,
  periodIn,
  WEEKDAYS,
  WINDOW_CHANNELS,
} from './sendingRules.ts'
import type { SendingRulesValues } from './sendingRules.ts'

// The bounds the contract declares, read off its generated schemas.
const MAX_MESSAGES = boundsOf(zFrequencyCapMaxMessages)
const PERIOD_MINUTES = boundsOf(zFrequencyCapPeriodMinutes)
const CAPS_LIMIT = maxItemsOf(zSiteReplaceSendingRulesInput.shape.frequencyCaps)
const WINDOWS_LIMIT = maxItemsOf(zSiteReplaceSendingRulesInput.shape.sendingWindows)

// Where a rule applies: the Channel, or the Channel in one country, named.
function useRuleScope() {
  const { t } = useTranslation()
  const channels = useChannelLabels()
  return (channel: FrequencyCapChannel, country: string | null) =>
    country === null
      ? channels[channel]
      : t(($) => $.settings.sendingRules.inCountry, {
          channel: channels[channel],
          country: countryName(country),
        })
}

function CapLine({ cap }: { cap: FrequencyCap }) {
  const { t } = useTranslation()
  const scope = useRuleScope()
  if (cap.maxMessages === null || cap.periodMinutes === null) {
    return (
      <Text size="sm">
        {t(($) => $.settings.sendingRules.noCap, { scope: scope(cap.channel, cap.country) })}
      </Text>
    )
  }
  const period = periodIn(cap.periodMinutes)
  const periods = {
    days: t(($) => $.settings.sendingRules.periodDays, { count: period.count }),
    hours: t(($) => $.settings.sendingRules.periodHours, { count: period.count }),
    minutes: t(($) => $.settings.sendingRules.periodMinutes, { count: period.count }),
  }
  return (
    <Text size="sm">
      {t(($) => $.settings.sendingRules.capLine, {
        scope: scope(cap.channel, cap.country),
        max: cap.maxMessages,
        period: periods[period.unit],
      })}
    </Text>
  )
}

// A close at 00:00 is the day's end; a day that opens then too is open around the clock.
const END_OF_DAY = '00:00'

// A window's open days with their hours in the User's Regional format, consecutive days with the
// same hours as one run: "Every day around the clock", "Monday–Friday 8:00 AM–8:00 PM, Saturday
// 10:00 AM–6:00 PM".
function WindowLine({ window }: { window: SiteSendingWindow }) {
  const { t, i18n } = useTranslation()
  const { formatLocalTime } = useFormat()
  const scope = useRuleScope()
  const runs = dayRuns(window.days)
  const line = runs.map(({ first, last, opens, closes }) => {
    const hours =
      opens === END_OF_DAY && closes === END_OF_DAY
        ? t(($) => $.settings.sendingRules.allDay)
        : t(($) => $.settings.sendingRules.hours, {
            opens: formatLocalTime(opens),
            closes: formatLocalTime(closes, closes === END_OF_DAY),
          })
    if (runs.length === 1 && first === 'monday' && last === 'sunday') {
      return t(($) => $.settings.sendingRules.everyDay, { hours })
    }
    if (first === last) {
      return t(($) => $.settings.sendingRules.dayHours, {
        day: weekdayName(first, i18n.language),
        hours,
      })
    }
    return t(($) => $.settings.sendingRules.daysHours, {
      first: weekdayName(first, i18n.language),
      last: weekdayName(last, i18n.language),
      hours,
    })
  })
  return (
    <Text size="sm">
      {t(($) => $.settings.sendingRules.windowLine, {
        scope: scope(window.channel, window.country),
        hours: line,
      })}
    </Text>
  )
}

// The Workspace's Frequency caps or Sending windows (ADR 0134, ADR 0137) are each a setting of its
// own, with a form of its own: the replacement sends the rules as read with the one setting changed
// (ADR 0206), so the other goes back as it was. The two forms share this: the form over the rules
// as read and its Save. The server checks what they may hold, and a refusal of a field shows under
// it; a Save it accepts closes the modal.
function useSendingRulesForm(workspaceId: string, onClose: () => void) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetSendingRulesSuspenseQueryOptions(workspaceId),
  )
  const values: SendingRulesValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteReplaceSendingRulesInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesReplaceSendingRules({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.sendingRules.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingRules.saveError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: SendingRulesValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }
  return { form, pending: mutation.isPending }
}

type SendingRulesFormApi = ReturnType<typeof useSendingRulesForm>['form']

// The frame of both forms: the form's submit, its actions, and the leave dialog.
function SendingRulesFrame({
  form,
  pending,
  onClose,
  children,
}: {
  form: SendingRulesFormApi
  pending: boolean
  onClose: () => void
  children: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {children}
          <FormActions onCancel={onClose} loading={pending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}

interface FormProps {
  workspaceId: string
  onClose: () => void
}

function FrequencyCapsForm({ workspaceId, onClose }: FormProps) {
  const { t } = useTranslation()
  const channels = useChannelLabels()
  const { form, pending } = useSendingRulesForm(workspaceId, onClose)
  const { addRef, removeProps } = useRowRemoval()
  const channelOptions = CAP_CHANNELS.map((channel) => ({
    value: channel,
    label: channels[channel],
  }))
  return (
    <SendingRulesFrame form={form} pending={pending} onClose={onClose}>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.sendingRules.capsDescription)}
      </Text>
      <form.AppField name="frequencyCaps" mode="array">
        {(caps) => (
          <>
            {caps.state.value.map((_, i) => (
              // oxlint-disable-next-line react/no-array-index-key -- a cap has no id: its fields are named by its place, as TanStack Form's arrays are
              <Group key={i} align="flex-start" wrap="wrap">
                <form.AppField name={`frequencyCaps[${i}].channel`}>
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.sendingRules.channelLabel)}
                      data={channelOptions}
                      allowDeselect={false}
                      w={140}
                    />
                  )}
                </form.AppField>
                <form.Subscribe
                  selector={(state) =>
                    hasSendingWindow(state.values.frequencyCaps[i]?.channel ?? '')
                  }
                >
                  {(takesCountry) => (
                    <form.AppField name={`frequencyCaps[${i}].country`}>
                      {(field) => (
                        <field.SelectField
                          label={t(($) => $.settings.sendingRules.countryLabel)}
                          placeholder={t(($) => $.settings.sendingRules.everyCountry)}
                          data={countryOptions}
                          disabled={!takesCountry}
                          searchable
                          clearable
                          w={180}
                        />
                      )}
                    </form.AppField>
                  )}
                </form.Subscribe>
                <form.AppField name={`frequencyCaps[${i}].maxMessages`}>
                  {(field) => (
                    <field.NumberField
                      label={t(($) => $.settings.sendingRules.maxMessagesLabel)}
                      placeholder={t(($) => $.settings.sendingRules.noCapPlaceholder)}
                      allowDecimal={false}
                      allowNegative={false}
                      min={MAX_MESSAGES.min}
                      max={MAX_MESSAGES.max}
                      clampBehavior="none"
                      w={140}
                    />
                  )}
                </form.AppField>
                <form.AppField name={`frequencyCaps[${i}].periodMinutes`}>
                  {(field) => (
                    <field.NumberField
                      label={t(($) => $.settings.sendingRules.periodLabel)}
                      description={t(($) => $.settings.sendingRules.periodDescription)}
                      allowDecimal={false}
                      allowNegative={false}
                      min={PERIOD_MINUTES.min}
                      max={PERIOD_MINUTES.max}
                      clampBehavior="none"
                      w={180}
                    />
                  )}
                </form.AppField>
                <CloseButton
                  mt="xl"
                  aria-label={t(($) => $.settings.sendingRules.removeCap)}
                  {...removeProps(caps, i)}
                />
              </Group>
            ))}
            <Group>
              <AddRowButton
                ref={addRef}
                limitReason={
                  caps.state.value.length >= CAPS_LIMIT
                    ? t(($) => $.settings.sendingRules.capsLimitReached, { limit: CAPS_LIMIT })
                    : undefined
                }
                onAdd={() => caps.pushValue(newCap())}
              >
                {t(($) => $.settings.sendingRules.addCap)}
              </AddRowButton>
            </Group>
            <caps.ErrorText />
          </>
        )}
      </form.AppField>
    </SendingRulesFrame>
  )
}

function SendingWindowsForm({ workspaceId, onClose }: FormProps) {
  const { t, i18n } = useTranslation()
  const channels = useChannelLabels()
  const { addRef, removeProps } = useRowRemoval()
  const { form, pending } = useSendingRulesForm(workspaceId, onClose)
  const channelOptions = WINDOW_CHANNELS.map((channel) => ({
    value: channel,
    label: channels[channel],
  }))
  return (
    <SendingRulesFrame form={form} pending={pending} onClose={onClose}>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.sendingRules.windowsDescription)}
      </Text>
      <form.AppField name="sendingWindows" mode="array">
        {(windows) => (
          <>
            {windows.state.value.map((_, i) => (
              // oxlint-disable-next-line react/no-array-index-key -- a window has no id: its fields are named by its place, as TanStack Form's arrays are
              <Stack key={i} gap="xs">
                <form.AppField name={`sendingWindows[${i}].channel`}>
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.sendingRules.channelLabel)}
                      data={channelOptions}
                      allowDeselect={false}
                      w={220}
                    />
                  )}
                </form.AppField>
                <form.AppField name={`sendingWindows[${i}].country`}>
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.sendingRules.countryLabel)}
                      placeholder={t(($) => $.settings.sendingRules.everyCountry)}
                      data={countryOptions}
                      searchable
                      clearable
                      w={220}
                      inputContainer={(input) => (
                        <Group gap="xs" wrap="nowrap">
                          <Box flex={1}>{input}</Box>
                          <CloseButton
                            size="input-sm"
                            aria-label={t(($) => $.settings.sendingRules.removeWindow)}
                            {...removeProps(windows, i)}
                          />
                        </Group>
                      )}
                    />
                  )}
                </form.AppField>
                {WEEKDAYS.map((day) => {
                  const name = weekdayName(day, i18n.language)
                  return (
                    <Group key={day} align="flex-start">
                      <form.AppField name={`sendingWindows[${i}].days.${day}.open`}>
                        {(field) => <field.CheckboxField label={name} w={120} mt="xs" />}
                      </form.AppField>
                      <form.AppField name={`sendingWindows[${i}].days.${day}.opens`}>
                        {(field) => (
                          <field.TimeField
                            aria-label={t(($) => $.settings.sendingRules.opensLabel, {
                              day: name,
                            })}
                            w={120}
                          />
                        )}
                      </form.AppField>
                      <form.AppField name={`sendingWindows[${i}].days.${day}.closes`}>
                        {(field) => (
                          <field.TimeField
                            aria-label={t(($) => $.settings.sendingRules.closesLabel, {
                              day: name,
                            })}
                            w={120}
                          />
                        )}
                      </form.AppField>
                    </Group>
                  )
                })}
                <Divider variant="dashed" />
              </Stack>
            ))}
            <Group>
              <AddRowButton
                ref={addRef}
                limitReason={
                  windows.state.value.length >= WINDOWS_LIMIT
                    ? t(($) => $.settings.sendingRules.windowsLimitReached, {
                        limit: WINDOWS_LIMIT,
                      })
                    : undefined
                }
                onAdd={() => windows.pushValue(newWindow())}
              >
                {t(($) => $.settings.sendingRules.addWindow)}
              </AddRowButton>
            </Group>
            <windows.ErrorText />
          </>
        )}
      </form.AppField>
    </SendingRulesFrame>
  )
}

// The rules as lines of text: the caps and the windows, each a setting with a pencil of its own.
function SendingRules({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetSendingRulesSuspenseQueryOptions(workspace.id),
  )
  // Only an Owner or Admin changes them (ADR 0137); every member reads them.
  const canUpdate = can(workspace, 'workspace:update')
  const errorTitle = t(($) => $.settings.sendingRules.loadError)
  return (
    <DataList>
      <Setting
        label={t(($) => $.settings.sendingRules.capsTitle)}
        value={
          data.frequencyCaps.length === 0 ? (
            <Text size="sm">{t(($) => $.settings.sendingRules.noCaps)}</Text>
          ) : (
            <Stack gap={2}>
              {data.frequencyCaps.map((cap) => (
                <CapLine key={`${cap.channel}-${cap.country}`} cap={cap} />
              ))}
            </Stack>
          )
        }
        editLabel={canUpdate ? t(($) => $.settings.sendingRules.editCaps) : undefined}
        size="xl"
        errorTitle={errorTitle}
        renderForm={(close) => <FrequencyCapsForm workspaceId={workspace.id} onClose={close} />}
      />
      <Setting
        label={t(($) => $.settings.sendingRules.windowsTitle)}
        value={
          data.sendingWindows.length === 0 ? (
            <Text size="sm">{t(($) => $.settings.sendingRules.noWindows)}</Text>
          ) : (
            <Stack gap={2}>
              {data.sendingWindows.map((window) => (
                <WindowLine key={`${window.channel}-${window.country}`} window={window} />
              ))}
            </Stack>
          )
        }
        editLabel={canUpdate ? t(($) => $.settings.sendingRules.editWindows) : undefined}
        size="lg"
        errorTitle={errorTitle}
        renderForm={(close) => <SendingWindowsForm workspaceId={workspace.id} onClose={close} />}
      />
    </DataList>
  )
}

// SendingRulesSection holds the Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137)
// as text, with a pencil that opens their form. It says that the Workspace answers for its
// compliance: the defaults are not legal advice.
export function SendingRulesSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.sendingRules.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.sendingRules.compliance)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.sendingRules.loadError)}
      >
        <SendingRules workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}
