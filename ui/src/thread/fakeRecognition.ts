// Stands in for the browser's speech recognition in tests. No test environment has
// one.
interface Result {
  isFinal: boolean
  0: { transcript: string }
}

export class FakeRecognition {
  static instances: FakeRecognition[] = []
  lang = ''
  continuous = false
  interimResults = false
  onresult: ((event: { resultIndex: number, results: { length: number, [index: number]: Result } }) => void) | null = null
  onerror: ((event: { error: string }) => void) | null = null
  onend: (() => void) | null = null
  starts = 0
  stops = 0
  aborts = 0

  constructor() {
    FakeRecognition.instances.push(this)
  }

  start() {
    this.starts++
  }

  stop() {
    this.stops++
  }

  abort() {
    this.aborts++
  }

  say(transcript: string, isFinal = true) {
    this.onresult?.({ resultIndex: 0, results: { length: 1, 0: { isFinal, 0: { transcript } } } })
  }

  fail(error: string) {
    this.onerror?.({ error })
  }

  end() {
    this.onend?.()
  }

  // The sessions that were started. Others only were asked what they can do.
  static get sessions() {
    return FakeRecognition.instances.filter((instance) => instance.starts)
  }

  static get session() {
    return FakeRecognition.sessions.at(-1)!
  }
}

// A browser that can keep the speech on this device, if it has the language.
export function onDevice(available: () => Promise<string>) {
  return class extends FakeRecognition {
    static available = available
    processLocally = false
  }
}

export function installSpeech(recognition: typeof FakeRecognition = FakeRecognition) {
  FakeRecognition.instances = []
  Object.defineProperty(window, 'SpeechRecognition', { configurable: true, value: recognition })
}

export function removeSpeech() {
  delete (window as unknown as Record<string, unknown>).SpeechRecognition
  delete (window as unknown as Record<string, unknown>).webkitSpeechRecognition
  localStorage.clear()
}

// As after someone agreed that the speech may go to the browser's server.
export const agreedBefore = (username: string, way = 'server') => localStorage.setItem(`ailink.dictation.${username}`, way)
