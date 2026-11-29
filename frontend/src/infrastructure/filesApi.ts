import { defaultFileQuery } from '../features/files/model'
import type { DeleteResult, FilePage, FileQuery, FilesGateway, UploadResult } from '../features/files/model'

const filesPath = '/api/v1/files'

const errors: Record<string, string> = {
  'invalid request': 'Сервер отклонил параметры запроса.',
  'request exceeds a size limit': 'Запрос превышает допустимый размер.',
  'service unavailable': 'Сервис временно недоступен.',
}

function requestError(body: unknown, trace: string | null) {
  const fields = typeof body === 'object' && body !== null ? body : {}
  const detail = 'detail' in fields && typeof fields.detail === 'string' ? fields.detail : ''
  const code = 'error' in fields && typeof fields.error === 'string' ? fields.error : ''
  const reason = detail || (Object.hasOwn(errors, code) ? errors[code] : code) || 'Сервер не сообщил причину.'
  return new Error(`${reason}${trace ? ` Код запроса: ${trace}.` : ''}`)
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, options)
  if (!response.ok) {
    const body: unknown = await response.json().catch(() => null)
    const trace = response.status >= 500 ? response.headers.get('X-Trace-ID') : null
    throw requestError(body, trace)
  }
  return response.json() as Promise<T>
}

export function listFiles(query: FileQuery, signal?: AbortSignal) {
  const params = new URLSearchParams({
    limit: String(query.limit), offset: String(query.offset), sort: query.sort, order: query.order,
  })
  if (query.name) params.set('name', query.name)
  return request<FilePage>(`${filesPath}?${params}`, { signal })
}

export function uploadFiles(files: File[], onProgress: (percent: number) => void) {
  const body = new FormData()
  for (const file of files) {
    body.append('files', file)
  }
  return new Promise<UploadResult[]>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(Math.floor(100 * event.loaded / event.total))
    }
    xhr.upload.onload = () => onProgress(100)
    xhr.onload = () => {
      const result: unknown = xhr.response
      if (xhr.status < 200 || xhr.status >= 300) {
        reject(requestError(result, xhr.status >= 500 ? xhr.getResponseHeader('X-Trace-ID') : null))
      } else if (Array.isArray(result)) {
        resolve(result as UploadResult[])
      } else {
        reject(new Error('Не удалось прочитать результат загрузки'))
      }
    }
    xhr.onerror = () => reject(new Error('Не удалось связаться с сервером'))
    xhr.onabort = () => reject(new Error('Загрузка прервана'))
    xhr.open('POST', filesPath)
    xhr.responseType = 'json'
    xhr.send(body)
  })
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

export async function downloadAllFiles() {
  const ids = new Set<number>()
  const limit = 100
  let total = Infinity
  for (let offset = 0; offset < total; offset += limit) {
    const page = await listFiles({ ...defaultFileQuery, order: 'asc', limit, offset })
    total = Math.min(total, page.total)
    for (const file of page.data) ids.add(file.id)
  }

  for (const id of ids) {
    const link = document.createElement('a')
    link.href = downloadURL(id)
    link.download = ''
    document.body.append(link)
    link.click()
    link.remove()
  }
  return ids.size
}

export const filesApi: FilesGateway = {
  list: listFiles,
  upload: uploadFiles,
  remove: deleteFiles,
  downloadURL,
  downloadAll: downloadAllFiles,
}
