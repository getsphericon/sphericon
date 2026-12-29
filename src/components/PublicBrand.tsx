import { Button, Image, MantineThemeProvider, Stack } from '@mantine/core'

import type { SitePublicBrand } from '../generated/site-orval/models.ts'
import { recipientTheme } from '../theme.tsx'

// PublicBrand is the page's content in the Workspace's Brand kit: its logo, its text color on its
// background color, and its font. The kit's text and background go together, so the page reads the
// same in the light and the dark scheme.
export function PublicBrand({
  brand,
  align = 'center',
  children,
}: {
  brand: SitePublicBrand
  align?: 'center' | 'flex-start'
  children: React.ReactNode
}) {
  return (
    <MantineThemeProvider theme={recipientTheme}>
      <Stack
        align={align}
        gap="md"
        p={{ base: 'md', sm: 'lg' }}
        bdrs="md"
        bg={brand.backgroundColor}
        c={brand.textColor}
        ff={brand.bodyFont}
      >
        {brand.logoUrl ? <Image src={brand.logoUrl} alt="" h={40} w="auto" fit="contain" /> : null}
        {children}
      </Stack>
    </MantineThemeProvider>
  )
}

export function PublicBrandButton({
  brand,
  secondary = false,
  loading,
  onClick,
  children,
}: {
  brand: SitePublicBrand
  secondary?: boolean
  loading: boolean
  onClick: () => void
  children: React.ReactNode
}) {
  if (secondary) {
    // The theme's secondary button is white or dark by the color scheme, not by the kit, and on a
    // dark background it would stand out over the accent. An outline in the kit's text color reads
    // on the kit's background whatever it is (docs/standards/ui.md, "Page header").
    return (
      <Button
        // ast-grep-ignore: button-has-one-of-three-looks
        variant="outline"
        color={brand.textColor}
        radius={brand.buttonRadius}
        loading={loading}
        onClick={onClick}
      >
        {children}
      </Button>
    )
  }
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
