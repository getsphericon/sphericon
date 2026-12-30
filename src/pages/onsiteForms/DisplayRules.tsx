import {
  Checkbox,
  Fieldset,
  NativeSelect,
  Radio,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { pickBy } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { isBehind } from '../../components/segments/pinnedVersion.ts'
import type { Refusal } from '../../forms/refusals.ts'
import { SiteOnsiteFormDefinition as zSiteOnsiteFormDefinition } from '../../generated/site-orval/forms.ts'
import {
  FormVisitKind,
  SiteOnsiteFormAudience,
  SiteOnsiteFormCloseFrequency,
  SiteOnsiteFormDevice,
  SiteOnsiteFormPriority,
  SiteOnsiteFormURLMatch as SiteOnsiteFormUrlMatch,
} from '../../generated/site-orval/models.ts'
import type {
  FormEntryCampaign,
  SiteOnsiteFormDetail,
  SiteOnsiteFormEditableDefinition,
  SiteOnsiteFormFormat,
  SiteOnsiteFormReadURLRule as SiteOnsiteFormReadUrlRule,
} from '../../generated/site-orval/models.ts'
import { getSiteSegmentsGetQueryOptions } from '../../generated/site-orval/site-segments/site-segments.ts'
import { boundsOf } from '../../utils/bounds.ts'

type Definition = SiteOnsiteFormEditableDefinition
type OptionalRules = Omit<Definition, 'content' | 'audience'>
type RulePatch = { [Key in keyof OptionalRules]?: OptionalRules[Key] | undefined } & Pick<
  Partial<Definition>,
  'audience'
>
interface Choice<Value extends string> {
  value: Value
  label: string
}

const fields = zSiteOnsiteFormDefinition.shape

function choices<Value extends string>(
  values: Record<string, Value>,
  labels: Record<NoInfer<Value>, string>,
): Choice<Value>[] {
  return Object.values(values).map((value) => ({ value, label: labels[value] }))
}

function RuleSelect<Value extends string>({
  label,
  value,
  options,
  error,
  onChange,
}: {
  label: string
  value: NoInfer<Value>
  options: Choice<Value>[]
  error?: ReactNode
  onChange: (value: NoInfer<Value>) => void
}) {
  return (
    <NativeSelect
      label={label}
      data={options}
      error={error}
      value={value}
      onChange={(event) => {
        const selected = options.find((option) => option.value === event.currentTarget.value)
        if (selected) {
          onChange(selected.value)
        }
      }}
    />
  )
}

function RuleNumber({
  label,
  value,
  min,
  max,
  placeholder,
  error,
  onChange,
}: {
  label: string
  value?: number | undefined
  min: number
  max: number
  placeholder?: string
  error?: ReactNode
  onChange: (value: number | undefined) => void
}) {
  return (
    <TextInput
      type="number"
      label={label}
      value={value ?? ''}
      min={min}
      max={max}
      placeholder={placeholder}
      error={error}
      onChange={(event) => {
        const input = event.currentTarget
        onChange(input.value === '' ? undefined : input.valueAsNumber)
      }}
    />
  )
}

function URLMatch({
  label,
  valueLabel,
  rule,
  error,
  onChange,
}: {
  label: string
  valueLabel: string
  rule?: SiteOnsiteFormReadUrlRule | undefined
  error?: ReactNode
  onChange: (rule: SiteOnsiteFormReadUrlRule | undefined) => void
}) {
  const { t } = useTranslation()
  return (
    <>
      <RuleSelect<SiteOnsiteFormReadUrlRule['operator'] | ''>
        label={label}
        value={rule?.operator ?? ''}
        options={[
          { value: '', label: t(($) => $.onsiteForms.display.any) },
          ...choices(SiteOnsiteFormUrlMatch, {
            equals: t(($) => $.onsiteForms.display.equals),
            contains: t(($) => $.onsiteForms.display.contains),
            startsWith: t(($) => $.onsiteForms.display.startsWith),
            wildcard: t(($) => $.onsiteForms.display.wildcard),
          }),
        ]}
        onChange={(operator) =>
          onChange(operator ? { operator, value: rule?.value ?? '' } : undefined)
        }
      />
      {rule && (
        <TextInput
          label={valueLabel}
          error={error}
          value={rule.value}
          required
          onChange={(event) => onChange({ ...rule, value: event.currentTarget.value })}
        />
      )}
    </>
  )
}

// The version of the Segment the live version of the form pinned at Publish (ADR 0316), beside the
// draft that follows the latest one, and a mark when the Segment has a newer version: publishing
// the draft adopts it.
function PinnedSegmentVersion({
  workspaceId,
  live,
}: {
  workspaceId: string
  live: NonNullable<SiteOnsiteFormDetail['liveSegment']>
}) {
  const { t } = useTranslation()
  const segment = useQuery({
    ...getSiteSegmentsGetQueryOptions(workspaceId, live.segmentId),
    retry: false,
  })
  const latest = segment.data?.version
  return (
    <Stack gap={0}>
      <Text size="sm">
        {t(($) => $.onsiteForms.display.pinnedVersion, { version: live.segmentVersion })}
      </Text>
      {isBehind(live.segmentVersion, latest) && (
        <Text size="sm" c="orange">
          {t(($) => $.onsiteForms.display.newerVersion, { version: latest })}
        </Text>
      )}
    </Stack>
  )
}

// Where an embedded form stands, or how and when another one opens.
function OpenRules({
  format,
  definition,
  errorAt,
  update,
}: {
  format: SiteOnsiteFormFormat
  definition: Definition
  errorAt: (path: string) => ReactNode
  update: (patch: RulePatch) => void
}) {
  const { t } = useTranslation()
  // An embedded form is part of the page: it has a place there and no moment of its own.
  if (format === 'embedded') {
    return (
      <TextInput
        label={t(($) => $.onsiteForms.placement)}
        description={t(($) => $.onsiteForms.placementDescription)}
        error={errorAt('placement')}
        required
        value={definition.placement ?? ''}
        onChange={(event) => update({ placement: event.currentTarget.value || undefined })}
      />
    )
  }
  let mode: 'automatic' | 'site' | 'selector' = 'automatic'
  if (definition.clickSelector !== undefined) {
    mode = 'selector'
  } else if (definition.manual) {
    mode = 'site'
  }

  return (
    <>
      <Radio.Group
        label={t(($) => $.onsiteForms.display.open)}
        withBlockChildren
        value={mode}
        onChange={(value) =>
          update({
            manual: value === 'automatic' ? undefined : true,
            clickSelector: value === 'selector' ? '' : undefined,
            delaySeconds: undefined,
            scrollPercent: undefined,
            exitIntent: undefined,
            event: undefined,
          })
        }
      >
        <Stack gap="xs">
          <Radio value="automatic" label={t(($) => $.onsiteForms.display.automatic)} />
          <Radio value="selector" label={t(($) => $.onsiteForms.display.selector)} />
          <Radio value="site" label={t(($) => $.onsiteForms.display.site)} />
        </Stack>
      </Radio.Group>
      {mode === 'automatic' && (
        <Fieldset legend={t(($) => $.onsiteForms.display.triggers)}>
          <Stack>
            <Text size="sm" c="dimmed">
              {t(($) => $.onsiteForms.display.automaticHint)}
            </Text>
            <SimpleGrid cols={{ base: 1, sm: 2 }}>
              <RuleNumber
                label={t(($) => $.onsiteForms.display.delay)}
                error={errorAt('delaySeconds')}
                value={definition.delaySeconds}
                {...boundsOf(fields.delaySeconds.unwrap())}
                onChange={(delaySeconds) => update({ delaySeconds })}
              />
              <RuleNumber
                label={t(($) => $.onsiteForms.display.scroll)}
                error={errorAt('scrollPercent')}
                value={definition.scrollPercent}
                {...boundsOf(fields.scrollPercent.unwrap())}
                onChange={(scrollPercent) => update({ scrollPercent })}
              />
              <TextInput
                label={t(($) => $.onsiteForms.display.event)}
                error={errorAt('event')}
                value={definition.event ?? ''}
                onChange={(event) => update({ event: event.currentTarget.value || undefined })}
              />
            </SimpleGrid>
            <Checkbox
              label={t(($) => $.onsiteForms.display.exit)}
              description={t(($) => $.onsiteForms.display.exitHint)}
              checked={definition.exitIntent ?? false}
              onChange={(event) => update({ exitIntent: event.currentTarget.checked || undefined })}
            />
          </Stack>
        </Fieldset>
      )}
      {mode === 'selector' && (
        <TextInput
          label={t(($) => $.onsiteForms.display.cssSelector)}
          error={errorAt('clickSelector')}
          required
          value={definition.clickSelector ?? ''}
          onChange={(event) => update({ clickSelector: event.currentTarget.value })}
        />
      )}
    </>
  )
}

export function DisplayRules({
  format,
  workspaceId,
  liveSegment,
  definition,
  savedDefinition,
  issues,
  onChange,
}: {
  format: SiteOnsiteFormFormat
  workspaceId: string
  liveSegment: SiteOnsiteFormDetail['liveSegment']
  definition: Definition
  savedDefinition: Definition
  issues: readonly Refusal[]
  onChange: (value: Definition) => void
}) {
  const { t } = useTranslation()
  function errorAt(path: string, parent?: string) {
    const message = issues.find((issue) => issue.path === path || issue.path === parent)?.message
    return message && <span role="alert">{message}</span>
  }

  function update(patch: RulePatch) {
    const next = Object.assign({ ...definition }, patch)
    for (const [key, value] of Object.entries(patch)) {
      if (value === undefined) {
        Reflect.deleteProperty(next, key)
      }
    }
    onChange(next)
  }

  const originalAudience = savedDefinition.audience
  const audiences: Choice<Definition['audience']>[] = [
    { value: SiteOnsiteFormAudience.anonymous, label: t(($) => $.onsiteForms.display.anonymous) },
    { value: SiteOnsiteFormAudience.everyone, label: t(($) => $.onsiteForms.display.everyone) },
    { value: SiteOnsiteFormAudience.known, label: t(($) => $.onsiteForms.display.known) },
  ]
  if (originalAudience === 'inSegment' || originalAudience === 'notInSegment') {
    audiences.push({
      value: originalAudience,
      label: t(($) => $.onsiteForms.display[originalAudience]),
    })
  }

  const campaignFields: { key: keyof FormEntryCampaign; label: string }[] = [
    { key: 'source', label: t(($) => $.onsiteForms.display.source) },
    { key: 'medium', label: t(($) => $.onsiteForms.display.medium) },
    { key: 'campaign', label: t(($) => $.onsiteForms.display.campaign) },
    { key: 'term', label: t(($) => $.onsiteForms.display.term) },
    { key: 'content', label: t(($) => $.onsiteForms.display.content) },
  ]
  const schedule = definition.schedule
  const frequency = definition.closeFrequency ?? 'afterDays'

  return (
    <Stack>
      <OpenRules format={format} definition={definition} errorAt={errorAt} update={update} />
      {format === 'popup' && (
        <Checkbox
          label={t(($) => $.onsiteForms.display.direct)}
          description={t(($) => $.onsiteForms.display.teaser)}
          checked={definition.showPopupDirectly ?? false}
          onChange={(event) =>
            update({ showPopupDirectly: event.currentTarget.checked || undefined })
          }
        />
      )}

      <Fieldset legend={t(($) => $.onsiteForms.display.conditions)}>
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <Stack>
            <URLMatch
              label={t(($) => $.onsiteForms.display.include)}
              error={errorAt('urlInclude.value')}
              valueLabel={t(($) => $.onsiteForms.display.includeValue)}
              rule={definition.urlInclude}
              onChange={(urlInclude) => update({ urlInclude })}
            />
            <URLMatch
              label={t(($) => $.onsiteForms.display.exclude)}
              error={errorAt('urlExclude.value')}
              valueLabel={t(($) => $.onsiteForms.display.excludeValue)}
              rule={definition.urlExclude}
              onChange={(urlExclude) => update({ urlExclude })}
            />
            <RuleSelect<NonNullable<Definition['device']> | ''>
              label={t(($) => $.onsiteForms.display.device)}
              error={errorAt('device')}
              value={definition.device ?? ''}
              options={[
                { value: '', label: t(($) => $.onsiteForms.display.any) },
                ...choices(SiteOnsiteFormDevice, {
                  desktop: t(($) => $.onsiteForms.desktop),
                  mobile: t(($) => $.onsiteForms.phone),
                }),
              ]}
              onChange={(device) => update({ device: device || undefined })}
            />
            <RuleSelect
              label={t(($) => $.onsiteForms.display.audience)}
              error={errorAt('audience')}
              value={definition.audience}
              options={audiences}
              onChange={(audience) =>
                update({
                  audience,
                  segmentId: audience === originalAudience ? savedDefinition.segmentId : undefined,
                })
              }
            />
            {liveSegment && <PinnedSegmentVersion workspaceId={workspaceId} live={liveSegment} />}
          </Stack>
          <Stack>
            <RuleNumber
              label={t(($) => $.onsiteForms.display.pages)}
              error={errorAt('minPages')}
              value={definition.minPages}
              {...boundsOf(fields.minPages.unwrap())}
              onChange={(minPages) => update({ minPages })}
            />
            <RuleSelect<NonNullable<Definition['visitor']> | ''>
              label={t(($) => $.onsiteForms.display.visit)}
              error={errorAt('visitor')}
              value={definition.visitor ?? ''}
              options={[
                { value: '', label: t(($) => $.onsiteForms.display.any) },
                ...choices(FormVisitKind, {
                  new: t(($) => $.onsiteForms.display.newVisit),
                  returning: t(($) => $.onsiteForms.display.returning),
                }),
              ]}
              onChange={(visitor) => update({ visitor: visitor || undefined })}
            />
            <URLMatch
              label={t(($) => $.onsiteForms.display.referrer)}
              error={errorAt('entryReferrer.value')}
              valueLabel={t(($) => $.onsiteForms.display.referrerValue)}
              rule={definition.entryReferrer}
              onChange={(entryReferrer) => update({ entryReferrer })}
            />
            {campaignFields.map(({ key, label }) => (
              <TextInput
                key={key}
                label={label}
                error={errorAt(`entryCampaign.${key}`)}
                value={definition.entryCampaign?.[key] ?? ''}
                onChange={(event) => {
                  const campaign = pickBy(
                    { ...definition.entryCampaign, [key]: event.currentTarget.value },
                    Boolean,
                  )
                  update({ entryCampaign: Object.keys(campaign).length > 0 ? campaign : undefined })
                }}
              />
            ))}
          </Stack>
        </SimpleGrid>
      </Fieldset>

      <Fieldset legend={t(($) => $.onsiteForms.display.schedule)}>
        <Stack>
          <Checkbox
            label={t(($) => $.onsiteForms.display.scheduleDisplay)}
            checked={schedule !== undefined}
            onChange={(event) =>
              update({
                schedule: event.currentTarget.checked ? { startsAt: '', endsAt: '' } : undefined,
              })
            }
          />
          {schedule && (
            <>
              <Text size="sm" c="dimmed">
                {t(($) => $.onsiteForms.display.scheduleHint)}
              </Text>
              <SimpleGrid cols={{ base: 1, sm: 2 }}>
                <TextInput
                  label={t(($) => $.onsiteForms.display.startsAt)}
                  error={errorAt('schedule.startsAt')}
                  required
                  value={schedule.startsAt}
                  onChange={(event) =>
                    update({ schedule: { ...schedule, startsAt: event.currentTarget.value } })
                  }
                />
                <TextInput
                  label={t(($) => $.onsiteForms.display.endsAt)}
                  error={errorAt('schedule.endsAt', 'schedule')}
                  required
                  value={schedule.endsAt}
                  onChange={(event) =>
                    update({ schedule: { ...schedule, endsAt: event.currentTarget.value } })
                  }
                />
              </SimpleGrid>
            </>
          )}
        </Stack>
      </Fieldset>

      <Fieldset legend={t(($) => $.onsiteForms.display.priorityAndFrequency)}>
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <RuleSelect
            label={t(($) => $.onsiteForms.display.priority)}
            error={errorAt('priority')}
            value={definition.priority ?? 'normal'}
            options={choices(SiteOnsiteFormPriority, {
              high: t(($) => $.onsiteForms.display.high),
              normal: t(($) => $.onsiteForms.display.normal),
              low: t(($) => $.onsiteForms.display.low),
            })}
            onChange={(priority) => update({ priority })}
          />
          <RuleSelect
            label={t(($) => $.onsiteForms.display.return)}
            error={errorAt('closeFrequency')}
            value={frequency}
            options={choices(SiteOnsiteFormCloseFrequency, {
              afterDays: t(($) => $.onsiteForms.display.afterDays),
              nextVisit: t(($) => $.onsiteForms.display.nextVisit),
              never: t(($) => $.onsiteForms.display.never),
            })}
            onChange={(closeFrequency) => update({ closeFrequency })}
          />
          {frequency === 'afterDays' && (
            <RuleNumber
              label={t(($) => $.onsiteForms.display.waitDays)}
              error={errorAt('closeFrequencyDays')}
              value={definition.closeFrequencyDays}
              {...boundsOf(fields.closeFrequencyDays.unwrap())}
              placeholder="7"
              onChange={(closeFrequencyDays) => update({ closeFrequencyDays })}
            />
          )}
        </SimpleGrid>
      </Fieldset>
    </Stack>
  )
}
