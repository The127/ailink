import { shallowRef } from 'vue'
import type { highlightCode } from './highlightCode'

// Nothing until it is loaded. All code blocks share it.
export const highlighter = shallowRef<typeof highlightCode>()

let loading: Promise<void> | undefined

export function loadHighlighter(): Promise<void> {
  loading ??= import('./highlightCode').then(
    (loaded) => {
      highlighter.value = loaded.highlightCode
    },
    () => {
      // Code blocks stay plain, and the next one tries again.
      loading = undefined
    },
  )
  return loading
}
