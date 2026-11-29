import { useEffect, useState } from 'react'
import { errorMessage, listFiles } from './api'
import type { FilePage, FileQuery, SortField } from './api'

const pageSize = 10

export function useFiles() {
  const [query, setQuery] = useState<FileQuery>({
    name: '', sort: 'uploadDate', order: 'desc', limit: pageSize, offset: 0,
  })
  const [page, setPage] = useState<FilePage & { offset: number }>({ data: [], total: 0, offset: 0 })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [revision, setRevision] = useState(0)
  const [selected, setSelected] = useState<number[]>([])

  useEffect(() => {
    const controller = new AbortController()
    listFiles(query, controller.signal).then((next) => {
      if (controller.signal.aborted) return
      const lastOffset = Math.floor(Math.max(0, next.total - 1) / pageSize) * pageSize
      if (query.offset > lastOffset) {
        setQuery({ ...query, offset: lastOffset })
        return
      }
      setPage({ ...next, offset: query.offset })
      setSelected((ids) => ids.filter((id) => next.data.some((file) => file.id === id)))
      setLoading(false)
    }).catch((error: unknown) => {
      if (controller.signal.aborted) return
      setError(errorMessage(error))
      setLoading(false)
    })
    return () => controller.abort()
  }, [query, revision])

  function change(next: FileQuery) {
    setLoading(true)
    setError('')
    setSelected([])
    setQuery(next)
  }

  return {
    page, query, loading, error, selected,
    pageNumber: Math.floor(page.offset / pageSize) + 1,
    pageCount: Math.ceil(page.total / pageSize),
    find(name: string) {
      if (name.trim() !== query.name) change({ ...query, name: name.trim(), offset: 0 })
    },
    sort(field: SortField) {
      const order = field === query.sort ? (query.order === 'asc' ? 'desc' : 'asc') : field === 'fileName' ? 'asc' : 'desc'
      change({ ...query, sort: field, order, offset: 0 })
    },
    openPage(number: number) {
      change({ ...query, offset: (number - 1) * pageSize })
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
    toggle(id: number) {
      setSelected((ids) => ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id])
    },
  }
}
