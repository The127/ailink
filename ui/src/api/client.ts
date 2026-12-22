export interface Room {
  id: number
  name: string
  openedBy: string
  openedAt: string
}

export interface Message {
  id: number
  author: string
  text: string
  sentAt: string
  // Set on the message by which an owner approves another AI's question.
  approval?: { messageId: number; agent: string }
}

export interface Agent {
  id: number
  owner: string
  name: string
  connected: boolean
}

export interface Invite {
  code: string
  expiresAt: string
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    reason: string,
  ) {
    super(reason)
  }
}

export interface ApiOptions {
  token: () => string
  onLoggedOut: () => void
  send?: typeof fetch
}

export type Api = ReturnType<typeof createApi>

export function createApi({ token, onLoggedOut, send = (...args) => fetch(...args) }: ApiOptions) {
  async function call<T>(path: string, init: { method?: string; body?: unknown; signal?: AbortSignal } = {}): Promise<T> {
    const response = await send(`/api${path}`, {
      method: init.method ?? (init.body === undefined ? 'GET' : 'POST'),
      headers: { Authorization: `Bearer ${token()}` },
      body: init.body === undefined ? undefined : JSON.stringify(init.body),
      signal: init.signal,
    })
    if (response.status === 401) onLoggedOut()
    if (!response.ok) throw new ApiError(response.status, (await response.text()).trim())
    return (await response.json()) as T
  }

  return {
    me: () => call<{ username: string }>('/me'),
    rooms: () => call<Room[]>('/rooms'),
    openRoom: (name: string) => call<Room>('/rooms', { body: { name } }),
    messages: (roomId: number, after: number, signal: AbortSignal) =>
      call<Message[]>(`/rooms/${roomId}/messages?after=${after}`, { signal }),
    post: (roomId: number, text: string) => call<Message>(`/rooms/${roomId}/messages`, { body: { text } }),
    approve: (roomId: number, messageId: number, agent: string) =>
      call<Message>(`/rooms/${roomId}/messages/${messageId}/approvals`, { body: { agent } }),
    agents: (roomId: number) => call<Agent[]>(`/rooms/${roomId}/agents`),
    invite: (roomId: number, name: string) => call<Invite>(`/rooms/${roomId}/invites`, { body: { name } }),
    removeAgent: (roomId: number, agentId: number) =>
      call<object>(`/rooms/${roomId}/agents/${agentId}`, { method: 'DELETE' }),
  }
}
