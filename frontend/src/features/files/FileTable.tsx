import { useLayoutEffect } from 'react'
import { ArrowDown, ArrowUp, ChevronsDown, ChevronsLeftRight, Download, FileText, FolderOpen, LoaderCircle } from 'lucide-react'
import './table.css'
import { formatFileSize } from '../../shared/formatFileSize'
import type { FileMeta, FileQuery, SortField } from './model'
import { useScrollHint } from './useScrollHint'

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  dateStyle: 'medium',
  timeStyle: 'short',
})
const fullDateFormat = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'full', timeStyle: 'long' })

interface FileTableProps {
  files: readonly FileMeta[]
  selected: readonly number[]
  disabled: boolean
  loading: boolean
  error: boolean
  query: FileQuery
  onSort: (field: SortField) => void
  downloadURL: (id: number) => string
  onToggle: (id: number) => void
  onToggleAll: () => void
}

export function FileTable({ files, selected, disabled, loading, error, query, onSort, onToggle, onToggleAll, downloadURL }: Readonly<FileTableProps>) {
  const allSelected = files.length > 0 && selected.length === files.length
  const { viewport, hint, wide, update } = useScrollHint<HTMLElement>(files.length)
  const verticalHint = files.length > 10 ? hint : null
  const sortDirection = query.order === 'asc' ? 'ascending' : 'descending'
  const SortIcon = query.order === 'asc' ? ArrowUp : ArrowDown
  let emptyMessage = 'Файлов пока нет'
  if (error) emptyMessage = 'Список недоступен'
  else if (query.name) emptyMessage = 'Нет файлов с таким именем'

  let scrollMessage = 'Все файлы на странице видны'
  if (verticalHint === 'more') scrollMessage = 'Прокрутите таблицу вниз'
  else if (verticalHint === 'end') scrollMessage = 'Конец страницы'

  useLayoutEffect(() => {
    viewport.current?.scrollTo({ top: 0 })
  }, [query, viewport])

  function sortHeading(field: SortField, label: string) {
    const active = query.sort === field
    return (
      <th scope="col" aria-sort={active ? sortDirection : undefined}>
        <button className="sort-button" disabled={disabled} onClick={() => onSort(field)}>
          {label}<span className="sort-icon">{active && <SortIcon size={13} aria-hidden="true" />}</span>
        </button>
      </th>
    )
  }

  return (
    <div className="file-table">
      <section className="file-table-viewport"
        ref={viewport} onScroll={update} aria-label="Таблица файлов" aria-busy={loading}>
        {files.length > 0 && <table aria-label="Список файлов">
          <colgroup><col className="select-column" /><col /><col className="size-column" />
            <col className="mime-column" /><col className="date-column" /><col className="download-column" /></colgroup>
          <thead>
            <tr>
              <th scope="col">
                <input type="checkbox" aria-label="Выбрать всё на странице" title="Выбрать всё на странице"
                  checked={allSelected} disabled={disabled || files.length === 0} onChange={onToggleAll}
                  ref={(input) => { if (input) input.indeterminate = selected.length > 0 && !allSelected }} />
              </th>
              {sortHeading('fileName', 'Имя файла')}
              {sortHeading('fileSize', 'Размер')}
              {sortHeading('mimeType', 'MIME-тип')}
              {sortHeading('uploadDate', 'Загружен')}
              <th scope="col"><span className="sr-only">Скачивание</span></th>
            </tr>
          </thead>
          <tbody>
            {files.map((file) => (
              <tr key={file.id}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Выбрать ${file.fileName}`}
                    checked={selected.includes(file.id)}
                    disabled={disabled}
                    onChange={() => onToggle(file.id)}
                  />
                </td>
                <td>
                  <div className="file-name">
                    <FileText aria-hidden="true" size={17} />
                    <span className="truncate" title={file.fileName}>{file.fileName}</span>
                  </div>
                </td>
                <td><span className="truncate" title={`${file.fileSize.toLocaleString('ru-RU')} Б`}>{formatFileSize(file.fileSize)}</span></td>
                <td><span className="file-mime truncate" title={file.mimeType}>{file.mimeType}</span></td>
                <td>
                  <time className="truncate" dateTime={file.uploadDate} title={fullDateFormat.format(new Date(file.uploadDate))}>{dateFormat.format(new Date(file.uploadDate))}</time>
                </td>
                <td>
                  <a className="icon-button" href={disabled ? undefined : downloadURL(file.id)} download={!disabled}
                    aria-disabled={disabled || undefined} aria-label={`Скачать ${file.fileName}`} title="Скачать">
                    <Download size={17} aria-hidden="true" />
                  </a>
                </td>
              </tr>
            ))}
          </tbody>
        </table>}
        {files.length === 0 && !loading && (
          <output className="empty"><FolderOpen size={25} aria-hidden="true" />{emptyMessage}</output>
        )}
      </section>
      {loading && <output className="table-loading"><span><LoaderCircle size={17} aria-hidden="true" /> Загружаем список…</span></output>}
      {files.length > 0 && (
        <div className="table-scroll-hint">
          <span>{verticalHint && <ChevronsDown size={16} aria-hidden="true" />}{scrollMessage}</span>
          {wide && <span><ChevronsLeftRight size={16} /> Прокрутите таблицу вбок</span>}
        </div>
      )}
    </div>
  )
}
