import { Button, Image, Stack } from '@mantine/core'

import type { SitePublicBrand } from '../generated/site-orval/models.ts'

// PublicBrand is the page's content in the Workspace's Brand kit: its logo, its text color on its
// background color, and its font. The kit's text and background go together, so the page reads the
// same in the light and the dark scheme.
export function PublicBrand({
  brand,
  children,
}: {
  brand: SitePublicBrand
  children: React.ReactNode
}) {
  return (
    <Stack
      align="center"
      gap="md"
      p="lg"
      bdrs="md"
      bg={brand.backgroundColor}
      c={brand.textColor}
      ff={brand.bodyFont}
    >
      {brand.logoUrl ? <Image src={brand.logoUrl} alt="" h={40} w="auto" fit="contain" /> : null}
      {children}
    </Stack>
  )
}

export function PublicBrandButton({
  brand,
  loading,
  onClick,
  children,
}: {
  brand: SitePublicBrand
  loading: boolean
  onClick: () => void
  children: React.ReactNode
}) {
  return (
    <Button
      color={brand.accentColor}
      c={brand.buttonTextColor}
      radius={brand.buttonRadius}
      loading={loading}
      onClick={onClick}
    >
      {children}
    </Button>
  )
}
