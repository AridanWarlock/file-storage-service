import { useEffect, useState } from 'react'
import { errorMessage } from '../../shared/errorMessage'
import type { FilePage, FileQuery, FilesGateway, PageSize, SortField } from './model'

const defaultPageSize = 10

export function useFiles(listFiles: FilesGateway['list'], onError: (message: string) => void) {
  const [query, setQuery] = useState<FileQuery>({
    name: '', sort: 'uploadDate', order: 'desc', limit: defaultPageSize, offset: 0,
  })
  const [page, setPage] = useState<FilePage & { offset: number; limit: number }>({ data: [], total: 0, offset: 0, limit: defaultPageSize })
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
      setPage({ ...next, offset: query.offset, limit: query.limit })
      setSelected((ids) => ids.filter((id) => next.data.some((file) => file.id === id)))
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
    page, query, loading, error, selected,
    pageNumber: Math.floor(page.offset / page.limit) + 1,
    pageCount: Math.ceil(page.total / page.limit),
    find(name: string) {
      if (name.trim() !== query.name) change({ ...query, name: name.trim(), offset: 0 })
    },
    sort: (field: SortField) => {
      const order = field === query.sort ? (query.order === 'asc' ? 'desc' : 'asc') : field === 'fileName' ? 'asc' : 'desc'
      change({ ...query, sort: field, order, offset: 0 })
    },
    openPage: (number: number) => {
      change({ ...query, offset: (number - 1) * query.limit })
    },
    setPageSize: (size: PageSize) => {
      if (size !== query.limit) change({ ...query, limit: size, offset: 0 })
    },
    refresh(name = query.name) {
      if (name.trim() !== query.name) {
        change({ ...query, name: name.trim(), offset: 0 })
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
