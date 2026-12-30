import { Radio, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../../../../forms/useAppForm.ts'
import { SiteWarehouseFeedInterval } from '../../../../generated/site-orval/models.ts'
import { useIntervalLabels } from './warehouseFeedIntervals.ts'

const threeHours: { interval: SiteWarehouseFeedInterval } = { interval: '3h' }

// How often a Warehouse feed is loaded, for the form that turns it on and the one that changes it; a form
// renders it with `fields={{ interval: 'interval' }}`.
export const WarehouseFeedIntervalField = withFieldGroup({
  defaultValues: threeHours,
  render: function Render({ group }) {
    const { t } = useTranslation()
    const labels = useIntervalLabels()
    return (
      <group.AppField name="interval">
        {(field) => (
          <field.RadioGroupField
            required
            label={t(($) => $.settings.warehouseFeed.interval)}
            withBlockChildren
          >
            <Stack gap="xs">
              {Object.values(SiteWarehouseFeedInterval).map((interval) => (
                <Radio key={interval} value={interval} label={labels[interval]} />
              ))}
            </Stack>
          </field.RadioGroupField>
        )}
      </group.AppField>
    )
  },
})
