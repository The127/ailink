import { vi } from 'vitest'
import type { Api, ChangedList } from '../api'

const allLists: ChangedList[] = ['rooms', 'members', 'agents', 'questions', 'permission-requests', 'mentions', 'private-news']

// Stands in for the server in a test: a request waits until tell names a list that
// changed after its mark.
export function fakeChanges() {
  const told: ChangedList[][] = []
  let wake = () => {}
  let next = new Promise<void>((resolve) => (wake = resolve))

  const changes = vi.fn<Api['changes']>(async (mark, signal) => {
    if (mark === undefined) return { mark: String(told.length), lists: allLists }
    while (told.length === Number(mark)) {
      await Promise.race([next, new Promise((_, reject) => signal.addEventListener('abort', () => reject(new Error('aborted'))))])
    }
    return { mark: String(told.length), lists: [...new Set(told.slice(Number(mark)).flat())] }
  })

  function tell(...lists: ChangedList[]) {
    told.push(lists)
    wake()
    next = new Promise((resolve) => (wake = resolve))
  }

  return { changes, tell }
}
