import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApi } from './client'

const reply = (status: number, body: string) => Promise.resolve(new Response(body, { status }))

describe('api', () => {
  it('sends the login token', async () => {
    const send = vi.fn<typeof fetch>(() => reply(200, '[]'))

    await createApi({ token: () => Promise.resolve('abc'), onLoggedOut: () => {}, send }).rooms()

    expect(send.mock.calls[0][1]?.headers).toMatchObject({ Authorization: 'Bearer abc' })
  })

  it('asks for a new login when the token is refused', async () => {
    const onLoggedOut = vi.fn()

    const rooms = createApi({ token: () => Promise.resolve('old'), onLoggedOut, send: () => reply(401, 'log in first') }).rooms()

    await expect(rooms).rejects.toThrow(ApiError)
    expect(onLoggedOut).toHaveBeenCalled()
  })

  it('sends a refused request again with a renewed token', async () => {
    const onLoggedOut = vi.fn()
    const send = vi.fn<typeof fetch>((_, init) =>
      JSON.stringify(init?.headers).includes('new') ? reply(200, '{"id":"m1"}') : reply(401, 'log in first'),
    )
    const token = (refused?: string) => Promise.resolve(refused ? 'new' : 'old')

    const posted = await createApi({ token, onLoggedOut, send }).post('r1', 'hello')

    expect(posted).toEqual({ id: 'm1' })
    expect(send.mock.calls[1][1]?.body).toBe('{"text":"hello"}')
    expect(onLoggedOut).not.toHaveBeenCalled()
  })

  it("passes the server's reason on", async () => {
    const api = createApi({ token: () => Promise.resolve('a'), onLoggedOut: () => {}, send: () => reply(400, 'write something\n') })

    await expect(api.post('r1', ' ')).rejects.toThrow('write something')
  })
})
