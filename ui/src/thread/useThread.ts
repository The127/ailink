import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'
import type { Api, Message } from '../api'

const retryAfter = 2000

// What is known about the messages before the ones that are loaded.
export type OlderMessages = 'unknown' | 'some' | 'loading' | 'failed' | 'none'

// useThread loads the newest part of a room, and then keeps reading it for as
// long as it is shown. It isn't a query, because each request waits for news and
// adds to what is there.
export function useThread(api: Pick<Api, 'history' | 'messages'>, roomId: Ref<string>) {
  // What was said before the room was opened. It grows at its start.
  const history = ref<Message[]>([])
  // What has been said since. It grows at its end.
  const news = ref<Message[]>([])
  const older = ref<OlderMessages>('unknown')
  const lost = ref(false)
  // The oldest message of others that I hadn't read when the room was opened. It
  // may not be loaded yet.
  const firstUnreadId = ref<string>()
  const newestId = computed(() => (news.value.at(-1) ?? history.value.at(-1))?.id ?? '')
  let reading = new AbortController()

  // A part of the history that was asked for before a deletion can arrive after
  // it, so every part is checked again for each one. A choice goes with its question.
  function forgetDeleted() {
    const loaded = [...history.value, ...news.value]
    const deletedIds = new Set(loaded.flatMap((message) => (message.deleted ? message.id : (message.deletes ?? []))))
    for (const { id, answer } of loaded) if (answer && deletedIds.has(answer.messageId)) deletedIds.add(id)
    const withoutText = (message: Message): Message =>
      deletedIds.has(message.id) && !message.deleted
        ? { id: message.id, author: message.author, sentAt: message.sentAt, text: '', deleted: true }
        : message
    const withoutQuote = (message: Message): Message => {
      const reply = message.replyTo
      return reply && deletedIds.has(reply.messageId) && !reply.deleted
        ? { ...message, replyTo: { messageId: reply.messageId, author: reply.author, deleted: true } }
        : message
    }
    history.value = history.value.map(withoutText).map(withoutQuote)
    news.value = news.value.map(withoutText).map(withoutQuote)
  }

  async function addHistory(room: string, signal: AbortSignal) {
    const opening = older.value === 'unknown'
    const { messages, hasOlder, firstUnreadId: unreadId } = await api.history(room, history.value[0]?.id ?? '', signal)
    if (signal.aborted) return
    history.value = [...messages, ...history.value]
    forgetDeleted()
    if (opening) firstUnreadId.value = unreadId
    older.value = hasOlder ? 'some' : 'none'
  }

  async function addNews(room: string, signal: AbortSignal) {
    const messages = await api.messages(room, newestId.value, signal)
    if (signal.aborted || messages.length === 0) return
    news.value = [...news.value, ...messages]
    forgetDeleted()
  }

  async function read(room: string, signal: AbortSignal) {
    while (!signal.aborted) {
      try {
        await (older.value === 'unknown' ? addHistory : addNews)(room, signal)
        if (signal.aborted) return
        lost.value = false
      } catch {
        if (signal.aborted) return
        lost.value = true
        await new Promise((resolve) => setTimeout(resolve, retryAfter))
      }
    }
  }

  async function loadOlder() {
    if (older.value !== 'some' && older.value !== 'failed') return
    const { signal } = reading
    older.value = 'loading'
    try {
      await addHistory(roomId.value, signal)
    } catch {
      if (!signal.aborted) older.value = 'failed'
    }
  }

  watch(
    roomId,
    (room) => {
      reading.abort()
      reading = new AbortController()
      history.value = []
      news.value = []
      older.value = 'unknown'
      lost.value = false
      firstUnreadId.value = undefined
      void read(room, reading.signal)
    },
    { immediate: true },
  )
  onScopeDispose(() => reading.abort())

  return { history, news, newestId, older, lost, firstUnreadId, loadOlder }
}
