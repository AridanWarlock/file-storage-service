import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import type { FileMeta } from '../../src/features/files/model'

const filesPath = '/api/v1/files'
const files = Array.from({ length: 45 }, (_, index): FileMeta => ({
  id: index + 1,
  fileName: `report-${String(index + 1).padStart(2, '0')}.txt`,
  fileSize: (index + 1) * 1024,
  uploadDate: '2026-11-30T14:00:00Z',
  mimeType: 'text/plain',
}))

async function mockFiles(page: Page) {
  await page.route((url) => url.pathname === filesPath, async (route) => {
    const query = new URL(route.request().url()).searchParams
    const name = query.get('name') ?? ''
    const offset = Number(query.get('offset'))
    const limit = Number(query.get('limit'))
    const matching = files.filter((file) => file.fileName.includes(name))
    if (query.get('order') === 'desc') matching.reverse()
    await route.fulfill({ json: { data: matching.slice(offset, offset + limit), total: matching.length } })
  })
}

test('sorts by MIME type and clears selection when the query changes', async ({ page }) => {
  await mockFiles(page)
  await page.goto('/')
  const table = page.getByRole('table', { name: 'Список файлов' })
  const selectAll = table.getByRole('checkbox', { name: 'Выбрать всё на странице' })
  await selectAll.check()
  await expect(table.getByRole('checkbox', { checked: true })).toHaveCount(11)
  const mime = table.getByRole('columnheader', { name: 'MIME-тип' })

  const mimeRequest = (url: string, order: string) => {
    const { pathname, searchParams } = new URL(url)
    return pathname === filesPath && searchParams.get('sort') === 'mimeType' && searchParams.get('order') === order
  }
  const ascending = page.waitForRequest((request) => mimeRequest(request.url(), 'asc'))
  await mime.getByRole('button').click()
  await ascending
  await expect(mime).toHaveAttribute('aria-sort', 'ascending')
  await expect(table.getByRole('checkbox', { checked: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Скачать выбранное' })).toBeDisabled()

  const descending = page.waitForRequest((request) => mimeRequest(request.url(), 'desc'))
  await mime.getByRole('button').click()
  await descending
  await expect(mime).toHaveAttribute('aria-sort', 'descending')
})

test('jumps by page number, restores settings on reload and resets page when page size changes', async ({ page }) => {
  await mockFiles(page)
  await page.goto('/?name=report&sort=fileName&order=asc&limit=20')
  const pageNumber = page.getByRole('textbox', { name: 'Номер страницы' })
  await pageNumber.fill('4')
  await pageNumber.press('Enter')
  await expect(page.getByRole('alert')).toHaveText('Всего 3 страницы')
  await expect(page.getByRole('button', { name: 'Страница 1' })).toHaveAttribute('aria-current', 'page')

  await pageNumber.fill('3')
  await pageNumber.press('Enter')
  await expect(page.getByText('41–45 из 45')).toBeVisible()
  await expect(page).toHaveURL(/page=3/)
  await page.reload()
  await expect(page.getByRole('button', { name: 'Страница 3' })).toHaveAttribute('aria-current', 'page')
  await expect(page.getByRole('searchbox')).toHaveValue('report')
  await expect(page.getByRole('columnheader', { name: 'Имя файла' })).toHaveAttribute('aria-sort', 'ascending')

  const pageSize = page.getByRole('combobox', { name: 'Файлов на странице' })
  await expect(pageSize).toHaveValue('20')
  await pageSize.selectOption('50')
  await expect(page.getByText('1–45 из 45')).toBeVisible()
  await expect(page).toHaveURL(/limit=50$/)
  await expect(page.getByRole('button', { name: 'Следующая страница' })).toBeDisabled()
})

test('applies search on submit or refresh and clears it explicitly', async ({ page }) => {
  await mockFiles(page)
  await page.goto('/')
  const search = page.getByRole('searchbox')
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  await search.fill('  report-01  ')
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  await search.press('Enter')
  await expect(page.getByRole('cell', { name: 'report-01.txt', exact: true })).toBeVisible()
  await expect(page.getByText('1–1 из 1')).toBeVisible()
  await expect(page).toHaveURL(/name=report-01$/)

  await search.fill('missing')
  await page.getByRole('button', { name: 'Обновить список' }).click()
  await expect(page.getByText('Нет файлов с таким именем')).toBeVisible()
  await page.getByRole('button', { name: 'Сбросить поиск' }).click()
  await expect(search).toHaveValue('')
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  await expect(page).toHaveURL('/')
})

test('keeps the last page on a gateway error and retries the same query', async ({ page }) => {
  await mockFiles(page)
  let failedURL = ''
  await page.route((url) => url.searchParams.get('name') === 'report-01', async (route) => {
    failedURL = route.request().url()
    await route.fulfill({
      status: 503,
      contentType: 'text/html',
      body: '<h1>Unavailable</h1>',
      headers: { 'X-Trace-ID': 'test-503' },
    })
  }, { times: 1 })
  await page.goto('/')
  const row = page.getByRole('checkbox', { name: 'Выбрать report-45.txt' })
  await expect(row).toBeEnabled()
  const search = page.getByRole('searchbox')
  await search.fill('report-01')
  await search.press('Enter')
  await expect(page.getByRole('alert')).toContainText('Код запроса: test-503.')
  await expect(page.getByRole('alert')).toContainText('Показаны файлы из предыдущего запроса.')
  await expect(row).toBeDisabled()
  await expect(page.getByRole('link', { name: 'Скачать report-45.txt' })).toHaveCount(0)
  await expect(page).toHaveURL('/')

  await search.fill('report-02')
  const retry = page.waitForRequest((request) => request.url() === failedURL)
  await page.getByRole('button', { name: 'Повторить' }).click()
  await retry
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(page.getByRole('checkbox', { name: 'Выбрать report-01.txt' })).toBeEnabled()
  await expect(page).toHaveURL(/name=report-01$/)
})

test('reports an invalid initial response and recovers on retry', async ({ page }) => {
  await mockFiles(page)
  let recovered = false
  await page.route((url) => url.pathname === filesPath, (route) => {
    if (recovered) return route.fallback()
    return route.fulfill({ json: { data: [{ ...files[0], uploadDate: 'invalid' }], total: 1 } })
  })
  await page.goto('/')
  await expect(page.getByRole('alert')).toHaveText('Сервер вернул неожиданный ответ. Попробуйте ещё раз.')
  await expect(page.getByText('Список недоступен')).toBeVisible()
  await expect(page.getByRole('table')).toHaveCount(0)

  recovered = true
  await page.getByRole('button', { name: 'Повторить' }).click()
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  await expect(page.getByRole('alert')).toHaveCount(0)
})

test('drops a pending search when the input is cleared', async ({ page }) => {
  await mockFiles(page)
  let release = () => {}
  const pending = new Promise<void>((resolve) => { release = resolve })
  await page.route((url) => url.searchParams.get('name') === 'report-01', async (route) => {
    await pending
    await route.fallback()
  })
  await page.goto('/')
  const search = page.getByRole('searchbox')
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  const requested = page.waitForRequest(/&name=report-01$/)
  try {
    await search.fill('report-01')
    await search.press('Enter')
    await requested
    const aborted = page.waitForEvent('requestfailed', (request) => request.url().endsWith('&name=report-01'))
    await search.clear()
    await aborted
    await expect(page.getByRole('region', { name: 'Таблица файлов' })).toHaveAttribute('aria-busy', 'false')
  } finally {
    release()
  }
  await expect(page).toHaveURL('/')
  await expect(page.getByText('1–10 из 45')).toBeVisible()
  await expect(page.getByRole('alert')).toHaveCount(0)
})
