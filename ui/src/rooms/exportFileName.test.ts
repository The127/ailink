import { describe, expect, it } from 'vitest'
import { exportFileName } from './exportFileName'

describe('the name of an exported file', () => {
  it.each([
    ['login returns 500', 'login returns 500.md'],
    ['Überweisung schlägt fehl 🙈', 'Überweisung schlägt fehl 🙈.md'],
    ['GET /api/me: "500"?', 'GET -api-me- -500.md'],
    ['../../etc/passwd', 'etc-passwd.md'],
    ['.bashrc', 'bashrc.md'],
    ['v1.2. ', 'v1.2.md'],
    ['two\nlines\u2028here', 'two-lines-here.md'],
    ['a\u202Egnp.exe', 'a-gnp.exe.md'],
    ['con', 'con-room.md'],
    ['NUL.txt', 'NUL-room.txt.md'],
    ['console', 'console.md'],
    ['???', 'room.md'],
  ])('is safe for the room "%s"', (roomName, fileName) => {
    expect(exportFileName(roomName)).toBe(fileName)
  })

  it('is short enough for a file system, and cuts no character in half', () => {
    const name = exportFileName('🙈'.repeat(120))

    expect(name).toBe(`${'🙈'.repeat(50)}.md`)
  })
})
