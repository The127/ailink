import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApi, readConfig } from './client'

const reply = (status: number, body: string) =>
  Promise.resolve(new Response(body, { status, headers: { 'Content-Type': status === 200 ? 'application/json' : 'text/plain' } }))

function fakeServer(status: number, body: string) {
  const send = vi.fn<typeof fetch>(() => reply(status, body))
  return { send, request: (index = 0) => send.mock.calls[index][0] as Request }
}

describe('api', () => {
  it('sends the login token', async () => {
    const { send, request } = fakeServer(200, '[]')

    await createApi({ token: () => 'abc', onLoggedOut: () => {}, send }).rooms()

    expect(request().headers.get('Authorization')).toBe('Bearer abc')
  })

  it('reads the token again for each request, because it is renewed', async () => {
    const { send, request } = fakeServer(200, '[]')
    let token = 'first'
    const api = createApi({ token: () => token, onLoggedOut: () => {}, send })

    await api.rooms()
    token = 'renewed'
    await api.rooms()

    expect(request(1).headers.get('Authorization')).toBe('Bearer renewed')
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

  it.each([
    ['nothing', ''],
    ['text that is also JSON', '502'],
  ])('fails with the status and the text when the answer is %s', async (_, body) => {
    const api = createApi({ token: () => 'a', onLoggedOut: () => {}, send: () => reply(502, body) })

    const failure = await api.rooms().catch((error: unknown) => error)

    expect(failure).toBeInstanceOf(ApiError)
    expect(failure).toMatchObject({ status: 502, message: body })
  })

  it('refuses a page that something in between answers with', async () => {
    const send = () => Promise.resolve(new Response('<html>', { headers: { 'Content-Type': 'text/html' } }))

    await expect(createApi({ token: () => 'a', onLoggedOut: () => {}, send }).rooms()).rejects.toThrow(SyntaxError)
  })

  it('sends what is written to the room', async () => {
    const { send, request } = fakeServer(200, '{}')

    await createApi({ token: () => 'a', onLoggedOut: () => {}, send }).post('r1', 'hello')

    expect(request().method).toBe('POST')
    expect(new URL(request().url).pathname).toBe('/api/rooms/r1/messages')
    expect(await request().json()).toEqual({ text: 'hello' })
  })

  it('loads an image with the login token, and keeps the token out of the address', async () => {
    const send = vi.fn<typeof fetch>(() => Promise.resolve(new Response('pixels', { headers: { 'Content-Type': 'image/png' } })))

    const image = await createApi({ token: () => 'abc', onLoggedOut: () => {}, send }).image('r1', 'm1', 'i1', new AbortController().signal)

    const request = send.mock.calls[0][0] as Request
    expect(image.type).toBe('image/png')
    expect(await image.text()).toBe('pixels')
    expect(request.headers.get('Authorization')).toBe('Bearer abc')
    expect(new URL(request.url).pathname).toBe('/api/rooms/r1/messages/m1/images/i1')
    expect(request.url).not.toContain('abc')
  })

  it('exports a room with the login token', async () => {
    const send = vi.fn<typeof fetch>(() => Promise.resolve(new Response('# login', { headers: { 'Content-Type': 'text/markdown; charset=utf-8' } })))

    const file = await createApi({ token: () => 'abc', onLoggedOut: () => {}, send }).exportRoom('r1')

    const request = send.mock.calls[0][0] as Request
    expect(await file.text()).toBe('# login')
    expect(request.headers.get('Authorization')).toBe('Bearer abc')
    expect(new URL(request.url).pathname).toBe('/api/rooms/r1/export')
  })

  it('gives no part of a room when the export breaks off', async () => {
    const send = () => {
      const body = new ReadableStream({
        start(answer) {
          answer.enqueue(new TextEncoder().encode('# login'))
          answer.error(new TypeError('network error'))
        },
      })
      return Promise.resolve(new Response(body, { headers: { 'Content-Type': 'text/markdown; charset=utf-8' } }))
    }

    await expect(createApi({ token: () => 'a', onLoggedOut: () => {}, send }).exportRoom('r1')).rejects.toThrow('network error')
  })

  it.each([
    ['', ''],
    ['m1', '?after=m1'],
  ])('asks for the messages after "%s"', async (after, query) => {
    const { send, request } = fakeServer(200, '[]')

    await createApi({ token: () => 'a', onLoggedOut: () => {}, send }).messages('r1', after, new AbortController().signal)

    expect(new URL(request().url).search).toBe(query)
  })

  it.each([
    ['', ''],
    ['m1', '?before=m1'],
  ])('asks for the messages before "%s"', async (before, query) => {
    const { send, request } = fakeServer(200, '{"messages":[],"hasOlder":false}')

    await createApi({ token: () => 'a', onLoggedOut: () => {}, send }).history('r1', before, new AbortController().signal)

    expect(new URL(request().url).pathname).toBe('/api/rooms/r1/history')
    expect(new URL(request().url).search).toBe(query)
  })

  it('stops waiting for messages when it is told to', async () => {
    const send = vi.fn<typeof fetch>(
      (request) =>
        new Promise((_, reject) => {
          const { signal } = request as Request
          signal.addEventListener('abort', () => reject(signal.reason as Error))
        }),
    )
    const reading = new AbortController()
    const messages = createApi({ token: () => 'a', onLoggedOut: () => {}, send }).messages('r1', '', reading.signal)
    await vi.waitFor(() => expect(send).toHaveBeenCalled())

    reading.abort()

    await expect(messages).rejects.toMatchObject({ name: 'AbortError' })
  })
})

describe('readConfig', () => {
  it('needs no login', async () => {
    const config = { clientId: 'ailink', issuer: 'https://auth.example.com', scopes: 'openid' }
    const { send, request } = fakeServer(200, JSON.stringify(config))

    const answer = await readConfig(send)

    expect(answer).toEqual(config)
    expect(request().headers.has('Authorization')).toBe(false)
  })

  it("passes the server's reason on", async () => {
    const { send } = fakeServer(500, 'something went wrong\n')

    await expect(readConfig(send)).rejects.toThrow('something went wrong')
  })

  it('says what is wrong with a request in the words of the server', async () => {
    const problem = { title: 'Unprocessable Entity', status: 422, detail: 'validation failed', errors: [{ message: 'too long', location: 'body.name' }] }
    const api = createApi({ token: () => '', onLoggedOut: () => {}, send: () => reply(422, JSON.stringify(problem)) })

    await expect(api.openRoom('x')).rejects.toMatchObject({ status: 422, message: 'too long' })
  })

  it('takes the detail when the server names no mistakes', async () => {
    const api = createApi({ token: () => '', onLoggedOut: () => {}, send: () => reply(404, JSON.stringify({ detail: 'there is no such room' })) })

    await expect(api.closeRoom('x')).rejects.toMatchObject({ status: 404, message: 'there is no such room' })
  })
})
