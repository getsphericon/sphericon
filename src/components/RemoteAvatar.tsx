import { Avatar, Tooltip, UnstyledButton } from '@mantine/core'
import type { MantineSize } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

// A Contact's avatar, whose URL someone outside the Workspace wrote (Identify, an import): its
// initials until a Member clicks, and only then the image, so opening a page tells no stranger's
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
      <UnstyledButton
        aria-label={label}
        onClick={(event) => {
          // A row that opens its Contact on click stays put: the click shows the photo.
          event.stopPropagation()
          setShown(true)
        }}
      >
        <Avatar size={size} color="initials" name={name} alt={name} />
      </UnstyledButton>
    </Tooltip>
  )
}
