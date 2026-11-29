import { formatFileSize } from '../../shared/formatFileSize'

function readLimit(value: unknown, fallback: number) {
  const limit = Number(value)
  return Number.isSafeInteger(limit) && limit > 0 ? limit : fallback
}

const maxFiles = readLimit(import.meta.env.VITE_UPLOAD_MAX_FILES, 20)
const maxFileBytes = readLimit(import.meta.env.VITE_UPLOAD_MAX_FILE_BYTES, 256 * 1024 ** 2)
const maxBodyBytes = readLimit(import.meta.env.VITE_UPLOAD_MAX_BODY_BYTES, 1024 ** 3)

export function uploadProblem(files: readonly File[]) {
  // A multipart body also includes the part headers and boundaries.
  const totalBytes = files.reduce((total, file) => total + file.size, 0)
  if (totalBytes >= maxBodyBytes) {
    return `За одну загрузку можно отправить не более ${formatFileSize(maxBodyBytes)}. Разделите файлы на несколько загрузок.`
  }
  if (files.length > maxFiles) return `За один запрос можно загрузить до ${maxFiles} файлов.`
  const oversized = files.find((file) => file.size > maxFileBytes)
  if (oversized) return `Файл «${oversized.name}» слишком большой. Размер одного файла — не более ${formatFileSize(maxFileBytes)}.`
  return null
}
