import assert from 'node:assert/strict'
import test from 'node:test'
import { decodeDeleteResults, decodeFilePage, decodeUploadResults } from '../src/infrastructure/filesResponses.ts'

const file = { id: 1, fileName: 'one.txt', fileSize: 10, mimeType: 'text/plain', uploadDate: '2026-11-30T12:00:00Z' }
const responseError = /Сервер вернул неожиданный ответ/

test('decodes a page and an empty list with compatible extra fields', () => {
  assert.deepEqual(decodeFilePage({ data: [file], total: 12, extra: true }), { data: [file], total: 12 })
  assert.deepEqual(decodeFilePage({ data: [], total: 0 }), { data: [], total: 0 })
})

test('rejects a malformed page before rendering dates', () => {
  assert.throws(() => decodeFilePage({ data: [{ ...file, uploadDate: 'invalid' }], total: 1 }), responseError)
  assert.throws(() => decodeFilePage({ data: [file], total: 0 }), responseError)
  assert.throws(() => decodeFilePage('<html>gateway</html>'), responseError)
  assert.throws(() => decodeFilePage(undefined), responseError)
})

test('validates each upload result, including mixed outcomes', () => {
  const mixed = [
    { fileName: 'one.txt', status: 'loaded', id: 1 },
    { fileName: 'two.txt', status: 'uploading' },
    { fileName: 'three.txt', status: 'failed', error: 'upload_failed' },
  ]
  assert.deepEqual(decodeUploadResults(mixed), mixed)
  assert.throws(() => decodeUploadResults([{ fileName: 'one.txt', status: 'other' }]), responseError)
})

test('validates each deletion result, including missing files', () => {
  const mixed = [{ id: 1, deleted: true }, { id: 2, deleted: false, error: 'not_found' }]
  assert.deepEqual(decodeDeleteResults(mixed), mixed)
  assert.throws(() => decodeDeleteResults([{ id: 1, deleted: 'true' }]), responseError)
  assert.throws(() => decodeDeleteResults([{ id: '1', deleted: true }]), responseError)
})
