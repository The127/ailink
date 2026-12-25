import {
  answerPermissionRequest,
  answerQuestion,
  approveQuestion,
  checkUsername,
  clearRoomOwnAgentsTalk,
  clearRoomSettings,
  closeRoom,
  deleteMessage,
  deleteOwnImage,
  deletePrivateMessage,
  exportRoom,
  getConfig,
  getMe,
  getRoomSettings,
  getSettings,
  getVersion,
  handOverRoom,
  inviteAgent,
  invitePerson,
  listAgents,
  ignoreQuestion,
  listMembers,
  listMentions,
  listOpenQuestions,
  listOwnImages,
  listPermissionRequests,
  listPrivateNews,
  listRooms,
  markPrivateRead,
  markRoomRead,
  openRoom,
  postMessage,
  postPrivateMessage,
  readHistory,
  readImage,
  readMessages,
  readOwnImage,
  readPrivateHistory,
  readPrivateMessages,
  removeAgent,
  removeMember,
  renameRoom,
  reopenRoom,
  saveAutoModeWarning,
  saveOwnAgentsTalk,
  saveOwnAgentsTalkLimit,
  saveRoomOwnAgentsTalk,
  saveRoomSettings,
  saveSettings,
  searchMessages,
  suggestPeople,
  takeOverRoom,
  waitForChanges,
  type ErrorModel,
  type NewImage,
  type SaveSettings,
} from './generated'
import { createClient } from './generated/client'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    reason: string,
  ) {
    super(reason)
  }
}

// A proxy in front of the server answers with text or a page of its own.
function reasonIn(sent: string): string {
  try {
    const { detail, errors } = JSON.parse(sent) as ErrorModel
    const mistakes = (errors ?? []).map(({ message }) => message).join(', ')
    return mistakes || detail || sent.trim()
  } catch {
    return sent.trim()
  }
}

export interface ApiOptions {
  token: () => string
  onLoggedOut: () => void
  send?: typeof fetch
}

export type Api = ReturnType<typeof createApi>

function connect({ token, onLoggedOut, send }: Partial<ApiOptions>) {
  const client = createClient({
    auth: token,
    fetch: send,
    // Otherwise the client hands a web page from a proxy to the caller as if it were the answer.
    parseAs: 'json',
    // The generated types already say that every call throws, but a new client doesn't by itself.
    throwOnError: true,
  })
  // The client itself would throw the server's text as a plain string.
  client.interceptors.response.use(async (response) => {
    if (response.status === 401) onLoggedOut?.()
    if (!response.ok) throw new ApiError(response.status, reasonIn(await response.text()))
    return response
  })
  return client
}

// Tells where to log in, so it works before there is a token.
export function readConfig(send?: typeof fetch) {
  return getConfig({ client: connect({ send }) })
}

export function createApi(options: ApiOptions) {
  const client = connect(options)

  return {
    me: () => getMe({ client }),
    version: () => getVersion({ client }),
    changes: (mark: string | undefined, signal: AbortSignal) => waitForChanges({ client, query: { mark }, signal }),
    rooms: () => listRooms({ client }),
    openRoom: (name: string) => openRoom({ client, body: { name } }),
    renameRoom: (roomId: string, name: string, seenName: string) => renameRoom({ client, path: { room: roomId }, body: { name, seenName } }),
    closeRoom: (roomId: string) => closeRoom({ client, path: { room: roomId } }),
    reopenRoom: (roomId: string) => reopenRoom({ client, path: { room: roomId } }),
    // If the server fails in the middle, this fails too instead of giving a part of the file.
    exportRoom: (roomId: string): Promise<Blob> => exportRoom({ client, path: { room: roomId }, parseAs: 'blob' }),
    members: (roomId: string) => listMembers({ client, path: { room: roomId } }),
    checkUsername: (username: string) => checkUsername({ client, query: { username } }),
    suggestPeople: (roomId: string) => suggestPeople({ client, path: { room: roomId } }),
    invitePerson: (roomId: string, username: string) => invitePerson({ client, path: { room: roomId }, body: { username } }),
    removeMember: (roomId: string, memberId: string) => removeMember({ client, path: { room: roomId, member: memberId } }),
    handOverRoom: (roomId: string, memberId: string) => handOverRoom({ client, path: { room: roomId }, body: { memberId } }),
    takeOverRoom: (roomId: string) => takeOverRoom({ client, path: { room: roomId } }),
    history: (roomId: string, before: string, signal: AbortSignal) =>
      readHistory({ client, path: { room: roomId }, query: { before: before || undefined }, signal }),
    messages: (roomId: string, after: string, signal: AbortSignal) =>
      readMessages({ client, path: { room: roomId }, query: { after: after || undefined }, signal }),
    post: (roomId: string, text: string, replyTo?: string, images: NewImage[] = []) =>
      postMessage({ client, path: { room: roomId }, body: { text, replyTo, images: images.length ? images : undefined } }),
    // An <img> can't send the login token, so the page loads the image itself.
    image: (roomId: string, messageId: string, imageId: string, signal: AbortSignal): Promise<Blob> =>
      readImage({ client, path: { room: roomId, message: messageId, image: imageId }, signal, parseAs: 'blob' }),
    deleteMessage: (roomId: string, messageId: string) => deleteMessage({ client, path: { room: roomId, message: messageId } }),
    // These find an image of mine also in a room that I left, so they don't name the room.
    ownImages: () => listOwnImages({ client }),
    ownImage: (imageId: string, signal: AbortSignal): Promise<Blob> => readOwnImage({ client, path: { image: imageId }, signal, parseAs: 'blob' }),
    deleteOwnImage: (imageId: string) => deleteOwnImage({ client, path: { image: imageId } }),
    markRead: (roomId: string, messageId: string) => markRoomRead({ client, path: { room: roomId, message: messageId } }),
    approve: (roomId: string, messageId: string, agent: string) =>
      approveQuestion({ client, path: { room: roomId, message: messageId }, body: { agent } }),
    choose: (roomId: string, messageId: string, choice: string) =>
      answerQuestion({ client, path: { room: roomId, message: messageId }, body: { choice } }),
    ignore: (roomId: string, messageId: string, agent: string) =>
      ignoreQuestion({ client, path: { room: roomId, message: messageId }, body: { agent } }),
    searchMessages: (text: string, signal: AbortSignal) => searchMessages({ client, body: { text }, signal }),
    mentions: (after: string | undefined, signal: AbortSignal) => listMentions({ client, query: { after }, signal }),
    privateNews: (signal: AbortSignal) => listPrivateNews({ client, signal }),
    questions: () => listOpenQuestions({ client }),
    permissionRequests: () => listPermissionRequests({ client }),
    answerPermission: (requestId: string, verdict: 'allow' | 'deny') =>
      answerPermissionRequest({ client, path: { request: requestId }, body: { verdict } }),
    agents: (roomId: string) => listAgents({ client, path: { room: roomId } }),
    invite: (roomId: string, name: string, importSummary: boolean) =>
      inviteAgent({ client, path: { room: roomId }, body: { name, importSummary } }),
    removeAgent: (roomId: string, agentId: string) => removeAgent({ client, path: { room: roomId, agent: agentId } }),
    privateHistory: (roomId: string, agentId: string, before: string, signal: AbortSignal) =>
      readPrivateHistory({ client, path: { room: roomId, agent: agentId }, query: { before: before || undefined }, signal }),
    privateMessages: (roomId: string, agentId: string, after: string, signal: AbortSignal) =>
      readPrivateMessages({ client, path: { room: roomId, agent: agentId }, query: { after: after || undefined }, signal }),
    postPrivately: (roomId: string, agentId: string, text: string) =>
      postPrivateMessage({ client, path: { room: roomId, agent: agentId }, body: { text } }),
    deletePrivateMessage: (roomId: string, agentId: string, messageId: string) =>
      deletePrivateMessage({ client, path: { room: roomId, agent: agentId, message: messageId } }),
    markPrivateRead: (roomId: string, agentId: string, messageId: string) =>
      markPrivateRead({ client, path: { room: roomId, agent: agentId, message: messageId } }),
    settings: () => getSettings({ client }),
    saveSettings: (settings: SaveSettings) => saveSettings({ client, body: settings }),
    saveAutoModeWarning: (hidden: boolean) => saveAutoModeWarning({ client, body: { hidden } }),
    saveOwnAgentsTalk: (allowed: boolean) => saveOwnAgentsTalk({ client, body: { allowed } }),
    saveOwnAgentsTalkLimit: (limit: number) => saveOwnAgentsTalkLimit({ client, body: { limit } }),
    roomSettings: (roomId: string) => getRoomSettings({ client, path: { room: roomId } }),
    saveRoomSettings: (roomId: string, settings: SaveSettings) => saveRoomSettings({ client, path: { room: roomId }, body: settings }),
    clearRoomSettings: (roomId: string) => clearRoomSettings({ client, path: { room: roomId } }),
    saveRoomOwnAgentsTalk: (roomId: string, allowed: boolean) =>
      saveRoomOwnAgentsTalk({ client, path: { room: roomId }, body: { allowed } }),
    clearRoomOwnAgentsTalk: (roomId: string) => clearRoomOwnAgentsTalk({ client, path: { room: roomId } }),
  }
}
