import { ImageType } from '../generated/site/types.gen.ts'

// The file picker's types for a picture: those of the image library (the contract's ImageType), as
// MIME types. The server reads the type from the bytes and refuses any other.
export const PICTURE_FILES = Object.values(ImageType)
  .map((type) => `image/${type}`)
  .join(',')

// The schemes a picture's address may have: those the server render accepts for an image.
const PICTURE_SCHEMES = new Set(['http:', 'https:'])

// Whether address is one a picture is shown by: an http or https URL.
export function isPictureAddress(address: string): boolean {
  const url = URL.parse(address.trim())
  return url !== null && PICTURE_SCHEMES.has(url.protocol)
}

// Stores a picture in the Workspace's image library and answers its public address. A failure is
// told to the Member by the function itself, and rejects.
export type UploadImage = (file: File) => Promise<{ url: string }>

// How a message's editor uploads a picture: through upload, or, when the instance has no storage
// for uploads, not at all, for the reason off says.
export type PictureUploads = { upload: UploadImage } | { off: string }
