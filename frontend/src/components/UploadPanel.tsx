import { useRef, useState } from 'react'
import type { SubmitEvent } from 'react'
import { UploadCloud } from 'lucide-react'
import { errorMessage, uploadFiles } from '../files/api'
import type { UploadResult } from '../files/api'

const status: Record<UploadResult['status'], string> = {
  loaded: 'Загружен',
  uploading: 'Сервер продолжает обработку',
  failed: 'Не удалось сохранить файл',
}

export function UploadPanel({ busy, disabled, onBusy, onUploaded }: {
  busy: boolean; disabled: boolean; onBusy: (busy: boolean) => void; onUploaded: () => void
}) {
  const input = useRef<HTMLInputElement>(null)
  const [files, setFiles] = useState<File[]>([])
  const [results, setResults] = useState<UploadResult[]>([])
  const [error, setError] = useState('')

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    onBusy(true)
    setError('')
    setResults([])
    try {
      setResults(await uploadFiles(files))
      if (input.current) input.current.value = ''
      setFiles([])
      onUploaded()
    } catch (error) {
      setError(errorMessage(error))
    } finally {
      onBusy(false)
    }
  }

  return (
    <section className="panel upload-panel" aria-labelledby="upload-title">
      <form className="upload-bar" onSubmit={submit}>
        <div className="upload-label">
          <span className="upload-icon"><UploadCloud size={20} /></span>
          <div><h2 id="upload-title">Загрузка файлов</h2><small>{files.length ? `Выбрано файлов: ${files.length}` : 'Можно выбрать несколько файлов'}</small></div>
        </div>
        <div className="actions">
          <input ref={input} className="sr-only" type="file" tabIndex={-1} multiple aria-label="Выбор файлов" disabled={disabled}
            onChange={(event) => setFiles(Array.from(event.target.files ?? []))} />
          <button type="button" className="secondary outline" disabled={disabled} onClick={() => input.current?.click()}>Выбрать файлы</button>
          <button type="submit" disabled={disabled || files.length === 0} aria-busy={busy}>{busy ? 'Загружаем…' : 'Загрузить'}</button>
        </div>
      </form>
      {files.length > 0 && <p className="file-preview">{files.map((file) => file.name).join(', ')}</p>}
      <div aria-live="polite">
        {error && <p className="notice error" role="alert">{error}</p>}
        {results.length > 0 && (
          <ul className="upload-results" aria-label="Результат загрузки">
            {results.map((file, i) => (
              <li key={i} className={file.status === 'failed' ? 'error' : undefined}>
                <strong>{file.fileName}</strong> · {status[file.status]}
                {file.error && file.error !== 'upload_failed' ? ` (${file.error})` : ''}
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  )
}
