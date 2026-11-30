import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChangeEvent, SubmitEvent } from 'react'
import { Check, ChevronsDown, FilePlus, FileText, Upload, X } from 'lucide-react'
import { errorMessage } from '../../shared/errorMessage'
import type { FilesGateway, UploadResult } from './model'
import { Toast } from '../../shared/Toast'
import type { Notice } from '../../shared/Toast'
import './upload.css'
import { useScrollHint } from './useScrollHint'
import { uploadProblem } from './uploadValidation'

interface UploadPanelProps {
  uploadFiles: FilesGateway['upload']
  busy: boolean
  disabled: boolean
  onBusy: (busy: boolean) => void
  onUploaded: (notice: Notice) => void
}

interface StagedFile {
  readonly id: number
  readonly file: File
}

function uploadNotice(results: readonly UploadResult[]): Notice {
  const loaded = results.filter((result) => result.status === 'loaded').length
  const pending = results.filter((result) => result.status === 'uploading').length
  const failedNames = results.filter((result) => result.status === 'failed').map((result) => result.fileName)
  const messages = [`Загружено файлов: ${loaded}.`]
  if (pending > 0) messages.push(`В обработке: ${pending}.`)
  if (failedNames.length > 0) messages.push(`Не удалось загрузить: ${failedNames.join(', ')}.`)
  return { text: messages.join(' '), error: failedNames.length > 0 }
}

export function UploadPanel({ busy, disabled, onBusy, onUploaded, uploadFiles }: Readonly<UploadPanelProps>) {
  const dialog = useRef<HTMLDialogElement>(null)
  const input = useRef<HTMLInputElement>(null)
  const uploading = useRef(false)
  const nextFileId = useRef(0)
  const [files, setFiles] = useState<readonly StagedFile[]>([])
  const { viewport, hint, update } = useScrollHint<HTMLUListElement>(files.length)
  const [progress, setProgress] = useState<number | null>(null)
  const [error, setError] = useState<Notice | null>(null)
  const dismiss = useCallback(() => setError(null), [])

  useEffect(() => {
    function preventEscape(event: KeyboardEvent) {
      if (event.key === 'Escape' && uploading.current) event.preventDefault()
    }

    // Hiding the submit button can move focus outside the dialog during upload.
    document.addEventListener('keydown', preventEscape, true)
    return () => document.removeEventListener('keydown', preventEscape, true)
  }, [])

  function reset() {
    setFiles([])
    setError(null)
    if (input.current) input.current.value = ''
  }

  function addFiles(event: ChangeEvent<HTMLInputElement>) {
    const added = Array.from(event.currentTarget.files ?? [], (file): StagedFile => ({
      id: nextFileId.current++,
      file,
    }))
    event.currentTarget.value = ''
    if (!added.length) return
    setFiles((current) => [...current, ...added])
    setError(null)
  }

  function removeFile(id: number) {
    setFiles((current) => current.filter((entry) => entry.id !== id))
    setError(null)
  }

  function reportError(text: string) {
    setError((current) => current?.text === text ? current : { text, error: true })
  }

  async function upload() {
    const batch = files.map((entry) => entry.file)
    const problem = uploadProblem(batch)
    if (problem) {
      reportError(problem)
      return
    }
    uploading.current = true
    onBusy(true)
    try {
      const results = await uploadFiles(batch, (percent) => {
        setError(null)
        setProgress(percent)
      })
      dialog.current?.close()
      onUploaded(uploadNotice(results))
    } catch (error) {
      reportError(errorMessage(error))
    } finally {
      uploading.current = false
      setProgress(null)
      onBusy(false)
    }
  }

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!uploading.current && files.length > 0) void upload()
  }

  return (
    <>
      <button className="upload-trigger" type="button" disabled={disabled} onClick={() => dialog.current?.showModal()}>
        <Upload size={17} /> Загрузить файлы
      </button>
      <dialog ref={dialog} aria-labelledby="upload-title" onClose={reset}
        onCancel={(event) => { if (uploading.current) event.preventDefault() }}>
        <article className="upload-dialog">
          <header>
            <div className="dialog-title"><span className="dialog-icon"><Upload size={22} /></span><div>
              <h2 id="upload-title">Загрузка файлов</h2>
              <p className="upload-count">Выбрано файлов <strong>{files.length}</strong></p>
            </div></div>
            <button type="button" className="icon-button" aria-label="Закрыть окно" disabled={busy} onClick={() => dialog.current?.close()}><X size={17} /></button>
          </header>
          <form onSubmit={handleSubmit}>
            <input ref={input} className="sr-only" type="file" tabIndex={-1} multiple aria-label="Выбор файлов" disabled={busy}
              onChange={addFiles} />
            {files.length > 0 && (
              <div className="staging">
                <ul className="staged-files" ref={viewport} onScroll={update} aria-label="Файлы к загрузке">
                  {files.map(({ id, file }) => (
                    <li key={id}>
                      <FileText size={17} aria-hidden="true" />
                      <span className="truncate" title={file.name}>{file.name}</span>
                      <button type="button" className="icon-button" disabled={busy} aria-label={`Убрать ${file.name}`}
                        onClick={() => removeFile(id)}><X size={15} /></button>
                    </li>
                  ))}
                </ul>
                {hint && <p className="scroll-hint">{hint === 'more'
                  ? <><ChevronsDown size={17} /> Прокрутите, чтобы увидеть остальные файлы</>
                  : <><Check size={17} /> Вы посмотрели весь список</>}</p>}
              </div>
            )}
            <footer className="upload-actions">
              <div className="upload-buttons" data-sending={progress !== null}>
                <button type="button" className="secondary outline" disabled={busy} onClick={() => input.current?.click()}><FilePlus size={16} /> Добавить файлы</button>
                <button type="submit" disabled={files.length === 0} aria-disabled={busy || undefined}><Upload size={16} /> Загрузить{files.length ? ` (${files.length})` : ''}</button>
              </div>
              {progress !== null && (
                <div className="upload-progress">
                  <label htmlFor="upload-progress">
                    {progress < 100 ? 'Отправляем файлы' : 'Ждём ответа сервера'}
                    {progress < 100 && <span>{progress}%</span>}
                  </label>
                  <progress id="upload-progress" max={100} value={progress < 100 ? progress : undefined} />
                </div>
              )}
            </footer>
          </form>
        </article>
        {error && <Toast notice={error} dismiss={dismiss} />}
      </dialog>
    </>
  )
}
