const prefix = 'draft:'

// A draft stays in the tab, so that it survives a new login.
export const draftKey = (username: string, roomId: string) => `${prefix}${username}:${roomId}`

export const readDraft = (key: string | undefined) => (key && sessionStorage.getItem(key)) || ''

export function writeDraft(key: string | undefined, text: string) {
  if (!key) return
  if (text) sessionStorage.setItem(key, text)
  else sessionStorage.removeItem(key)
}

export function clearDrafts() {
  // From the end, because removing one moves those behind it.
  for (let index = sessionStorage.length - 1; index >= 0; index--) {
    const key = sessionStorage.key(index)
    if (key?.startsWith(prefix)) sessionStorage.removeItem(key)
  }
}
