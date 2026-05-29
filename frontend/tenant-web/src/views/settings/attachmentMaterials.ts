export type AttachmentFileType = 'image' | 'video' | 'file'

export interface AttachmentMaterial {
  id?: string
  category_id?: string
  name: string
  url: string
  file_type: AttachmentFileType
  file_size?: number
  mime_type?: string
  width?: number
  height?: number
  created_at?: string
  is_legacy?: boolean
}

export interface LegacyUploadImage {
  url: string
  name?: string
  size?: number
  updatedAt?: string
}

export interface MergeAttachmentOptions {
  fileType?: string
  keyword?: string
  includeLegacy: boolean
}

const IMAGE_EXTENSIONS = new Set(['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'svg'])
const VIDEO_EXTENSIONS = new Set(['mp4', 'mov', 'avi', 'mkv', 'wmv', 'flv'])

function basename(url: string): string {
  const cleanUrl = url.split('?')[0]
  return decodeURIComponent(cleanUrl.slice(cleanUrl.lastIndexOf('/') + 1)) || cleanUrl
}

function fileExtension(name: string): string {
  const dotIndex = name.lastIndexOf('.')
  return dotIndex === -1 ? '' : name.slice(dotIndex + 1).toLowerCase()
}

function matchesKeyword(material: AttachmentMaterial, keyword: string): boolean {
  const normalizedKeyword = keyword.trim().toLowerCase()
  if (!normalizedKeyword) return true

  return material.name.toLowerCase().includes(normalizedKeyword)
}

function normalizeLegacyImage(image: LegacyUploadImage): AttachmentMaterial {
  return {
    name: image.name || basename(image.url),
    url: image.url,
    file_type: 'image',
    file_size: image.size,
    created_at: image.updatedAt,
    is_legacy: true,
  }
}

export function mergeAttachmentMaterials(
  attachments: AttachmentMaterial[],
  legacyImages: LegacyUploadImage[],
  options: MergeAttachmentOptions
): { items: AttachmentMaterial[]; total: number } {
  const items = [...attachments]
  const seenUrls = new Set(items.map((item) => item.url))

  if (options.includeLegacy && (!options.fileType || options.fileType === 'image')) {
    legacyImages
      .map(normalizeLegacyImage)
      .filter((item) => !seenUrls.has(item.url))
      .filter((item) => matchesKeyword(item, options.keyword || ''))
      .forEach((item) => {
        seenUrls.add(item.url)
        items.push(item)
      })
  }

  return { items, total: items.length }
}

export function getMaterialUploadKind(file: Pick<File, 'name' | 'type'>): AttachmentFileType {
  const mimeType = file.type.toLowerCase()
  if (mimeType.startsWith('image/')) return 'image'
  if (mimeType.startsWith('video/')) return 'video'

  const extension = fileExtension(file.name)
  if (IMAGE_EXTENSIONS.has(extension)) return 'image'
  if (VIDEO_EXTENSIONS.has(extension)) return 'video'

  return 'file'
}
