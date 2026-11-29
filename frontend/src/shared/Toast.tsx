import './toast.css'
import { useEffect } from 'react'
import { CircleAlert, CircleCheck, X } from 'lucide-react'

export interface Notice {
  readonly text: string
  readonly error?: boolean
}

export function Toast({ notice, dismiss }: Readonly<{ notice: Notice; dismiss: () => void }>) {
  useEffect(() => {
    const timer = globalThis.setTimeout(dismiss, 6500)
    return () => globalThis.clearTimeout(timer)
  }, [notice, dismiss])

  const Icon = notice.error ? CircleAlert : CircleCheck
  return (
    <div className={`toast${notice.error ? ' error' : ''}`}>
      <Icon size={19} aria-hidden="true" />
      {notice.error ? <span role="alert">{notice.text}</span> : <output>{notice.text}</output>}
      <button type="button" className="icon-button" aria-label="Закрыть уведомление" onClick={dismiss}><X size={16} /></button>
    </div>
  )
}
