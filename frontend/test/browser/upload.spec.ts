import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'

const fileName = 'example.txt'
const filesURL = '/api/v1/files'
const submitName = 'Загрузить (1)'
const serverError = 'Хранилище временно недоступно.'

async function openUpload(page: Page) {
  await page.route((url) => url.pathname === filesURL && url.searchParams.has('limit'),
    (route) => route.fulfill({ json: { data: [], total: 0 } }))
  await page.goto('/')
  await page.getByRole('button', { name: 'Загрузить файлы', exact: true }).click()
}

async function openUploadWithFile(page: Page) {
  await openUpload(page)
  await page.getByLabel('Выбор файлов').setInputFiles({
    name: fileName,
    mimeType: 'text/plain',
    buffer: Buffer.from('test upload'),
  })
}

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
  await openUploadWithFile(page)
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
  await openUploadWithFile(page)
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
  await openUploadWithFile(page)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.getByRole('button', { name: 'Загрузить файлы', exact: true })).toBeFocused()
})

test('sends a multipart batch, reports mixed outcomes and refreshes the list', async ({ page }) => {
  await page.route(filesURL, (route) => route.fulfill({
    json: [
      { fileName: 'saved.txt', status: 'loaded' },
      { fileName: 'pending.txt', status: 'uploading' },
      { fileName: 'failed.txt', status: 'failed' },
    ],
  }))
  await openUpload(page)
  const dialog = page.getByRole('dialog')
  const names = ['saved.txt', 'pending.txt', 'failed.txt']
  await dialog.getByLabel('Выбор файлов').setInputFiles(names.map((name) => ({
    name, mimeType: 'text/plain', buffer: Buffer.from(name),
  })))

  const upload = page.waitForRequest((request) => request.method() === 'POST' && new URL(request.url()).pathname === filesURL)
  const refreshed = page.waitForRequest((request) => request.method() === 'GET' && new URL(request.url()).pathname === filesURL)
  await dialog.getByRole('button', { name: 'Загрузить (3)' }).click()
  const request = await upload
  expect(request.headers()['content-type']).toMatch(/^multipart\/form-data; boundary=/)
  for (const name of names) {
    expect(request.postData()).toContain(`name="files"; filename="${name}"`)
  }
  await refreshed
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('alert')).toHaveText('Загружено файлов: 1. В обработке: 1. Не удалось загрузить: failed.txt.')
})

const rejectedBatches = [
  { sizes: [8, 8, 8], reason: 'За один запрос можно загрузить до 2 файлов.' },
  { sizes: [17], reason: 'Файл «file-1.txt» слишком большой. Размер одного файла — не более 16 Б.' },
  { sizes: [16, 16], reason: 'За одну загрузку можно отправить не более 32 Б. Разделите файлы на несколько загрузок.' },
]

for (const { sizes, reason } of rejectedBatches) {
  test(`validates a batch with file sizes ${sizes.join(', ')} before uploading`, async ({ page }) => {
    await page.route('/', async (route) => {
      const response = await route.fetch()
      const body = (await response.text())
        .replace('$UPLOAD_MAX_FILES', '2')
        .replace('$UPLOAD_MAX_FILE_BYTES', '16')
        .replace('$UPLOAD_MAX_BODY_BYTES', '32')
      await route.fulfill({ response, body })
    })
    let requests = 0
    await page.route(filesURL, async (route) => {
      requests += 1
      await route.fulfill({ json: [] })
    })
    await openUpload(page)
    const dialog = page.getByRole('dialog')
    await dialog.getByLabel('Выбор файлов').setInputFiles(sizes.map((size, index) => ({
      name: `file-${index + 1}.txt`, mimeType: 'text/plain', buffer: Buffer.alloc(size),
    })))
    await dialog.getByRole('button', { name: `Загрузить (${sizes.length})` }).click()
    await expect(dialog.getByRole('alert')).toHaveText(reason)
    await expect(dialog.getByRole('listitem')).toHaveCount(sizes.length)
    expect(requests).toBe(0)
  })
}
