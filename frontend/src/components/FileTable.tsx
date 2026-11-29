import { ArrowDown, ArrowUp, ArrowUpDown, Download, FileText } from 'lucide-react'
import { downloadURL } from '../files/api'
import type { FileMeta, FileQuery, SortField } from '../files/api'

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  dateStyle: 'medium',
  timeStyle: 'short',
})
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
  onToggle: (id: number) => void
}

export function FileTable({ files, selected, disabled, query, onSort, onToggle }: FileTableProps) {
  return (
    <div className="overflow-auto">
      <table aria-label="Список файлов">
        <thead>
          <tr>
            <th scope="col">Выбор</th>
            {([['fileName', 'Имя файла'], ['fileSize', 'Размер'], ['uploadDate', 'Загружен']] as const).map(([field, label]) => {
              const active = query.sort === field
              const Icon = !active ? ArrowUpDown : query.order === 'asc' ? ArrowUp : ArrowDown
              return (
                <th key={field} scope="col" aria-sort={active ? (query.order === 'asc' ? 'ascending' : 'descending') : undefined}>
                  <button className="sort-button" disabled={disabled} onClick={() => onSort(field)}>{label}<Icon size={13} /></button>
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
              <td className="file-name"><span><FileText aria-hidden="true" size={17} />{file.fileName}</span></td>
              <td className="nowrap">{formatSize(file.fileSize)}</td>
              <td className="nowrap">
                <time dateTime={file.uploadDate}>{dateFormat.format(new Date(file.uploadDate))}</time>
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
