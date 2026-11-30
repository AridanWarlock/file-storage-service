import type { DeleteResult, FileMeta, FilePage, UploadResult } from '../features/files/model'

function object(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function integer(value: unknown, min: number): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= min
}

function fileMeta(value: unknown): value is FileMeta {
  return object(value) && integer(value.id, 1) && typeof value.fileName === 'string'
    && integer(value.fileSize, 0) && typeof value.mimeType === 'string'
    && typeof value.uploadDate === 'string' && Number.isFinite(Date.parse(value.uploadDate))
}

function uploadResult(value: unknown): value is UploadResult {
  return object(value) && typeof value.fileName === 'string'
    && (value.status === 'loaded' || value.status === 'uploading' || value.status === 'failed')
    && (value.error === undefined || typeof value.error === 'string')
}

function deleteResult(value: unknown): value is DeleteResult {
  return object(value) && integer(value.id, 1) && typeof value.deleted === 'boolean'
    && (value.error === undefined || typeof value.error === 'string')
}

function badResponse(): never {
  throw new Error('Сервер вернул неожиданный ответ. Попробуйте ещё раз.')
}

export function decodeFilePage(value: unknown): FilePage {
  if (!object(value) || !integer(value.total, 0) || !Array.isArray(value.data)
    || value.data.length > value.total || !value.data.every(fileMeta)) return badResponse()
  return { data: value.data, total: value.total }
}

export function decodeUploadResults(value: unknown): UploadResult[] {
  if (!Array.isArray(value) || !value.every(uploadResult)) return badResponse()
  return value
}

export function decodeDeleteResults(value: unknown): DeleteResult[] {
  if (!Array.isArray(value) || !value.every(deleteResult)) return badResponse()
  return value
}
