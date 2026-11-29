import { ArrowDown, ArrowUp, Download, FileText } from 'lucide-react'
import './table.css'
import type { FileMeta, FileQuery, SortField } from './model'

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
  query: FileQuery
  onSort: (field: SortField) => void
  downloadURL: (id: number) => string
  onToggle: (id: number) => void
  onToggleAll: () => void
}

export function FileTable({ files, selected, disabled, query, onSort, onToggle, onToggleAll, downloadURL }: FileTableProps) {
  const allSelected = files.length > 0 && selected.length === files.length

  return (
    <div className="file-table-viewport">
      <table aria-label="Список файлов">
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
      </table>
    </div>
  )
}
