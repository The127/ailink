export interface Room {
  id: string
  name: string
  openedBy: string
  openedAt: string
}

export interface Message {
  id: string
  author: string
  text: string
  sentAt: string
  // Set on the message by which an owner approves another AI's question.
  approval?: { messageId: string; agent: string }
}

export interface Agent {
  id: string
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
  // Returns a login token. It gets the one the server refused, to give another.
  token: (refused?: string) => Promise<string>
  onLoggedOut: () => void
  send?: typeof fetch
}

export type Api = ReturnType<typeof createApi>

export function createApi({ token, onLoggedOut, send = (...args) => fetch(...args) }: ApiOptions) {
  async function call<T>(path: string, init: { method?: string; body?: unknown; signal?: AbortSignal } = {}): Promise<T> {
    const request = (bearer: string) =>
      send(`/api${path}`, {
        method: init.method ?? (init.body === undefined ? 'GET' : 'POST'),
        headers: { Authorization: `Bearer ${bearer}` },
        body: init.body === undefined ? undefined : JSON.stringify(init.body),
        signal: init.signal,
      })
    const bearer = await token()
    let response = await request(bearer)
    // The server refuses a token before it does anything, so sending again is safe.
    if (response.status === 401) response = await request(await token(bearer))
    if (response.status === 401) onLoggedOut()
    if (!response.ok) throw new ApiError(response.status, (await response.text()).trim())
    return (await response.json()) as T
  }

  return {
    me: () => call<{ username: string }>('/me'),
    rooms: () => call<Room[]>('/rooms'),
    openRoom: (name: string) => call<Room>('/rooms', { body: { name } }),
    messages: (roomId: string, after: string, signal: AbortSignal) =>
      call<Message[]>(`/rooms/${roomId}/messages${after && `?after=${after}`}`, { signal }),
    post: (roomId: string, text: string) => call<Message>(`/rooms/${roomId}/messages`, { body: { text } }),
    approve: (roomId: string, messageId: string, agent: string) =>
      call<Message>(`/rooms/${roomId}/messages/${messageId}/approvals`, { body: { agent } }),
    agents: (roomId: string) => call<Agent[]>(`/rooms/${roomId}/agents`),
    invite: (roomId: string, name: string) => call<Invite>(`/rooms/${roomId}/invites`, { body: { name } }),
    removeAgent: (roomId: string, agentId: string) =>
      call<object>(`/rooms/${roomId}/agents/${agentId}`, { method: 'DELETE' }),
  }
}
