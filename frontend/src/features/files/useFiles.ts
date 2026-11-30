import { useEffect, useRef, useState } from 'react'
import { errorMessage } from '../../shared/errorMessage'
import type { FilePage, FileQuery, FilesGateway, PageSize, SortField } from './model'

export function useFiles(listFiles: FilesGateway['list'], initialQuery: FileQuery) {
  const [request, setRequest] = useState({ query: initialQuery })
  const [accepted, setAccepted] = useState<(FilePage & { query: FileQuery }) | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<number[]>([])
  const pending = useRef<AbortController | null>(null)
  const { query } = request
  const page = accepted ?? { data: [], total: 0, query: initialQuery }

  useEffect(() => {
    const controller = new AbortController()
    const { query } = request
    pending.current = controller
    listFiles(query, controller.signal).then((next) => {
      if (controller.signal.aborted) return
      const lastOffset = Math.floor(Math.max(0, next.total - 1) / query.limit) * query.limit
      if (query.offset > lastOffset) {
        setRequest({ query: { ...query, offset: lastOffset } })
        return
      }
      setAccepted({ ...next, query })
      const visibleIds = new Set(next.data.map((file) => file.id))
      setSelected((ids) => ids.filter((id) => visibleIds.has(id)))
      setError('')
      setLoading(false)
    }).catch((error: unknown) => {
      if (controller.signal.aborted) return
      setError(errorMessage(error))
      setLoading(false)
    })
    return () => controller.abort()
  }, [listFiles, request])

  function load(next: FileQuery, clearSelection: boolean) {
    pending.current?.abort()
    setLoading(true)
    if (clearSelection) setSelected([])
    setRequest({ query: next })
  }

  return {
    page, loading, error, selected, accepted: accepted !== null,
    retry: () => load(query, false),
    pageNumber: Math.floor(page.query.offset / page.query.limit) + 1,
    pageCount: Math.ceil(page.total / page.query.limit),
    find(name: string) {
      const filter = name.trim()
      if (filter !== query.name) load({ ...query, name: filter, offset: 0 }, true)
      else if (error && !loading) load(query, false)
    },
    sort: (field: SortField) => {
      let order: FileQuery['order'] = field === 'fileName' || field === 'mimeType' ? 'asc' : 'desc'
      if (field === query.sort) order = query.order === 'asc' ? 'desc' : 'asc'
      load({ ...query, sort: field, order, offset: 0 }, true)
    },
    openPage: (number: number) => {
      load({ ...query, offset: (number - 1) * query.limit }, true)
    },
    setPageSize: (size: PageSize) => {
      if (size !== query.limit) load({ ...query, limit: size, offset: 0 }, true)
    },
    refresh(name = query.name) {
      const filter = name.trim()
      if (filter !== query.name) {
        load({ ...query, name: filter, offset: 0 }, true)
        return
      }
      load(query, false)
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
