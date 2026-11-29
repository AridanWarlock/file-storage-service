import { useCallback, useEffect, useRef, useState } from 'react'
import { Download, FolderOpen, RefreshCw, Search, Trash2, X } from 'lucide-react'
import { FileTable } from './features/files/FileTable'
import { Pagination } from './features/files/Pagination'
import { Toast } from './shared/Toast'
import type { Notice } from './shared/Toast'
import { UploadPanel } from './features/files/UploadPanel'
import { errorMessage } from './shared/errorMessage'
import type { FilesGateway } from './features/files/model'
import { useFiles } from './features/files/useFiles'
import { readFileQuery, saveFileQuery } from './infrastructure/fileListLocation'

export function App({ api }: { api: FilesGateway }) {
  const [notice, setNotice] = useState<Notice | null>(null)
  const showError = useCallback((text: string) => setNotice({ text, error: true }), [])
  const [initialQuery] = useState(readFileQuery)
  const files = useFiles(api.list, initialQuery, showError)
  const [search, setSearch] = useState(initialQuery.name)
  const searchInput = useRef<HTMLInputElement>(null)
  const [action, setAction] = useState<'upload' | 'delete' | null>(null)
  const [startingDownloads, setStartingDownloads] = useState(false)
  const dismiss = useCallback(() => setNotice(null), [])
  const busy = files.loading || action !== null
  const query = files.page.query

  useEffect(() => saveFileQuery(query), [query])

  async function downloadAll() {
    setStartingDownloads(true)
    try {
      if (await api.downloadAll() === 0) setNotice({ text: 'Файлов для скачивания пока нет' })
    } catch (error) {
      showError(errorMessage(error))
    } finally {
      setStartingDownloads(false)
    }
  }

  async function removeSelected() {
    if (!window.confirm(`Удалить выбранные файлы (${files.selected.length})?`)) return
    setAction('delete')
    setNotice(null)
    try {
      const results = await api.remove(files.selected)
      const count = results.filter((result) => result.deleted).length
      const missing = results.length - count
      setNotice({ text: count === 0 ? `Файлов уже нет: ${missing}` : `Удалено: ${count}${missing ? ` · Уже отсутствовали: ${missing}` : ''}` })
      files.clearSelection()
      files.refresh()
    } catch (error) {
      setNotice({ text: errorMessage(error), error: true })
    } finally {
      setAction(null)
    }
  }

  return (
    <main className="container workspace">
      <header className="page-heading">
        <span className="brand"><FolderOpen size={22} /></span><h1>Хранилище файлов</h1>
        <UploadPanel uploadFiles={api.upload} busy={action === 'upload'} disabled={busy} onBusy={(active) => setAction(active ? 'upload' : null)}
          onUploaded={(result) => { setNotice(result); files.refresh() }} />
      </header>

      <section className="panel file-panel" aria-labelledby="files-title">
        <div className="toolbar">
          <h2 id="files-title">Файлы <small className="count">{files.page.total}</small></h2>
          <form className="search" role="search" onSubmit={(event) => { event.preventDefault(); files.find(search) }}>
            <div className="search-field">
              <input ref={searchInput} type="search" aria-label="Поиск по имени файла" placeholder="Поиск по имени" value={search}
                onChange={(event) => {
                  const value = event.target.value
                  setSearch(value)
                  if (!value.trim()) files.find('')
                }} />
              {search && <button type="button" className="icon-button reset-search" aria-label="Сбросить поиск" disabled={busy}
                onClick={() => {
                  setSearch('')
                  files.find('')
                  searchInput.current?.focus()
                }}><X size={15} /></button>}
            </div>
            <button type="submit" className="icon-button" aria-label="Найти" disabled={busy}><Search size={17} /></button>
          </form>
          <div className="actions">
            <button type="button" className="icon-button download-all" disabled={busy || startingDownloads}
              aria-busy={startingDownloads} aria-label="Скачать все файлы" title="Скачать все файлы"
              onClick={() => void downloadAll()}><Download size={16} /><span>Скачать всё</span></button>
            <button type="button" className="icon-button" aria-label="Обновить список" title="Обновить список"
              disabled={busy} onClick={() => files.refresh(search)}><RefreshCw size={16} /></button>
            <button type="button" className="danger outline" aria-busy={action === 'delete'}
              disabled={busy || files.selected.length === 0} onClick={() => void removeSelected()}>
              <Trash2 size={16} /> Удалить <span className="selection-count" aria-hidden={files.selected.length === 0}
                data-empty={files.selected.length === 0}>{files.selected.length}</span>
            </button>
          </div>
        </div>

        <div className="page-strip">
          <small>{files.page.data.length ? `${query.offset + 1}–${query.offset + files.page.data.length}` : '0'} из {files.page.total}</small>
          <Pagination current={files.pageNumber} total={files.pageCount} disabled={busy} onPage={files.openPage}
            pageSize={query.limit} onPageSize={files.setPageSize} onInvalidPage={showError} />
        </div>
        <FileTable files={files.page.data} selected={files.selected} disabled={busy} query={query} loading={files.loading}
          error={Boolean(files.error)}
          downloadURL={api.downloadURL} onSort={files.sort} onToggle={files.toggle} onToggleAll={files.toggleAll} />
      </section>
      {notice && <Toast notice={notice} dismiss={dismiss} />}
    </main>
  )
}
