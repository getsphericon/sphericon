import { Avatar, Tooltip, UnstyledButton, VisuallyHidden } from '@mantine/core'
import type { MantineSize } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

// An image whose URL came from outside the Workspace, such as a Contact's avatar. Show initials
// until a Member clicks, and only then the image, so opening a page tells no stranger's
// server that a Member looked (ADR 0132). This is the one place such a URL reaches an image `src`:
// the ast-grep rule `remote-image-loads-on-click` refuses any other.
export function RemoteAvatar({
  url,
  name,
  size,
}: {
  url: string | null | undefined
  name: string
  size: MantineSize
}) {
  const { t } = useTranslation()
  const [shown, setShown] = useState(false)
  if (!url) {
    return <Avatar size={size} color="initials" name={name} alt={name} />
  }
  if (shown) {
    return <Avatar size={size} color="initials" name={name} src={url} alt={name} />
  }
  const label = t(($) => $.remoteImages.showPhoto, { host: URL.parse(url)?.host ?? url })
  return (
    <Tooltip label={label}>
      {/* Named by its content, so the name holds the initials a person sees on it (WCAG 2.5.3). */}
      <UnstyledButton onClick={() => setShown(true)}>
        <Avatar size={size} color="initials" name={name} />
        <VisuallyHidden>{label}</VisuallyHidden>
      </UnstyledButton>
    </Tooltip>
  )
}
