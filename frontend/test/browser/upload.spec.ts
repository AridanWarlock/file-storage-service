import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'

const fileName = 'example.txt'
const filesURL = '/api/v1/files'
const submitName = 'Загрузить (1)'
const serverError = 'Хранилище временно недоступно.'

test.beforeEach(async ({ page }) => {
  await page.route((url) => url.pathname === filesURL && url.searchParams.has('limit'),
    (route) => route.fulfill({ json: { data: [], total: 0 } }))
  await page.goto('/')
  await page.getByRole('button', { name: 'Загрузить файлы', exact: true }).click()
  await page.getByLabel('Выбор файлов').setInputFiles({
    name: fileName,
    mimeType: 'text/plain',
    buffer: Buffer.from('test upload'),
  })
})

async function holdUpload(page: Page, reply: { status: number, json: unknown }) {
  let release = () => {}
  const pending = new Promise<void>((resolve) => { release = resolve })
  await page.route(filesURL, async (route) => {
    await pending
    await route.fulfill(reply)
  }, { times: 1 })
  return release
}

async function pressEscapeDuringUpload(page: Page) {
  const dialog = page.getByRole('dialog')
  const submit = dialog.getByRole('button', { name: submitName })
  await submit.click()
  await expect(dialog.getByRole('progressbar')).toBeVisible()

  // Observe the real keydown after React handles it, before the browser's default action.
  await dialog.evaluate((element) => {
    document.addEventListener('keydown', (event) => {
      element.setAttribute('data-escape-prevented', String(event.defaultPrevented))
    }, { once: true })
  })
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveAttribute('data-escape-prevented', 'true')
  await expect(dialog).toBeVisible()
  await expect(dialog.getByText(fileName, { exact: true })).toBeVisible()
}

test('Escape keeps the upload visible until success and the list unlocks', async ({ page }) => {
  const release = await holdUpload(page, { status: 200, json: [{ fileName, status: 'loaded' }] })
  try {
    await pressEscapeDuringUpload(page)
  } finally {
    release()
  }

  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.getByRole('status').filter({ hasText: 'Загружено файлов: 1.' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Обновить список' })).toBeEnabled()
})

test('after Escape and a failed upload the error is visible and the file can be retried', async ({ page }) => {
  const release = await holdUpload(page, { status: 503, json: { detail: serverError } })
  try {
    await pressEscapeDuringUpload(page)
  } finally {
    release()
  }

  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('alert')).toHaveText(serverError)
  await expect(dialog.getByText(fileName, { exact: true })).toBeVisible()
  const submit = dialog.getByRole('button', { name: submitName })
  await expect(submit).toBeEnabled()

  await page.route(filesURL, (route) => route.fulfill({ json: [{ fileName, status: 'loaded' }] }), { times: 1 })
  await submit.click()
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('status').filter({ hasText: 'Загружено файлов: 1.' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Обновить список' })).toBeEnabled()
})

test('Escape closes the dialog while no upload is running', async ({ page }) => {
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.getByRole('button', { name: 'Загрузить файлы', exact: true })).toBeFocused()
})
