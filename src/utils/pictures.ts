import { ImageType } from '../generated/site/types.gen.ts'

// The file picker's types for a picture: those of the image library (the contract's ImageType), as
// MIME types. The server reads the type from the bytes and refuses any other.
export const PICTURE_FILES = Object.values(ImageType)
  .map((type) => `image/${type}`)
  .join(',')

// The schemes a picture's address may have: those the server render accepts for an image
// (internal/vocabulary/emailblocks, Schema).
export const PICTURE_SCHEMES = ['http', 'https']

// Whether address is one a picture is shown by: an http or https URL.
export function isPictureAddress(address: string): boolean {
  const url = URL.parse(address.trim())
  return url !== null && PICTURE_SCHEMES.includes(url.protocol.replace(/:$/, ''))
}

// Stores a picture in the Workspace's image library and answers its public address, as BlockNote's
// uploadFile takes it. A failure is told to the Member by the function itself, and rejects.
export type UploadImage = (file: File) => Promise<string>
