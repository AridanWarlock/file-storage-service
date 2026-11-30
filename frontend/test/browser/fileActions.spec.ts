import { expect, test } from '@playwright/test'
import type { FileMeta } from '../../src/features/files/model'

const filesPath = '/api/v1/files'
const files = Array.from({ length: 12 }, (_, index): FileMeta => ({
  id: index + 1,
  fileName: `file-${index + 1}.txt`,
  fileSize: 20,
  uploadDate: '2026-11-30T14:00:00Z',
  mimeType: 'text/plain',
}))

test('cancels deletion, then deletes the selected page and returns to the last available page', async ({ page }) => {
  let remaining = files
  const deleteBodies: string[] = []
  await page.route((url) => url.pathname === filesPath, async (route) => {
    if (route.request().method() === 'DELETE') {
      deleteBodies.push(route.request().postData() ?? '')
      remaining = files.slice(0, 10)
      await route.fulfill({ json: [{ id: 11, deleted: true }, { id: 12, deleted: false }] })
      return
    }
    const offset = Number(new URL(route.request().url()).searchParams.get('offset'))
    await route.fulfill({ json: { data: remaining.slice(offset, offset + 10), total: remaining.length } })
  })
  await page.goto('/?page=2')
  await page.getByRole('checkbox', { name: 'Выбрать всё на странице' }).check()
  const remove = page.getByRole('button', { name: /Удалить/ })
  page.once('dialog', (dialog) => dialog.dismiss())
  await remove.click()
  expect(deleteBodies).toEqual([])
  await expect(page.getByRole('checkbox', { name: 'Выбрать file-11.txt' })).toBeChecked()

  page.once('dialog', (dialog) => dialog.accept())
  await remove.click()
  await expect(page.getByRole('status').filter({ hasText: 'Удалено: 1 · Уже отсутствовали: 1' })).toBeVisible()
  await expect(page.getByText('1–10 из 10')).toBeVisible()
  await expect(page).toHaveURL('/')
  await expect(page.getByRole('checkbox', { name: 'Выбрать всё на странице' })).not.toBeChecked()
  await expect(remove).toBeDisabled()
  expect(deleteBodies.map((body): unknown => JSON.parse(body))).toEqual([{ ids: [11, 12] }])
})

test('downloads only selected files using individual GET requests and the server filenames', async ({ page }) => {
  await page.route((url) => url.pathname === filesPath,
    (route) => route.fulfill({ json: { data: files.slice(0, 3), total: 3 } }))
  const downloads: Record<string, string> = {}
  page.on('download', (download) => {
    downloads[new URL(download.url()).pathname] = download.suggestedFilename()
  })
  await page.goto('/')
  await page.getByRole('checkbox', { name: 'Выбрать file-1.txt' }).check()
  await page.getByRole('checkbox', { name: 'Выбрать file-3.txt' }).check()
  await page.getByRole('button', { name: 'Скачать выбранное' }).click()

  await expect.poll(() => downloads).toEqual({
    '/api/v1/files/1/download': 'original-1.txt',
    '/api/v1/files/3/download': 'original-3.txt',
  })
})
