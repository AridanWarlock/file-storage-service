import './toast.css'
import { useEffect } from 'react'
import { CircleAlert, CircleCheck, X } from 'lucide-react'

export interface Notice {
  text: string
  error?: boolean
}

export function Toast({ notice, dismiss }: { notice: Notice; dismiss: () => void }) {
  useEffect(() => {
    const timer = window.setTimeout(dismiss, 6500)
    return () => window.clearTimeout(timer)
  }, [notice, dismiss])

  const Icon = notice.error ? CircleAlert : CircleCheck
  return (
    <div className={`toast${notice.error ? ' error' : ''}`} role={notice.error ? 'alert' : 'status'}>
      <Icon size={19} aria-hidden="true" />
      <span>{notice.text}</span>
      <button type="button" className="icon-button" aria-label="Закрыть уведомление" onClick={dismiss}><X size={16} /></button>
    </div>
  )
}
