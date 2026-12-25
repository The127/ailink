import { effectScope, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useDictation } from './useDictation'

// Stands in for the browser's speech recognition and remembers its instances.
// It has no processLocally, like the browsers that don't have the option yet.
class FakeRecognition {
  static instances: FakeRecognition[] = []
  continuous = false
  interimResults = false
  onresult: ((event: { resultIndex: number, results: { length: number, [index: number]: { isFinal: boolean, 0: { transcript: string } } } }) => void) | null = null
  onerror: ((event: { error: string }) => void) | null = null
  onend: (() => void) | null = null
  starts = 0
  stops = 0

  constructor() {
    FakeRecognition.instances.push(this)
  }

  start() {
    this.starts++
  }

  stop() {
    this.stops++
    this.onend?.()
  }

  say(transcript: string, isFinal = true) {
    this.onresult?.({ resultIndex: 0, results: { length: 1, 0: { isFinal, 0: { transcript } } } })
  }

  refuse(error = 'not-allowed') {
    this.onerror?.({ error })
  }

  static last() {
    return FakeRecognition.instances.at(-1)!
  }
}

// A browser that can keep the speech on this device.
class FakeOnDeviceRecognition extends FakeRecognition {
  processLocally = false
}

const windowWith = (name: string, value: unknown) => Object.defineProperty(window, name, { configurable: true, value })

// The composable lives in a scope of its own, like the one of a message box.
function dictating(text = '') {
  const draft = ref(text)
  const scope = effectScope()
  const dictation = scope.run(() => useDictation(draft))!
  return { draft, dictation, scope }
}

beforeEach(() => {
  FakeRecognition.instances = []
})

afterEach(() => {
  delete (window as unknown as Record<string, unknown>).SpeechRecognition
  delete (window as unknown as Record<string, unknown>).webkitSpeechRecognition
})

describe('useDictation', () => {
  it("isn't supported when the browser can't turn speech into words", () => {
    // arrange

    // act
    const { dictation } = dictating()

    // assert
    expect(dictation.supported).toBe(false)
    dictation.toggle()
    expect(FakeRecognition.instances).toHaveLength(0)
  })

  it('finds the recognition of a browser that spells it differently', () => {
    // arrange
    windowWith('webkitSpeechRecognition', FakeRecognition)

    // act
    const { dictation } = dictating()

    // assert
    expect(dictation.supported).toBe(true)
  })

  it.each([
    ['with the option', FakeOnDeviceRecognition, true],
    ['without the option', FakeRecognition, undefined],
  ])('asks for on-device speech %s', (_, recognition, expected) => {
    // arrange
    windowWith('SpeechRecognition', recognition)
    const { dictation } = dictating()

    // act
    dictation.toggle()

    // assert
    const instance = FakeRecognition.last() as FakeRecognition & { processLocally?: boolean }
    expect(instance.processLocally).toBe(expected)
  })

  it('puts what you say in the draft', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { draft, dictation } = dictating()
    dictation.toggle()

    // act
    FakeRecognition.last().say('hello there')

    // assert
    expect(draft.value).toBe('hello there')
    expect(dictation.listening.value).toBe(true)
  })

  it('keeps what you wrote and puts your words behind it', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { draft, dictation } = dictating('half a thought ')
    dictation.toggle()

    // act
    FakeRecognition.last().say('more words')

    // assert
    expect(draft.value).toBe('half a thought more words')
  })

  it('ignores words the browser is still guessing', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { draft, dictation } = dictating()
    dictation.toggle()

    // act
    FakeRecognition.last().say('hello', false)

    // assert
    expect(draft.value).toBe('')
  })

  it('stops when you toggle again', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { dictation } = dictating()
    dictation.toggle()

    // act
    dictation.toggle()

    // assert
    expect(dictation.listening.value).toBe(false)
    expect(FakeRecognition.last().stops).toBe(1)
  })

  it('ends by itself after a pause, and can start again', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { dictation } = dictating()
    dictation.toggle()

    // act
    FakeRecognition.last().onend?.()

    // assert
    expect(dictation.listening.value).toBe(false)
    dictation.toggle()
    expect(FakeRecognition.last().starts).toBe(1)
    expect(FakeRecognition.instances).toHaveLength(2)
  })

  it('says so when the microphone is refused', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { dictation } = dictating()
    dictation.toggle()

    // act
    FakeRecognition.last().refuse()

    // assert
    expect(dictation.listening.value).toBe(false)
    expect(dictation.problem.value).toBe('Your browser does not let ailink use the microphone.')
  })

  it("doesn't let an ended session change a newer one", () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { dictation } = dictating()
    dictation.toggle()
    const first = FakeRecognition.last()
    dictation.toggle()
    dictation.toggle()

    // act
    first.onend?.()
    first.refuse()

    // assert
    expect(dictation.listening.value).toBe(true)
    expect(dictation.problem.value).toBeUndefined()
  })

  it('leaves the microphone when the message box goes away', () => {
    // arrange
    windowWith('SpeechRecognition', FakeRecognition)
    const { dictation, scope } = dictating()
    dictation.toggle()

    // act
    scope.stop()

    // assert
    expect(FakeRecognition.last().stops).toBe(1)
    expect(dictation.listening.value).toBe(false)
  })
})
