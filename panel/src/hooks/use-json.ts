import { useEffect, useState } from "react"

type State<T> = { data: T | null; error: string | null }

export function useLoad<T>(load: (() => Promise<T>) | null, key: string) {
  const [state, setState] = useState<State<T> & { key: string }>({
    data: null,
    error: null,
    key,
  })

  useEffect(() => {
    if (!load) return
    let active = true
    load()
      .then((data) => active && setState({ data, error: null, key }))
      .catch(
        (reason: Error) =>
          active && setState({ data: null, error: reason.message, key })
      )
    return () => {
      active = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])

  return state.key === key ? state : { data: null, error: null }
}
