import { Button, CloseButton, Divider, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../../forms/showFieldErrors.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteWorkspacesGetSendingRulesOptions,
  siteWorkspacesReplaceSendingRulesMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  FrequencyCap,
  FrequencyCapChannel,
  SiteSendingWindow,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import {
  zFrequencyCapMaxMessages,
  zFrequencyCapPeriodMinutes,
  zSiteReplaceSendingRulesInput,
} from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { boundsOf } from '../../../utils/bounds.ts'
import { countryOptions } from '../../../utils/countries.ts'
import { weekdayName } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'
import { takesCountry } from '../../../utils/sendingRules.ts'
import { useChannelNames } from './sendingRuleNames.ts'
import { CAP_CHANNELS, newCap, newWindow, periodIn, WEEKDAYS } from './sendingRules.ts'
import type { SendingRulesValues } from './sendingRules.ts'

// The bounds the contract declares, read off its generated schemas.
const MAX_MESSAGES = boundsOf(zFrequencyCapMaxMessages)
const PERIOD_MINUTES = boundsOf(zFrequencyCapPeriodMinutes)

// Where a rule applies: the Channel, or the Channel in one country.
function useRuleScope() {
  const { t } = useTranslation()
  const channels = useChannelNames()
  return (channel: FrequencyCapChannel, country: string | null) =>
    country === null
      ? channels[channel]
      : t(($) => $.settings.sendingRules.inCountry, { channel: channels[channel], country })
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

// A close at 00:00 is the day's end, which the line reads as 24:00.
const END_OF_DAY = '00:00'

// A window's open days with their hours.
function WindowLine({ window }: { window: SiteSendingWindow }) {
  const { t, i18n } = useTranslation()
  const scope = useRuleScope()
  const hours = WEEKDAYS.filter((day) => window.days[day].open)
    .map((day) =>
      t(($) => $.settings.sendingRules.dayHours, {
        day: weekdayName(day, i18n.language),
        opens: window.days[day].opens,
        closes: window.days[day].closes === END_OF_DAY ? '24:00' : window.days[day].closes,
      }),
    )
    .join(', ')
  return (
    <Text size="sm">
      {t(($) => $.settings.sendingRules.windowLine, {
        scope: scope(window.channel, window.country),
        hours,
      })}
    </Text>
  )
}

// The form of the Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137) over the
// rules as read. The server checks what they may hold, and a refusal of a field shows under it; a
// Save it accepts closes the modal.
function SendingRulesForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t, i18n } = useTranslation()
  const channels = useChannelNames()
  const path = { workspaceId }
  const { data } = useSuspenseQuery(siteWorkspacesGetSendingRulesOptions({ path }))
  const values: SendingRulesValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteReplaceSendingRulesInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteWorkspacesReplaceSendingRulesMutation(),
    successMessage: t(($) => $.settings.sendingRules.saved),
    errorTitle: t(($) => $.settings.sendingRules.saveError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: SendingRulesValues) {
    mutation.mutate({ path, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const capChannels = useSelector(form.store, (state) =>
    state.values.frequencyCaps.map((cap) => cap.channel),
  )
  const channelOptions = CAP_CHANNELS.map((channel) => ({
    value: channel,
    label: channels[channel],
  }))

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Title order={5}>{t(($) => $.settings.sendingRules.capsTitle)}</Title>
          <Text size="sm" c="dimmed">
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
                    <form.AppField name={`frequencyCaps[${i}].country`}>
                      {(field) => (
                        <field.SelectField
                          label={t(($) => $.settings.sendingRules.countryLabel)}
                          placeholder={t(($) => $.settings.sendingRules.everyCountry)}
                          data={countryOptions}
                          disabled={!takesCountry(capChannels[i] ?? '')}
                          searchable
                          clearable
                          w={180}
                        />
                      )}
                    </form.AppField>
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
                      onClick={() => caps.removeValue(i)}
                    />
                  </Group>
                ))}
                <Group>
                  <Button variant="default" onClick={() => caps.pushValue(newCap())}>
                    {t(($) => $.settings.sendingRules.addCap)}
                  </Button>
                </Group>
                <caps.ErrorText />
              </>
            )}
          </form.AppField>
          <Divider />
          <Title order={5}>{t(($) => $.settings.sendingRules.windowsTitle)}</Title>
          <Text size="sm" c="dimmed">
            {t(($) => $.settings.sendingRules.windowsDescription)}
          </Text>
          <form.AppField name="sendingWindows" mode="array">
            {(windows) => (
              <>
                {windows.state.value.map((_, i) => (
                  // oxlint-disable-next-line react/no-array-index-key -- a window has no id: its fields are named by its place, as TanStack Form's arrays are
                  <Stack key={i} gap="xs">
                    <Group align="flex-end">
                      <form.AppField name={`sendingWindows[${i}].country`}>
                        {(field) => (
                          <field.SelectField
                            label={t(($) => $.settings.sendingRules.countryLabel)}
                            placeholder={t(($) => $.settings.sendingRules.everyCountry)}
                            data={countryOptions}
                            searchable
                            clearable
                            w={180}
                          />
                        )}
                      </form.AppField>
                      <CloseButton
                        mb={4}
                        aria-label={t(($) => $.settings.sendingRules.removeWindow)}
                        onClick={() => windows.removeValue(i)}
                      />
                    </Group>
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
                  <Button variant="default" onClick={() => windows.pushValue(newWindow())}>
                    {t(($) => $.settings.sendingRules.addWindow)}
                  </Button>
                </Group>
                <windows.ErrorText />
              </>
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

function SendingRules({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const { data } = useSuspenseQuery(
    siteWorkspacesGetSendingRulesOptions({ path: { workspaceId: workspace.id } }),
  )
  return (
    <Stack gap="xs">
      <Text size="sm" fw={500}>
        {t(($) => $.settings.sendingRules.capsTitle)}
      </Text>
      {data.frequencyCaps.length === 0 ? (
        <Text size="sm">{t(($) => $.settings.sendingRules.noCaps)}</Text>
      ) : (
        data.frequencyCaps.map((cap) => <CapLine key={`${cap.channel}-${cap.country}`} cap={cap} />)
      )}
      <Text size="sm" fw={500}>
        {t(($) => $.settings.sendingRules.windowsTitle)}
      </Text>
      {data.sendingWindows.length === 0 ? (
        <Text size="sm">{t(($) => $.settings.sendingRules.noWindows)}</Text>
      ) : (
        data.sendingWindows.map((window) => (
          <WindowLine key={`${window.channel}-${window.country}`} window={window} />
        ))
      )}
      {/* Only an Owner or Admin changes them (ADR 0137); every member reads them. */}
      {can(workspace, 'workspace:update') ? (
        <Group>
          <Button variant="light" onClick={open}>
            {t(($) => $.settings.sendingRules.change)}
          </Button>
        </Group>
      ) : null}
      <Modal
        opened={opened}
        onClose={close}
        title={t(($) => $.settings.sendingRules.formTitle)}
        size="xl"
      >
        {opened && (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.sendingRules.loadError)}
          >
            <SendingRulesForm workspaceId={workspace.id} onClose={close} />
          </QueryBoundary>
        )}
      </Modal>
    </Stack>
  )
}

// SendingRulesSection holds the Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137)
// as text, with a Change action that opens their form. It says that the Workspace answers for its
// compliance: the defaults are not legal advice.
export function SendingRulesSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.settings.sendingRules.title)}</Title>
      <Text size="sm" c="dimmed">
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
