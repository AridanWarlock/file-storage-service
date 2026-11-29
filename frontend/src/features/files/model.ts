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
  error?: string
}

export interface DeleteResult {
  id: number
  deleted: boolean
  error?: string
}

export type SortField = 'uploadDate' | 'fileName' | 'fileSize' | 'mimeType'
export interface FileQuery {
  name: string
  sort: SortField
  order: 'asc' | 'desc'
  limit: number
  offset: number
}

export const pageSizes = [10, 20, 50] as const
export type PageSize = (typeof pageSizes)[number]

export const defaultFileQuery: FileQuery = { name: '', sort: 'uploadDate', order: 'desc', limit: pageSizes[0], offset: 0 }

export interface FilesGateway {
  list: (query: FileQuery, signal: AbortSignal) => Promise<FilePage>
  upload: (files: File[], onProgress: (percent: number) => void) => Promise<UploadResult[]>
  remove: (ids: number[]) => Promise<DeleteResult[]>
  downloadURL: (id: number) => string
  downloadSelected: (ids: readonly number[]) => void
}
