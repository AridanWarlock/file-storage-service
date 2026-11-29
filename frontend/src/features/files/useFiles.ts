import { useEffect, useState } from 'react'
import { errorMessage } from '../../shared/errorMessage'
import type { FilePage, FileQuery, FilesGateway, PageSize, SortField } from './model'

export function useFiles(listFiles: FilesGateway['list'], initialQuery: FileQuery, onError: (message: string) => void) {
  const [query, setQuery] = useState(initialQuery)
  const [page, setPage] = useState<FilePage & { query: FileQuery }>({ data: [], total: 0, query: initialQuery })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [revision, setRevision] = useState(0)
  const [selected, setSelected] = useState<number[]>([])

  useEffect(() => {
    const controller = new AbortController()
    listFiles(query, controller.signal).then((next) => {
      if (controller.signal.aborted) return
      const lastOffset = Math.floor(Math.max(0, next.total - 1) / query.limit) * query.limit
      if (query.offset > lastOffset) {
        setQuery({ ...query, offset: lastOffset })
        return
      }
      setPage({ ...next, query })
      const visibleIds = new Set(next.data.map((file) => file.id))
      setSelected((ids) => ids.filter((id) => visibleIds.has(id)))
      setLoading(false)
    }).catch((error: unknown) => {
      if (controller.signal.aborted) return
      const message = errorMessage(error)
      setError(message)
      onError(message)
      setLoading(false)
    })
    return () => controller.abort()
  }, [listFiles, onError, query, revision])

  function change(next: FileQuery) {
    setLoading(true)
    setError('')
    setSelected([])
    setQuery(next)
  }

  return {
    page, loading, error, selected,
    pageNumber: Math.floor(page.query.offset / page.query.limit) + 1,
    pageCount: Math.ceil(page.total / page.query.limit),
    find(name: string) {
      const filter = name.trim()
      if (filter !== query.name) change({ ...query, name: filter, offset: 0 })
    },
    sort: (field: SortField) => {
      let order: FileQuery['order'] = field === 'fileName' || field === 'mimeType' ? 'asc' : 'desc'
      if (field === query.sort) order = query.order === 'asc' ? 'desc' : 'asc'
      change({ ...query, sort: field, order, offset: 0 })
    },
    openPage: (number: number) => {
      change({ ...query, offset: (number - 1) * query.limit })
    },
    setPageSize: (size: PageSize) => {
      if (size !== query.limit) change({ ...query, limit: size, offset: 0 })
    },
    refresh(name = query.name) {
      const filter = name.trim()
      if (filter !== query.name) {
        change({ ...query, name: filter, offset: 0 })
        return
      }
      setLoading(true)
      setError('')
      setRevision((value) => value + 1)
    },
    clearSelection: () => setSelected([]),
    toggle: (id: number) => {
      setSelected((ids) => ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id])
    },
    toggleAll: () => {
      setSelected((ids) => ids.length === page.data.length ? [] : page.data.map((file) => file.id))
    },
  }
}
