import { describe, expect, it } from 'vitest'

import {
  getMaterialUploadKind,
  mergeAttachmentMaterials,
  type AttachmentMaterial,
  type LegacyUploadImage,
} from './attachmentMaterials'

describe('attachment material helpers', () => {
  it('merges legacy uploaded images when attachment records are missing', () => {
    const records: AttachmentMaterial[] = [
      {
        id: 'att-1',
        name: 'registered.png',
        url: '/uploads/images/registered.png',
        file_type: 'image',
      },
    ]
    const legacyImages: LegacyUploadImage[] = [
      {
        name: 'registered.png',
        url: '/uploads/images/registered.png',
        size: 120,
      },
      {
        name: 'old-detail.jpg',
        url: '/uploads/images/old-detail.jpg',
        size: 240,
      },
    ]

    const merged = mergeAttachmentMaterials(records, legacyImages, {
      fileType: '',
      keyword: '',
      includeLegacy: true,
    })

    expect(merged.items.map((item) => item.url)).toEqual([
      '/uploads/images/registered.png',
      '/uploads/images/old-detail.jpg',
    ])
    expect(merged.items[1].is_legacy).toBe(true)
    expect(merged.total).toBe(2)
  })

  it('filters legacy images by keyword and only includes them for image/all filters', () => {
    const legacyImages: LegacyUploadImage[] = [
      { name: 'banner.png', url: '/uploads/images/banner.png' },
      { name: 'detail.png', url: '/uploads/images/detail.png' },
    ]

    const imageResult = mergeAttachmentMaterials([], legacyImages, {
      fileType: 'image',
      keyword: 'detail',
      includeLegacy: true,
    })
    const videoResult = mergeAttachmentMaterials([], legacyImages, {
      fileType: 'video',
      keyword: '',
      includeLegacy: true,
    })

    expect(imageResult.items).toHaveLength(1)
    expect(imageResult.items[0].name).toBe('detail.png')
    expect(videoResult.items).toHaveLength(0)
  })

  it('detects upload kind from mime type or extension', () => {
    expect(getMaterialUploadKind({ name: 'a.JPG', type: '' })).toBe('image')
    expect(getMaterialUploadKind({ name: 'clip.mov', type: '' })).toBe('video')
    expect(getMaterialUploadKind({ name: 'doc.pdf', type: 'application/pdf' })).toBe('file')
  })
})
