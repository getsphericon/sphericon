import { Group, NumberInput, Select, Text } from '@mantine/core'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { useQuery } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { siteWorkspacesGetRevenueSettingsOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zOrderRevenueTestInput } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { minorUnitDigits } from '../../utils/money.ts'
import { orderRevenue, orderRevenueOf } from './condition.ts'
import { LineFilterButton } from './LineFilterButton.tsx'
import type { ValueEditorContext } from './valueEditorContext.ts'

const CURRENCIES = Intl.supportedValuesOf('currency')
const leastDays = zOrderRevenueTestInput.shape.withinDays.unwrap().minValue ?? undefined

const AMOUNT_WIDTH = 120
const CURRENCY_WIDTH = 96
const DAYS_WIDTH = 72

// A typed number, or nothing for a cleared input.
function typed(input: unknown): number | undefined {
  return typeof input === 'number' ? input : undefined
}

// OrderRevenueEditor is the value editor of the net revenue of Orders (ADR 0162): the amount, typed
// in the currency's units and held in its minor unit, the currency of the Orders summed, and the
// window in days back from now, blank for all time. It reads "[at least] 500 EUR in the last 90
// days". The currency is the Workspace's reporting currency at first and is listed first, and a
// choice is required when the Workspace has none: the test names its currency, so a later change of
// the reporting currency changes nothing here.
export function OrderRevenueEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const context: ValueEditorContext = props.context ?? {}
  const { workspaceId } = context
  const settings = useQuery({
    ...siteWorkspacesGetRevenueSettingsOptions({ path: { workspaceId: workspaceId ?? '' } }),
    enabled: workspaceId !== undefined,
  })
  const reporting = settings.data?.reportingCurrency ?? undefined
  const value = orderRevenue(props.value)
  const digits = minorUnitDigits(value.currency ?? reporting ?? 'USD', locale)
  const change = (next: ReturnType<typeof orderRevenue>) =>
    props.handleOnChange(orderRevenueOf(next))

  // A new test starts in the reporting currency, which the user may change.
  useEffect(() => {
    if (value.currency === undefined && reporting !== undefined) {
      props.handleOnChange(
        orderRevenueOf({
          amount: value.amount,
          currency: reporting,
          withinDays: value.withinDays,
          filter: value.filter,
        }),
      )
    }
  }, [value.currency, value.amount, value.withinDays, value.filter, reporting, props])

  // The currencies, the reporting one first.
  const currencies =
    reporting === undefined ? CURRENCIES : [reporting, ...CURRENCIES.filter((c) => c !== reporting)]

  const chooseCurrency = (currency: string | null) => {
    if (currency === null) {
      return
    }
    // The typed figure stays: 500 in euros is 500 in dollars, in the units of the new currency.
    const major = value.amount === undefined ? undefined : value.amount / 10 ** digits
    const amount =
      major === undefined ? undefined : Math.round(major * 10 ** minorUnitDigits(currency, locale))
    change({ ...value, amount, currency })
  }

  return (
    <Group gap="xs" wrap="nowrap">
      {value.filter === undefined ? null : (
        <Text size="sm" c="dimmed">
          {t(($) => $.segments.orderRevenueWithLines)}
        </Text>
      )}
      <NumberInput
        w={AMOUNT_WIDTH}
        hideControls
        aria-label={t(($) => $.segments.orderRevenueAmountLabel)}
        placeholder={t(($) => $.segments.orderRevenueAmountLabel)}
        min={0}
        decimalScale={digits}
        allowNegative={false}
        value={value.amount === undefined ? '' : value.amount / 10 ** digits}
        error={value.amount === undefined ? t(($) => $.validation.required) : undefined}
        onChange={(input) => {
          const major = typed(input)
          change({
            ...value,
            amount: major === undefined ? undefined : Math.round(major * 10 ** digits),
          })
        }}
      />
      <Select
        w={CURRENCY_WIDTH}
        aria-label={t(($) => $.segments.orderRevenueCurrencyLabel)}
        placeholder={t(($) => $.segments.orderRevenueCurrencyPlaceholder)}
        data={currencies}
        searchable
        allowDeselect={false}
        value={value.currency ?? null}
        error={value.currency === undefined ? t(($) => $.validation.required) : undefined}
        onChange={chooseCurrency}
      />
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.eventWindowLead)}
      </Text>
      <NumberInput
        w={DAYS_WIDTH}
        hideControls
        aria-label={t(($) => $.segments.eventWindowLabel)}
        placeholder={t(($) => $.segments.eventWindowEver)}
        {...(leastDays === undefined ? {} : { min: leastDays })}
        allowDecimal={false}
        allowNegative={false}
        value={value.withinDays ?? ''}
        onChange={(input) => change({ ...value, withinDays: typed(input) })}
      />
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.eventWindowDays, { count: value.withinDays ?? 0 })}
      </Text>
      <LineFilterButton
        context={context}
        filter={value.filter}
        onChange={(filter) => change({ ...value, filter })}
      />
    </Group>
  )
}
