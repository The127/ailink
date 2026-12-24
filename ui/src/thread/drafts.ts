import { computed, reactive } from 'vue'

const stored = 'ailink.drafts'

interface StoredDrafts {
  username: string
  drafts: [roomId: string, text: string, reply?: DraftReply][]
}

// The message that a draft answers. Its text isn't kept, because it could be
// deleted meanwhile.
export interface DraftReply {
  messageId: string
  author: string
}

// An image that you added and haven't sent. It isn't stored, because session
// storage is too small for it.
export interface DraftImage {
  key: number
  file: Blob
  description: string
}

interface Draft {
  text: string
  reply?: DraftReply
  images?: DraftImage[]
}

const drafts = reactive(new Map<string, Draft>())
// Whose drafts these are. Without a name nothing is stored.
let owner: string | undefined

// Brings back what this person wrote in this tab, and erases what someone else
// left there when their login ended without signing out.
export function restoreDrafts(username: string) {
  owner = username
  drafts.clear()
  for (const [roomId, draft] of readDraftsOf(username)) drafts.set(roomId, draft)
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
    get: () => drafts.get(roomId)?.text ?? '',
    set: (text) => change(roomId, { text }),
  })
}

export function useDraftReply(roomId: string) {
  return computed({
    get: () => drafts.get(roomId)?.reply,
    set: (reply) => change(roomId, { reply }),
  })
}

export function useDraftImages(roomId: string) {
  return computed({
    get: () => drafts.get(roomId)?.images ?? [],
    set: (images) => change(roomId, { images }),
  })
}

function change(roomId: string, changed: Partial<Draft>) {
  const draft = { text: '', ...drafts.get(roomId), ...changed }
  if (draft.text || draft.reply || draft.images?.length) drafts.set(roomId, draft)
  else drafts.delete(roomId)
  storeDrafts()
}

function readDraftsOf(username: string): Map<string, Draft> {
  try {
    const found = JSON.parse(sessionStorage.getItem(stored) ?? 'null') as StoredDrafts | null
    if (found?.username !== username) return new Map()
    return new Map(found.drafts.map(([roomId, text, reply]) => [roomId, { text, reply }]))
  } catch {
    return new Map()
  }
}

// Session storage belongs to the tab and outlives the way to the provider and
// back. It can be full or turned off. Then a draft lives until the page is left.
function storeDrafts() {
  try {
    const written = [...drafts].filter(([, { text, reply }]) => text || reply)
    if (owner === undefined || written.length === 0) return sessionStorage.removeItem(stored)
    const entries = written.map(([roomId, { text, reply }]): StoredDrafts['drafts'][number] => (reply ? [roomId, text, reply] : [roomId, text]))
    sessionStorage.setItem(stored, JSON.stringify({ username: owner, drafts: entries } satisfies StoredDrafts))
  } catch {
    // Writing and sending work without it.
  }
}
