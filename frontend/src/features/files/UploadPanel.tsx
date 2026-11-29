import { useCallback, useRef, useState } from 'react'
import { Check, ChevronsDown, FilePlus, FileText, Upload, X } from 'lucide-react'
import { errorMessage } from '../../shared/errorMessage'
import type { FilesGateway } from './model'
import { Toast } from '../../shared/Toast'
import type { Notice } from '../../shared/Toast'
import './upload.css'
import { useScrollHint } from './useScrollHint'

export function UploadPanel({ busy, disabled, onBusy, onUploaded, uploadFiles }: {
  uploadFiles: FilesGateway['upload']; busy: boolean; disabled: boolean; onBusy: (busy: boolean) => void; onUploaded: (notice: Notice) => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const input = useRef<HTMLInputElement>(null)
  const [files, setFiles] = useState<File[]>([])
  const { viewport, hint, update } = useScrollHint<HTMLUListElement>(files.length)
  const [progress, setProgress] = useState<number | null>(null)
  const [error, setError] = useState<Notice | null>(null)
  const dismiss = useCallback(() => setError(null), [])

  function reset() {
    setFiles([])
    setError(null)
    if (input.current) input.current.value = ''
  }

  async function upload() {
    onBusy(true)
    try {
      const results = await uploadFiles(files, (percent) => {
        setError(null)
        setProgress(percent)
      })
      const loaded = results.filter((file) => file.status === 'loaded').length
      const pending = results.filter((file) => file.status === 'uploading').length
      const failed = results.filter((file) => file.status === 'failed')
      dialog.current?.close()
      onUploaded({
        text: [
          `Загружено файлов: ${loaded}.`,
          pending > 0 ? `В обработке: ${pending}.` : '',
          failed.length > 0 ? `Не удалось загрузить: ${failed.map((file) => file.fileName).join(', ')}.` : '',
        ].filter(Boolean).join(' '),
        error: failed.length > 0,
      })
    } catch (error) {
      const text = errorMessage(error)
      setError((current) => current?.text === text ? current : { text, error: true })
    } finally {
      setProgress(null)
      onBusy(false)
    }
  }

  return (
    <>
      <button className="upload-trigger" type="button" disabled={disabled} onClick={() => dialog.current?.showModal()}>
        <Upload size={17} /> Загрузить файлы
      </button>
      <dialog ref={dialog} aria-labelledby="upload-title" onClose={reset} onCancel={(event) => { if (busy) event.preventDefault() }}>
        <article className="upload-dialog">
          <header>
            <div className="dialog-title"><span className="dialog-icon"><Upload size={22} /></span><div>
              <h2 id="upload-title">Загрузка файлов</h2>
              <p className="upload-count">Выбрано файлов <strong>{files.length}</strong></p>
            </div></div>
            <button type="button" className="icon-button" aria-label="Закрыть окно" disabled={busy} onClick={() => dialog.current?.close()}><X size={17} /></button>
          </header>
          <form onSubmit={(event) => {
            event.preventDefault()
            if (!busy && files.length > 0) void upload()
          }}>
            <input ref={input} className="sr-only" type="file" tabIndex={-1} multiple aria-label="Выбор файлов" disabled={busy}
              onChange={(event) => {
                const added = Array.from(event.currentTarget.files ?? [])
                setFiles((current) => [...current, ...added])
                if (added.length) setError(null)
                event.currentTarget.value = ''
              }} />
            {files.length > 0 && (
              <div className="staging">
                <ul className="staged-files" ref={viewport} onScroll={update} aria-label="Файлы к загрузке">
                  {files.map((file, index) => (
                    <li key={index}>
                      <FileText size={17} aria-hidden="true" />
                      <span className="truncate" title={file.name}>{file.name}</span>
                      <button type="button" className="icon-button" disabled={busy} aria-label={`Убрать ${file.name}`}
                        onClick={() => {
                          setFiles((current) => current.filter((_, position) => position !== index))
                          setError(null)
                        }}><X size={15} /></button>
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
                  <label htmlFor="upload-progress">{progress < 100 ? 'Отправляем файлы' : 'Сервер сохраняет файлы'} <span>{progress}%</span></label>
                  <progress id="upload-progress" max={100} value={progress} />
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
