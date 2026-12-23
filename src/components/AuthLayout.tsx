import { Anchor, Box, Flex, Group, Image, List, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconCheck } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { docsLink } from '../utils/docs.ts'
import { CenteredLayout } from './CenteredLayout.tsx'
import { Icon } from './Icon.tsx'

// The product's mark beside its name, at the size of the heading it stands for.
function Brand({ size, heading }: { size: number; heading: 'h2' | 'h3' }) {
  const { t } = useTranslation()
  return (
    <Group gap="sm" wrap="nowrap">
      <Image src="/favicon.svg" alt="" w={size} h={size} />
      <Text fz={heading} lh={heading} fw="bold">
        {t(($) => $.authLayout.name)}
      </Text>
    </Group>
  )
}

// AuthLayout frames a sign-in style page (sign in, sign up, password recovery) with what the
// product is: a brand panel beside the form from the `md` breakpoint up, a compact brand header
// above it on a phone. Without it a visitor lands on a bare form and cannot tell which product it
// belongs to.
export function AuthLayout({ maw = 400, children }: { maw?: number; children: ReactNode }) {
  const { t } = useTranslation()
  const highlights = [
    t(($) => $.authLayout.highlightContacts),
    t(($) => $.authLayout.highlightAutomations),
    t(($) => $.authLayout.highlightEmail),
  ]

  return (
    <Flex mih="100dvh">
      <Stack
        component="aside"
        visibleFrom="md"
        w="45%"
        maw={560}
        p="xl"
        justify="center"
        gap="lg"
        bg="var(--mantine-primary-color-light)"
      >
        <Brand size={40} heading="h2" />
        <Text fz="h3" lh="h3" variant="strong">
          {t(($) => $.authLayout.tagline)}
        </Text>
        <List
          spacing="sm"
          icon={
            <ThemeIcon size="sm" radius="xl">
              <Icon icon={IconCheck} size={12} />
            </ThemeIcon>
          }
        >
          {highlights.map((highlight) => (
            <List.Item key={highlight}>{highlight}</List.Item>
          ))}
        </List>
        <Anchor href={docsLink('home')} target="_blank" rel="noreferrer" size="sm">
          {t(($) => $.authLayout.websiteLabel)}
        </Anchor>
      </Stack>
      <Box component="main" id="main-content" tabIndex={-1} flex={1}>
        <CenteredLayout maw={maw}>
          <Stack component="header" hiddenFrom="md" gap="xs">
            <Brand size={32} heading="h3" />
            <Text c="dimmed" size="sm">
              {t(($) => $.authLayout.tagline)}
            </Text>
          </Stack>
          {children}
        </CenteredLayout>
      </Box>
    </Flex>
  )
}
