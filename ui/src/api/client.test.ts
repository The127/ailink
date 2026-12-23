import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApi } from './client'

const reply = (status: number, body: string) => Promise.resolve(new Response(body, { status }))

describe('api', () => {
  it('says where to go after logging out', async () => {
    const send = vi.fn<typeof fetch>(() => reply(200, '{"redirect":"https://auth.example.com/logout"}'))

    const redirect = await createApi({ onLoggedOut: () => {}, send }).logout()

    expect(send).toHaveBeenCalledWith('/auth/logout', { method: 'POST' })
    expect(redirect).toBe('https://auth.example.com/logout')
  })

  it('asks for a new login when the session is over', async () => {
    const onLoggedOut = vi.fn()

    const rooms = createApi({ onLoggedOut, send: () => reply(401, 'log in first') }).rooms()

    await expect(rooms).rejects.toThrow(ApiError)
    expect(onLoggedOut).toHaveBeenCalled()
  })

  it("passes the server's reason on", async () => {
    const api = createApi({ onLoggedOut: () => {}, send: () => reply(400, 'write something\n') })

    await expect(api.post('r1', ' ')).rejects.toThrow('write something')
  })
})
