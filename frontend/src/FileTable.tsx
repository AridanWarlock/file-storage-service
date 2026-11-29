import { downloadURL } from './api'
import type { FileMeta } from './api'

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
  selected: ReadonlySet<number>
  disabled: boolean
  onToggle: (id: number) => void
}

export function FileTable({ files, selected, disabled, onToggle }: FileTableProps) {
  return (
    <div className="overflow-auto">
      <table aria-label="Список файлов">
        <thead>
          <tr>
            <th scope="col">Выбор</th>
            <th scope="col">Имя</th>
            <th scope="col">Размер</th>
            <th scope="col">Загружен</th>
            <th scope="col">Действие</th>
          </tr>
        </thead>
        <tbody>
          {files.map((file) => (
            <tr key={file.id}>
              <td>
                <input
                  type="checkbox"
                  aria-label={`Выбрать ${file.fileName}`}
                  checked={selected.has(file.id)}
                  disabled={disabled}
                  onChange={() => onToggle(file.id)}
                />
              </td>
              <td className="file-name">{file.fileName}</td>
              <td className="nowrap">{formatSize(file.fileSize)}</td>
              <td className="nowrap">
                <time dateTime={file.uploadDate}>{dateFormat.format(new Date(file.uploadDate))}</time>
              </td>
              <td>
                <a href={downloadURL(file.id)} download aria-label={`Скачать ${file.fileName}`}>
                  Скачать
                </a>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
