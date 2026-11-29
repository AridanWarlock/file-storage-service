const sizeFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 1 })
const units = ['Б', 'КиБ', 'МиБ', 'ГиБ', 'ТиБ', 'ПиБ']

export function formatFileSize(bytes: number) {
  let size = bytes
  let unit = 0
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024
    unit++
  }
  return `${sizeFormat.format(size)} ${units[unit]}`
}
