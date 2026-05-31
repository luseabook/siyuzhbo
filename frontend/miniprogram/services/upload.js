// services/upload.js - shared upload helpers
const { upload } = require('./request')
const { normalizeMediaUrl } = require('../utils/media')

function isUploadedUrl(filePath) {
  return /^https?:\/\//i.test(filePath) || /^\/?(uploads|media|storage|assets)\//i.test(filePath)
}

function buildUploadPath(category) {
  if (!category) {
    return '/upload/image'
  }
  return `/upload/image?category=${encodeURIComponent(category)}`
}

async function uploadImage(filePath, category = 'review') {
  if (isUploadedUrl(filePath)) {
    return { url: normalizeMediaUrl(filePath) }
  }

  const res = await upload(buildUploadPath(category), filePath, 'file', { category })
  const data = res.data || res || {}
  if (!data.url) {
    throw new Error('图片上传失败')
  }

  return {
    ...data,
    url: normalizeMediaUrl(data.url)
  }
}

async function uploadImages(filePaths = [], category = 'review') {
  const urls = []
  for (const filePath of filePaths) {
    const result = await uploadImage(filePath, category)
    urls.push(result.url)
  }
  return urls
}

module.exports = {
  uploadImage,
  uploadImages
}
