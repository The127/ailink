import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApi } from './client'

const reply = (status: number, body: string) => Promise.resolve(new Response(body, { status }))

describe('api', () => {
  it('sends the login token', async () => {
    const send = vi.fn<typeof fetch>(() => reply(200, '[]'))

    await createApi({ token: () => 'abc', onLoggedOut: () => {}, send }).rooms()

    expect(send.mock.calls[0][1]?.headers).toMatchObject({ Authorization: 'Bearer abc' })
  })

  it('asks for a new login when the token is refused', async () => {
    const onLoggedOut = vi.fn()

    const rooms = createApi({ token: () => 'old', onLoggedOut, send: () => reply(401, 'log in first') }).rooms()

    await expect(rooms).rejects.toThrow(ApiError)
    expect(onLoggedOut).toHaveBeenCalled()
  })

  it("passes the server's reason on", async () => {
    const api = createApi({ token: () => 'a', onLoggedOut: () => {}, send: () => reply(400, 'write something\n') })

    await expect(api.post('r1', ' ')).rejects.toThrow('write something')
  })
})
