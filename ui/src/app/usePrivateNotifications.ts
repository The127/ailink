import { agentFullName, useApi } from '../api'
import { notifyOnce } from './notifications'
import type { Changes } from './useChanges'
import { useNotificationRounds } from './useNotificationRounds'

// Notifies you when one of your AIs writes to you in private, in every room but the
// one you look at. What was there before the first round isn't new.
export function usePrivateNotifications(changes: Changes, me: string, openChat: (roomId: string, agent: string) => void) {
  const api = useApi()

  useNotificationRounds(changes, 'private-news', () => {
    let knownIds: Set<string> | undefined
    return async (signal) => {
      const news = await api.privateNews(signal)
      if (signal.aborted) return
      const isFirst = !knownIds
      knownIds ??= new Set()
      for (const { messageId, roomId, roomName, agent } of news) {
        if (knownIds.has(messageId)) continue
        knownIds.add(messageId)
        if (isFirst) continue
        const title = `${agentFullName({ owner: me, name: agent })} wrote to you in private`
        await notifyOnce({ id: messageId, roomId, title, body: `In ${roomName}`, open: () => openChat(roomId, agent) })
      }
    }
  })
}
