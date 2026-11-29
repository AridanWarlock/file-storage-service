import { useState } from 'react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { pageSizes } from './model'
import type { PageSize } from './model'

const pagePlural = new Intl.PluralRules('ru')
const pageNames: Partial<Record<Intl.LDMLPluralRule, string>> = { one: 'страница', few: 'страницы' }

interface PaginationProps {
  current: number
  total: number
  disabled: boolean
  onPage: (page: number) => void
  pageSize: number
  onPageSize: (size: PageSize) => void
  onInvalidPage: (message: string) => void
}

function pageNumbers(current: number, total: number): readonly (number | null)[] {
  if (total <= 4) return Array.from({ length: Math.max(1, total) }, (_, index) => index + 1)
  if (current <= 2) return [1, 2, null, total]
  return [1, null, Math.min(current, total - 1), total]
}

export function Pagination({ current, total, disabled, onPage, pageSize, onPageSize, onInvalidPage }: Readonly<PaginationProps>) {
  const [target, setTarget] = useState('')
  const numbers = pageNumbers(current, total)
  const pageCountMessage = `Всего ${total} ${pageNames[pagePlural.select(total)] ?? 'страниц'}`

  function openPage(page: number) {
    setTarget('')
    if (page !== current) onPage(page)
  }

  return (
    <div className="pagination-controls">
      <label className="page-size">
        <span>Файлов на странице</span>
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
      <nav className="pagination" aria-label="Страницы списка">
        <button className="icon-button" aria-label="Предыдущая страница" disabled={disabled || current <= 1 || total <= 1} onClick={() => openPage(current - 1)}><ChevronLeft /></button>
        {numbers.map((page) => page === null
          ? <span className="page-gap" key="gap" aria-hidden="true">…</span>
          : <button key={page} className="page-button" aria-current={total > 0 && page === current ? 'page' : undefined}
              aria-label={`Страница ${page}`} title={`Страница ${page}`} disabled={disabled || page === current || page > total}
              onClick={() => openPage(page)}>{page}</button>
        )}
        <button className="icon-button page-next" aria-label="Следующая страница" disabled={disabled || current >= total} onClick={() => openPage(current + 1)}><ChevronRight /></button>
      </nav>
      <form className="page-jump" noValidate onSubmit={(event) => {
        event.preventDefault()
        if (disabled || total <= 1 || !target.trim()) return
        const page = Number(target)
        if (!/^\d+$/.test(target.trim()) || page < 1 || page > total) {
          onInvalidPage(pageCountMessage)
          return
        }
        openPage(page)
      }}>
        <label>
          <span>К странице</span>
          <input type="text" inputMode="numeric" enterKeyHint="go" value={target}
            aria-label="Номер страницы" title={`${pageCountMessage} · Перейти по Enter`}
            placeholder={total > 0 ? String(current) : '—'} disabled={total <= 1} readOnly={disabled}
            onChange={(event) => setTarget(event.target.value)} />
        </label>
      </form>
    </div>
  )
}
