import { useCallback, useEffect, useRef, useState } from 'react'

export function useScrollHint(itemCount: number) {
  const viewport = useRef<HTMLUListElement>(null)
  const [more, setMore] = useState(false)

  const update = useCallback(() => {
    const list = viewport.current
    setMore(Boolean(list && list.scrollTop + list.clientHeight < list.scrollHeight - 2))
  }, [])

  useEffect(() => {
    const list = viewport.current
    if (!list) return
    update()
    const observer = new ResizeObserver(update)
    observer.observe(list)
    return () => observer.disconnect()
  }, [itemCount, update])

  return { viewport, more, update }
}
