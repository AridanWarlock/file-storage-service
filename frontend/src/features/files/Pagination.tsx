import { useState } from 'react'
import { ChevronLeft, ChevronRight, ArrowRight } from 'lucide-react'
import { pageSizes } from './model'
import type { PageSize } from './model'

export function Pagination({ current, total, disabled, onPage, pageSize, onPageSize }: {
  current: number; total: number; disabled: boolean; onPage: (page: number) => void
  pageSize: number; onPageSize: (size: PageSize) => void
}) {
  const [target, setTarget] = useState('')
  const numbers = [...new Set([1, current - 1, current, current + 1, total])]
    .filter((page) => page >= 1 && page <= total).sort((a, b) => a - b)

  return (
    <div className="pagination-controls">
      <label className="page-size">
        Строк на странице
        <select value={pageSize} disabled={disabled} onChange={(event) => {
          const size = pageSizes.find((option) => option === Number(event.target.value))
          if (size !== undefined) {
            setTarget('')
            onPageSize(size)
          }
        }}>
          {pageSizes.map((size) => <option key={size} value={size}>{size}</option>)}
        </select>
      </label>
      {total > 1 && (
        <>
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
          <form className="page-jump" onSubmit={(event) => {
            event.preventDefault()
            const page = Number(target)
            if (Number.isInteger(page) && page >= 1 && page <= total) {
              if (page !== current) onPage(page)
              setTarget('')
            }
          }}>
            <input type="number" min={1} max={total} step={1} required value={target}
              aria-label="Номер страницы" placeholder={String(current)} disabled={disabled} onChange={(event) => setTarget(event.target.value)} />
            <button className="icon-button" type="submit" aria-label="Перейти к странице" title="Перейти к странице" disabled={disabled || !target}><ArrowRight size={16} /></button>
          </form>
        </>
      )}
    </div>
  )
}
