import { onScopeDispose } from 'vue'

export const findShortcut = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘K' : 'Ctrl+K'

// useFindShortcut calls find on Cmd+K or Ctrl+K, unless a dialog is open already.
export function useFindShortcut(find: () => void) {
  function onKeydown(event: KeyboardEvent) {
    if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey) || event.shiftKey || event.altKey) return
    // Some browsers use it for their search bar.
    event.preventDefault()
    if (!document.querySelector('dialog[open]')) find()
  }
  window.addEventListener('keydown', onKeydown)
  onScopeDispose(() => window.removeEventListener('keydown', onKeydown))
}
