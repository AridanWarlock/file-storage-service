const filesPath = '/api/v1/files'

export interface FileMeta {
  id: number
  fileName: string
  fileSize: number
  uploadDate: string
  mimeType: string
}

export interface FilePage {
  data: FileMeta[]
  total: number
}

export interface UploadResult {
  fileName: string
  status: 'loaded' | 'uploading' | 'failed'
}

export interface DeleteResult {
  id: number
  deleted: boolean
  error?: string
}

const errors: Record<string, string> = {
  'invalid request': 'Сервер отклонил запрос. Проверьте выбранные файлы.',
  'request exceeds a size limit': 'Запрос превышает допустимый размер.',
  'service unavailable': 'Сервис временно недоступен.',
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, options)
  if (!response.ok) {
    const body: { error?: string } | null = await response.json().catch(() => null)
    throw new Error(errors[body?.error ?? ''] ?? `Ошибка сервера (${response.status}).`)
  }
  return response.json() as Promise<T>
}

export function listFiles(limit: number, offset: number, signal?: AbortSignal) {
  return request<FilePage>(`${filesPath}?limit=${limit}&offset=${offset}`, { signal })
}

export function uploadFiles(files: File[]) {
  const body = new FormData()
  for (const file of files) {
    body.append('files', file)
  }
  return request<UploadResult[]>(filesPath, { method: 'POST', body })
}

export function deleteFiles(ids: number[]) {
  return request<DeleteResult[]>(filesPath, {
    method: 'DELETE',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids }),
  })
}

export function downloadURL(id: number) {
  return `${filesPath}/${id}/download`
}

export function errorMessage(error: unknown) {
  if (error instanceof Error && !(error instanceof TypeError)) {
    return error.message
  }
  return 'Связь с сервером потеряна. Попробуйте ещё раз.'
}
