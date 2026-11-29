import type { DeleteResult, FilePage, FileQuery, FilesGateway, UploadResult } from '../features/files/model'

const filesPath = '/api/v1/files'

const errors: Record<string, string> = {
  'invalid request': 'Сервер отклонил параметры запроса.',
  'request exceeds a size limit': 'Запрос превышает допустимый размер.',
  'service unavailable': 'Сервис временно недоступен.',
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, options)
  if (!response.ok) {
    const body: unknown = await response.json().catch(() => null)
    const fields = typeof body === 'object' && body !== null ? body : {}
    const detail = 'detail' in fields && typeof fields.detail === 'string' ? fields.detail : ''
    const code = 'error' in fields && typeof fields.error === 'string' ? fields.error : ''
    const reason = detail || errors[code] || code || 'Сервер не сообщил причину.'
    const trace = response.status >= 500 ? response.headers.get('X-Trace-ID') : null
    throw new Error(`${reason}${trace ? ` Код запроса: ${trace}.` : ''}`)
  }
  return response.json() as Promise<T>
}

export function listFiles(query: FileQuery, signal: AbortSignal) {
  const params = new URLSearchParams({
    limit: String(query.limit), offset: String(query.offset), sort: query.sort, order: query.order,
  })
  if (query.name) params.set('name', query.name)
  return request<FilePage>(`${filesPath}?${params}`, { signal })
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

export const filesApi: FilesGateway = {
  list: listFiles,
  upload: uploadFiles,
  remove: deleteFiles,
  downloadURL,
}
