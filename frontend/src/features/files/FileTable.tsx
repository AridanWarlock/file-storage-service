import { useLayoutEffect } from 'react'
import { ArrowDown, ArrowUp, ChevronsDown, ChevronsLeftRight, Download, FileText, FolderOpen, LoaderCircle } from 'lucide-react'
import './table.css'
import type { FileMeta, FileQuery, SortField } from './model'
import { useScrollHint } from './useScrollHint'

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  dateStyle: 'medium',
  timeStyle: 'short',
})
const fullDateFormat = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'full', timeStyle: 'long' })
const sizeFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 1 })

function formatSize(bytes: number) {
  const units = ['Б', 'КиБ', 'МиБ', 'ГиБ', 'ТиБ']
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  return `${sizeFormat.format(value)} ${units[unit]}`
}

interface FileTableProps {
  files: FileMeta[]
  selected: readonly number[]
  disabled: boolean
  loading: boolean
  error: boolean
  multiPage: boolean
  query: FileQuery
  onSort: (field: SortField) => void
  downloadURL: (id: number) => string
  onToggle: (id: number) => void
  onToggleAll: () => void
}

export function FileTable({ files, selected, disabled, loading, error, multiPage, query, onSort, onToggle, onToggleAll, downloadURL }: FileTableProps) {
  const allSelected = files.length > 0 && selected.length === files.length
  const { viewport, hint, wide, update } = useScrollHint<HTMLDivElement>(files.length)

  useLayoutEffect(() => {
    viewport.current?.scrollTo({ top: 0 })
  }, [query, viewport])

  return (
    <div className="file-table">
      <div className="file-table-viewport" data-multi-page={multiPage} data-page-size={query.limit}
        ref={viewport} onScroll={update} tabIndex={files.length ? 0 : undefined} role="region" aria-label="Таблица файлов" aria-busy={loading}>
        {files.length > 0 ? <table aria-label="Список файлов">
          <colgroup><col className="select-column" /><col /><col className="size-column" />
            <col className="date-column" /><col className="download-column" /></colgroup>
          <thead>
            <tr>
              <th scope="col">
                <input type="checkbox" aria-label="Выбрать всё на странице" title="Выбрать всё на странице"
                  checked={allSelected} disabled={disabled || files.length === 0} onChange={onToggleAll}
                  ref={(input) => { if (input) input.indeterminate = selected.length > 0 && !allSelected }} />
              </th>
              {([['fileName', 'Имя файла'], ['fileSize', 'Размер'], ['uploadDate', 'Загружен']] as const).map(([field, label]) => {
                const active = query.sort === field
                const Icon = query.order === 'asc' ? ArrowUp : ArrowDown
                return (
                  <th key={field} scope="col" aria-sort={active ? (query.order === 'asc' ? 'ascending' : 'descending') : undefined}>
                    <button className="sort-button" disabled={disabled} onClick={() => onSort(field)}>{label}<span className="sort-icon">{active && <Icon size={13} aria-hidden="true" />}</span></button>
                  </th>
                )
              })}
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
                <td><span className="file-name"><FileText aria-hidden="true" size={17} /><span className="truncate" title={file.fileName}>{file.fileName}</span></span></td>
                <td><span className="truncate" title={`${file.fileSize.toLocaleString('ru-RU')} Б`}>{formatSize(file.fileSize)}</span></td>
                <td>
                  <time className="truncate" dateTime={file.uploadDate} title={fullDateFormat.format(new Date(file.uploadDate))}>{dateFormat.format(new Date(file.uploadDate))}</time>
                </td>
                <td>
                  <a className="icon-button" href={downloadURL(file.id)} download aria-label={`Скачать ${file.fileName}`} title="Скачать">
                    <Download size={17} aria-hidden="true" />
                  </a>
                </td>
              </tr>
            ))}
          </tbody>
        </table> : !loading && (
          <div className="empty" role="status"><FolderOpen size={25} />
            {error ? 'Список недоступен' : query.name ? 'Нет файлов с таким именем' : 'Файлов пока нет'}
          </div>
        )}
      </div>
      {loading && <div className="table-loading" role="status"><span><LoaderCircle size={17} /> Загружаем список…</span></div>}
      {files.length > 0 && (multiPage || hint || wide) && (
        <div className="table-scroll-hint">
          {hint ? <span><ChevronsDown size={16} /> {hint === 'more' ? 'Прокрутите таблицу вниз' : 'Конец страницы'}</span>
            : multiPage && <span>Все строки страницы видны</span>}
          {wide && <span><ChevronsLeftRight size={16} /> Прокрутите таблицу вбок</span>}
        </div>
      )}
    </div>
  )
}
