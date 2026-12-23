import { computed, reactive } from 'vue'

const stored = 'ailink.drafts'

interface StoredDrafts {
  username: string
  drafts: [roomId: string, text: string][]
}

const drafts = reactive(new Map<string, string>())
// Whose drafts these are. Without a name nothing is stored.
let owner: string | undefined

// Brings back what this person wrote in this tab, and erases what someone else
// left there when their login ended without signing out.
export function restoreDrafts(username: string) {
  owner = username
  drafts.clear()
  for (const [roomId, text] of readDraftsOf(username)) drafts.set(roomId, text)
  storeDrafts()
}

// Leaving for the provider takes a moment, and what you type until then isn't
// stored anymore.
export function forgetDrafts() {
  owner = undefined
  drafts.clear()
  storeDrafts()
}

export function useDraft(roomId: string) {
  return computed({
    get: () => drafts.get(roomId) ?? '',
    set: (text) => {
      if (text) drafts.set(roomId, text)
      else drafts.delete(roomId)
      storeDrafts()
    },
  })
}

function readDraftsOf(username: string): Map<string, string> {
  try {
    const found = JSON.parse(sessionStorage.getItem(stored) ?? 'null') as StoredDrafts | null
    return new Map(found?.username === username ? found.drafts : [])
  } catch {
    return new Map()
  }
}

// Session storage belongs to the tab and outlives the way to the provider and
// back. It can be full or turned off. Then a draft lives until the page is left.
function storeDrafts() {
  try {
    if (owner === undefined || drafts.size === 0) return sessionStorage.removeItem(stored)
    sessionStorage.setItem(stored, JSON.stringify({ username: owner, drafts: [...drafts] } satisfies StoredDrafts))
  } catch {
    // Writing and sending work without it.
  }
}
