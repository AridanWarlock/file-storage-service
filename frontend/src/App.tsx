import { useCallback, useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { deleteFiles, errorMessage, listFiles, uploadFiles } from './api'
import type { FilePage, UploadResult } from './api'
import { FileTable } from './FileTable'

const pageSize = 50
const uploadStatus: Record<UploadResult['status'], string> = {
  loaded: 'Загружен',
  uploading: 'Обрабатывается',
  failed: 'Ошибка загрузки',
}

export function App() {
  const [page, setPage] = useState<FilePage>({ data: [], total: 0 })
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)
  const [listError, setListError] = useState('')
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [action, setAction] = useState<'upload' | 'delete' | null>(null)
  const [uploadResults, setUploadResults] = useState<UploadResult[]>([])
  const [uploadError, setUploadError] = useState('')
  const [deleteMessage, setDeleteMessage] = useState('')
  const [deleteError, setDeleteError] = useState('')

  const reload = useCallback(async (nextOffset: number, signal?: AbortSignal) => {
    setLoading(true)
    setListError('')
    try {
      let next = await listFiles(pageSize, nextOffset, signal)
      if (nextOffset > 0 && next.data.length === 0) {
        nextOffset = Math.floor(Math.max(0, next.total - 1) / pageSize) * pageSize
        next = await listFiles(pageSize, nextOffset, signal)
      }
      if (signal?.aborted) return
      setPage(next)
      setOffset(nextOffset)
      setSelected((current) => new Set(next.data.filter((file) => current.has(file.id)).map((file) => file.id)))
    } catch (error) {
      if (!signal?.aborted) setListError(errorMessage(error))
    } finally {
      if (!signal?.aborted) setLoading(false)
    }
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void reload(0, controller.signal)
    return () => controller.abort()
  }, [reload])

  function toggle(id: number) {
    setSelected((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  function navigate(nextOffset: number) {
    setSelected(new Set())
    void reload(nextOffset)
  }

  async function upload(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const files = new FormData(form).getAll('files') as File[]
    setAction('upload')
    setUploadResults([])
    setUploadError('')
    try {
      setUploadResults(await uploadFiles(files))
      form.reset()
      await reload(0)
    } catch (error) {
      setUploadError(errorMessage(error))
    } finally {
      setAction(null)
    }
  }

  async function removeSelected() {
    if (!window.confirm('Удалить выбранные файлы?')) return

    setAction('delete')
    setDeleteMessage('')
    setDeleteError('')
    try {
      const results = await deleteFiles([...selected])
      const count = results.filter((result) => result.deleted).length
      const missing = results.length - count
      setDeleteMessage(`В очереди на удаление: ${count}.${missing ? ` Файлов уже нет: ${missing}.` : ''}`)
      setSelected(new Set())
      await reload(offset)
    } catch (error) {
      setDeleteError(errorMessage(error))
    } finally {
      setAction(null)
    }
  }

  const busy = action !== null || loading

  return (
    <main className="container">
      <h1>Хранилище файлов</h1>

      <article aria-labelledby="upload-title">
        <h2 id="upload-title">Загрузка файлов</h2>
        <form onSubmit={upload}>
          <label htmlFor="files">Выберите один или несколько файлов</label>
          <div className="upload-controls">
            <input id="files" name="files" type="file" multiple required disabled={busy} />
            <button type="submit" disabled={busy} aria-busy={action === 'upload'}>
              {action === 'upload' ? 'Загружаем…' : 'Загрузить'}
            </button>
          </div>
        </form>
        {uploadError && <p className="error" role="alert">{uploadError}</p>}
        {uploadResults.length > 0 && (
          <ul aria-label="Результат загрузки" aria-live="polite" className="upload-results">
            {uploadResults.map((result, index) => (
              <li key={index} className={result.status === 'failed' ? 'error' : undefined}>
                <strong>{result.fileName}</strong> · {uploadStatus[result.status]}
              </li>
            ))}
          </ul>
        )}
      </article>

      <section aria-labelledby="files-title">
        <div className="list-heading">
          <h2 id="files-title">Файлы</h2>
          <div className="actions">
            <button type="button" className="secondary outline" disabled={busy} onClick={() => void reload(offset)}>
              Обновить список
            </button>
            <button
              type="button"
              className="contrast outline"
              disabled={busy || selected.size === 0}
              onClick={() => void removeSelected()}
              aria-busy={action === 'delete'}
            >
              Удалить выбранные{selected.size > 0 ? ` (${selected.size})` : ''}
            </button>
          </div>
        </div>

        {deleteMessage && <p role="status">{deleteMessage}</p>}
        {deleteError && <p className="error" role="alert">{deleteError}</p>}
        {listError && <p className="error" role="alert">{listError}</p>}
        {loading && page.data.length === 0 && <p role="status">Загружаем список…</p>}
        {!loading && !listError && page.data.length === 0 && <p role="status">Файлов пока нет.</p>}

        {page.data.length > 0 && (
          <>
            <FileTable files={page.data} selected={selected} disabled={busy} onToggle={toggle} />
            <nav className="pagination" aria-label="Страницы списка">
              <span>{offset + 1}–{offset + page.data.length} из {page.total}</span>
              {page.total > pageSize && (
                <div className="actions">
                  <button type="button" className="secondary outline" disabled={busy || offset === 0}
                    onClick={() => navigate(Math.max(0, offset - pageSize))}>
                    Назад
                  </button>
                  <button type="button" className="secondary outline" disabled={busy || offset + pageSize >= page.total}
                    onClick={() => navigate(offset + pageSize)}>
                    Далее
                  </button>
                </div>
              )}
            </nav>
          </>
        )}
      </section>
    </main>
  )
}
