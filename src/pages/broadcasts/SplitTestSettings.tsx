import { Fieldset, Group } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import {
  SplitTestHoursMax,
  SplitTestHoursMin,
  SplitTestShareMax,
  SplitTestShareMin,
} from '../../generated/site-orval/forms.ts'
import { WinnerMetric } from '../../generated/site-orval/models.ts'
import type { SiteSplitTestDefaults } from '../../generated/site-orval/models.ts'
import type { BroadcastValues } from './broadcastValues.ts'
import { defaultHours, hoursAfterMetric } from './splitTestDefaults.ts'

// What the server takes for a setting left empty (ADR 0152), as the Broadcast carries it: a
// Channel's edit page hands it to its form. The values here only type the prop.
export const splitTestProps: { splitTestDefaults: SiteSplitTestDefaults } = {
  splitTestDefaults: {
    testShare: 0,
    winnerMetric: WinnerMetric.click_rate,
    testDuration: { onClickRate: 0, onRevenue: 0 },
  },
}

type SplitSettings = Pick<BroadcastValues, 'testShare' | 'winnerMetric' | 'testDuration'>
const blankSettings: SplitSettings = { testShare: null, winnerMetric: null, testDuration: null }

// The settings of a Split test, the same on every Channel (ADR 0152): the share of the audience
// that is tested, what the Winner is picked by and how long the test lasts. An empty one takes its
// default. A form renders it with `fields={SPLIT_SETTINGS}`.
export const SplitTestSettings = withFieldGroup({
  defaultValues: blankSettings,
  props: splitTestProps,
  render: function Render({ group, splitTestDefaults }) {
    const { t } = useTranslation()
    const metric = useSelector(group.store, (state) => state.values.winnerMetric)
    return (
      <Fieldset legend={t(($) => $.broadcasts.splitTest.title)}>
        <Group grow align="flex-start">
          <group.AppField name="testShare">
            {(field) => (
              <field.NumberField
                label={t(($) => $.broadcasts.splitTest.testShareLabel)}
                description={t(($) => $.broadcasts.splitTest.testShareDescription)}
                placeholder={String(splitTestDefaults.testShare)}
                min={SplitTestShareMin}
                max={SplitTestShareMax}
                suffix="%"
              />
            )}
          </group.AppField>
          <group.AppField
            name="winnerMetric"
            listeners={{
              onChange: ({ value }) =>
                group.setFieldValue('testDuration', (hours) =>
                  hoursAfterMetric(hours, splitTestDefaults, value),
                ),
            }}
          >
            {(field) => (
              <field.SelectField
                label={t(($) => $.broadcasts.splitTest.winnerMetricLabel)}
                description={t(($) => $.broadcasts.splitTest.winnerMetricDescription)}
                placeholder={t(
                  ($) => $.broadcasts.splitTest.metrics[splitTestDefaults.winnerMetric],
                )}
                data={Object.values(WinnerMetric).map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.splitTest.metrics[value]),
                }))}
              />
            )}
          </group.AppField>
          <group.AppField name="testDuration">
            {(field) => (
              <field.NumberField
                label={t(($) => $.broadcasts.splitTest.testDurationLabel)}
                description={t(($) => $.broadcasts.splitTest.testDurationDescription)}
                placeholder={String(defaultHours(splitTestDefaults, metric))}
                min={SplitTestHoursMin}
                max={SplitTestHoursMax}
              />
            )}
          </group.AppField>
        </Group>
      </Fieldset>
    )
  },
})

export const SPLIT_SETTINGS = {
  testShare: 'testShare',
  winnerMetric: 'winnerMetric',
  testDuration: 'testDuration',
} as const
