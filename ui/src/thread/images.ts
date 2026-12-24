import type { NewImage } from '../api'
import type { DraftImage } from './drafts'

// The server decides all of this again.
export const imageTypes = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
export const longestDescription = 500
const mostImages = 4
const mostBytes = 5 * 1024 * 1024

let lastKey = 0

// Adds the files that can be sent, and says what is wrong with the others.
export function addFiles(images: DraftImage[], files: File[]): { images: DraftImage[]; problem?: string } {
  const problems = new Set<string>()
  const added = files.filter((file) => {
    if (!imageTypes.includes(file.type)) problems.add('Only PNG, JPEG, GIF and WebP images work.')
    else if (file.size > mostBytes) problems.add('An image can have up to 5 MB.')
    else return true
    return false
  })
  const room = mostImages - images.length
  if (added.length > room) problems.add(`A message can have up to ${mostImages} images.`)
  const all = [...images, ...added.slice(0, room).map((file) => ({ key: ++lastKey, file, description: '' }))]
  return { images: all, problem: [...problems].join(' ') || undefined }
}

export async function toNewImage({ file, description }: DraftImage): Promise<NewImage> {
  return { content: await base64Of(file), description: description.trim() || undefined }
}

function base64Of(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve((reader.result as string).split(',')[1])
    reader.onerror = () => reject(new Error("the browser can't read an image"))
    reader.readAsDataURL(file)
  })
}
