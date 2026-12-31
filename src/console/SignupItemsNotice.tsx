import { Alert, Group, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ButtonLink } from '../components/RouterLink.tsx'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import { getStaffSignUpItemsListQueryOptions } from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

// SignupItemsNotice warns the Staff who may read the Sign-up items, on every page of the Staff console, of
// each one without a line: an item from before items had one (ADR 0407), which sign-up does not ask,
// a required acceptance too. It cannot be dismissed: it goes once each has a line or is deleted.
export function SignupItemsNotice() {
  const { t } = useTranslation()
  const canRead = useStaffAccess()(StaffPermission.signup_itemsread)
  const items = useQuery({
    ...getStaffSignUpItemsListQueryOptions(),
    enabled: canRead,
    retry: false,
  })
  const keys = (items.data?.items ?? [])
    .filter((item) => item.currentVersion === undefined)
    .map((item) => item.key)

  if (!canRead || keys.length === 0) {
    return null
  }
  return (
    <Alert color="yellow" title={t(($) => $.console.signupItems.notice.title)} mb="md">
      <Group justify="space-between" align="flex-end">
        <Text size="sm" maw={720}>
          {t(($) => $.console.signupItems.notice.description, { keys })}
        </Text>
        <ButtonLink to={consoleSignupItemsRoute.to} variant="default">
          {t(($) => $.console.signupItems.notice.open)}
        </ButtonLink>
      </Group>
    </Alert>
  )
}
