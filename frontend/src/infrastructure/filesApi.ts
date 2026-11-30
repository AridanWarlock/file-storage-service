import type { FileQuery, FilesGateway, UploadResult } from '../features/files/model'
import { decodeDeleteResults, decodeFilePage, decodeUploadResults } from './filesResponses'

const filesPath = '/api/v1/files'

const errors: Record<string, string> = {
  'invalid request': 'Сервер отклонил параметры запроса.',
  'request exceeds a size limit': 'Запрос превышает допустимый размер.',
  'service unavailable': 'Сервис временно недоступен.',
}

function requestError(body: unknown, status: number, trace: string | null) {
  const fields = typeof body === 'object' && body !== null ? body : {}
  const detail = 'detail' in fields && typeof fields.detail === 'string' ? fields.detail : ''
  const code = 'error' in fields && typeof fields.error === 'string' ? fields.error : ''
  const fallback = status >= 500 ? 'Сервис временно недоступен.' : 'Сервер отклонил запрос.'
  const reason = detail || (Object.hasOwn(errors, code) ? errors[code] : code) || fallback
  const traceMessage = trace ? ` Код запроса: ${trace}.` : ''
  return new Error(reason + traceMessage)
}

async function request<T>(path: string, decode: (body: unknown) => T, options: RequestInit): Promise<T> {
  const response = await fetch(path, options)
  const body: unknown = await response.json().catch(() => undefined)
  if (!response.ok) {
    const trace = response.status >= 500 ? response.headers.get('X-Trace-ID') : null
    throw requestError(body, response.status, trace)
  }
  return decode(body)
}

function listFiles(query: FileQuery, signal: AbortSignal) {
  const params = new URLSearchParams({
    limit: String(query.limit), offset: String(query.offset), sort: query.sort, order: query.order,
  })
  if (query.name) params.set('name', query.name)
  return request(`${filesPath}?${params}`, decodeFilePage, { signal })
}

function uploadFiles(files: File[], onProgress: (percent: number) => void) {
  const body = new FormData()
  for (const file of files) {
    body.append('files', file)
  }
  return new Promise<UploadResult[]>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.upload.onloadstart = () => onProgress(0)
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(Math.floor(100 * event.loaded / event.total))
    }
    xhr.upload.onload = () => onProgress(100)
    xhr.onload = () => {
      const result: unknown = xhr.response
      if (xhr.status < 200 || xhr.status >= 300) {
        reject(requestError(result, xhr.status, xhr.status >= 500 ? xhr.getResponseHeader('X-Trace-ID') : null))
        return
      }
      try {
        resolve(decodeUploadResults(result))
      } catch (error) {
        reject(error instanceof Error ? error : new Error('Не удалось прочитать результат загрузки.'))
      }
    }
    xhr.onerror = () => reject(new TypeError('Upload request failed'))
    xhr.onabort = () => reject(new Error('Загрузка прервана'))
    xhr.open('POST', filesPath)
    xhr.responseType = 'json'
    xhr.send(body)
  })
}

function deleteFiles(ids: number[]) {
  return request(filesPath, decodeDeleteResults, {
    method: 'DELETE',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids }),
  })
}

function downloadURL(id: number) {
  return `${filesPath}/${id}/download`
}

function downloadSelectedFiles(ids: readonly number[]) {
  for (const id of ids) {
    const link = document.createElement('a')
    link.href = downloadURL(id)
    link.download = ''
    document.body.append(link)
    link.click()
    link.remove()
  }
}

export const filesApi: FilesGateway = {
  list: listFiles,
  upload: uploadFiles,
  remove: deleteFiles,
  downloadURL,
  downloadSelected: downloadSelectedFiles,
}
