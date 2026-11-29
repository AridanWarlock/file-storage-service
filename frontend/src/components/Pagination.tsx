import { ChevronLeft, ChevronRight } from 'lucide-react'

export function Pagination({ current, total, disabled, onPage }: {
  current: number; total: number; disabled: boolean; onPage: (page: number) => void
}) {
  if (total < 2) return null
  const numbers = [...new Set([1, current - 1, current, current + 1, total])]
    .filter((page) => page >= 1 && page <= total).sort((a, b) => a - b)
  return (
    <nav className="pagination" aria-label="Страницы списка">
      <button className="icon-button" aria-label="Предыдущая страница" disabled={disabled || current === 1} onClick={() => onPage(current - 1)}><ChevronLeft /></button>
      {numbers.map((page, i) => (
        <span key={page}>
          {i > 0 && page - numbers[i - 1] > 1 && <span className="ellipsis">…</span>}
          <button className="page-button" aria-current={page === current ? 'page' : undefined}
            aria-label={`Страница ${page}`} disabled={disabled || page === current} onClick={() => onPage(page)}>{page}</button>
        </span>
      ))}
      <button className="icon-button" aria-label="Следующая страница" disabled={disabled || current === total} onClick={() => onPage(current + 1)}><ChevronRight /></button>
    </nav>
  )
}
