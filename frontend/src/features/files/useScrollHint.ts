import { useCallback, useEffect, useRef, useState } from 'react'

export function useScrollHint<T extends HTMLElement>(itemCount: number) {
  const viewport = useRef<T>(null)
  const [hint, setHint] = useState<'more' | 'end' | null>(null)
  const [wide, setWide] = useState(false)

  const update = useCallback(() => {
    const element = viewport.current
    if (!element) return
    const distance = element.scrollHeight - element.clientHeight
    setHint(distance <= 2 ? null : element.scrollTop < distance - 2 ? 'more' : 'end')
    setWide(element.scrollWidth > element.clientWidth + 2)
  }, [])

  useEffect(() => {
    const list = viewport.current
    if (!list) return
    update()
    const observer = new ResizeObserver(update)
    observer.observe(list)
    if (list.firstElementChild) observer.observe(list.firstElementChild)
    return () => observer.disconnect()
  }, [itemCount, update])

  return { viewport, hint, wide, update }
}
