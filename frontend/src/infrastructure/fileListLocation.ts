import { defaultFileQuery, pageSizes } from '../features/files/model'
import type { FileQuery } from '../features/files/model'

export function readFileQuery(): FileQuery {
  const params = new URLSearchParams(globalThis.location.search)
  const limit = pageSizes.find((size) => size === Number(params.get('limit'))) ?? defaultFileQuery.limit
  const page = Number(params.get('page'))
  const offset = (page - 1) * limit
  const sort = params.get('sort')

  return {
    name: params.get('name')?.trim() ?? '',
    sort: sort === 'fileName' || sort === 'fileSize' || sort === 'mimeType' ? sort : defaultFileQuery.sort,
    order: params.get('order') === 'asc' ? 'asc' : 'desc',
    limit,
    offset: Number.isSafeInteger(offset) && Number.isInteger(page) && offset >= 0 ? offset : 0,
  }
}

export function saveFileQuery(query: FileQuery) {
  const url = new URL(globalThis.location.href)
  const values = {
    name: query.name,
    sort: query.sort === defaultFileQuery.sort ? '' : query.sort,
    order: query.order === defaultFileQuery.order ? '' : query.order,
    limit: query.limit === defaultFileQuery.limit ? '' : String(query.limit),
    page: query.offset === 0 ? '' : String(Math.floor(query.offset / query.limit) + 1),
  }
  for (const [key, value] of Object.entries(values)) {
    if (value) url.searchParams.set(key, value)
    else url.searchParams.delete(key)
  }
  if (url.href !== globalThis.location.href) {
    globalThis.history.replaceState(null, '', url)
  }
}
