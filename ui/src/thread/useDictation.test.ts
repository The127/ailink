import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope, reactive, ref, shallowRef } from 'vue'
import { agreedBefore, FakeRecognition, installSpeech, onDevice, removeSpeech } from './fakeRecognition'
import { stopDictation, useDictation } from './useDictation'

// The composable lives in a scope of its own, like the one of a message box.
function dictating(text = '', cursor = text.length) {
  const draft = ref(text)
  const textarea = document.body.appendChild(document.createElement('textarea'))
  textarea.value = text
  textarea.setSelectionRange(cursor, cursor)
  const scope = effectScope()
  const dictation = scope.run(() => reactive(useDictation(draft, shallowRef(textarea), 'karo')))!
  return { draft, textarea, dictation, scope }
}

// Starts it for someone who agreed before.
async function listening(text = '', cursor = text.length) {
  agreedBefore('karo')
  const made = dictating(text, cursor)
  made.dictation.toggle()
  await flushPromises()
  return made
}

afterEach(() => {
  removeSpeech()
  document.body.innerHTML = ''
  vi.useRealTimers()
})

describe('useDictation', () => {
  it("isn't supported when the browser can't turn speech into words", () => {
    const { dictation } = dictating()

    expect(dictation.supported).toBe(false)
  })

  it('finds the recognition of a browser that spells it differently', () => {
    Object.defineProperty(window, 'webkitSpeechRecognition', { configurable: true, value: FakeRecognition })

    const { dictation } = dictating()

    expect(dictation.supported).toBe(true)
  })

  it("listens for the browser's language", async () => {
    installSpeech()
    vi.spyOn(navigator, 'language', 'get').mockReturnValue('de-AT')

    await listening()

    expect(FakeRecognition.session.lang).toBe('de-AT')
  })

  describe('before the first use', () => {
    it('asks before it starts the microphone', async () => {
      // arrange
      installSpeech()
      const { dictation } = dictating()

      // act
      dictation.toggle()
      await flushPromises()

      // assert
      expect(dictation.asking).toBe(true)
      expect(dictation.way).toBe('server')
      expect(FakeRecognition.sessions).toHaveLength(0)
    })

    it('starts once you agree, and remembers it', async () => {
      // arrange
      installSpeech()
      const { dictation } = dictating()
      dictation.toggle()
      await flushPromises()

      // act
      dictation.agree()

      // assert
      expect(dictation.listening).toBe(true)
      expect(dictation.asking).toBe(false)
      expect(localStorage.getItem('ailink.dictation.karo')).toBe('server')
    })

    it("starts nothing when you don't agree", async () => {
      // arrange
      installSpeech()
      const { dictation } = dictating()
      dictation.toggle()
      await flushPromises()

      // act
      dictation.cancel()

      // assert
      expect(dictation.asking).toBe(false)
      expect(FakeRecognition.sessions).toHaveLength(0)
      expect(localStorage.getItem('ailink.dictation.karo')).toBeNull()
    })

    it('asks someone else who uses the same browser', async () => {
      // arrange
      installSpeech()
      agreedBefore('sam')
      const { dictation } = dictating()

      // act
      dictation.toggle()
      await flushPromises()

      // assert
      expect(dictation.asking).toBe(true)
    })

    it('asks again when the speech would now leave the device', async () => {
      // arrange
      installSpeech()
      agreedBefore('karo', 'device')
      const { dictation } = dictating()

      // act
      dictation.toggle()
      await flushPromises()

      // assert
      expect(dictation.asking).toBe(true)
      expect(dictation.way).toBe('server')
    })
  })

  describe('on the device', () => {
    const local = () => (FakeRecognition.session as FakeRecognition & { processLocally?: boolean }).processLocally

    it('keeps the speech there when the browser has the language', async () => {
      // arrange
      const available = vi.fn(() => Promise.resolve('available'))
      installSpeech(onDevice(available))
      vi.spyOn(navigator, 'language', 'get').mockReturnValue('de-AT')

      // act
      const { dictation } = await listening()

      // assert
      expect(available).toHaveBeenCalledWith({ langs: ['de-AT'], processLocally: true })
      expect(local()).toBe(true)
      expect(dictation.way).toBe('device')
    })

    it.each([
      ['has to download the language first', () => Promise.resolve('downloadable')],
      ['is downloading the language', () => Promise.resolve('downloading')],
      ["doesn't have the language", () => Promise.resolve('unavailable')],
      ['fails to say', () => Promise.reject(new Error('not active'))],
      ['throws', () => { throw new Error('bad language') }],
    ])("uses the browser's normal way when it %s", async (_, available) => {
      installSpeech(onDevice(available))

      const { dictation } = await listening()

      expect(local()).toBe(false)
      expect(dictation.way).toBe('server')
      expect(dictation.listening).toBe(true)
    })

    it("uses the browser's normal way when it can't be asked", async () => {
      installSpeech(class extends FakeRecognition { processLocally = false })

      await listening()

      expect(local()).toBe(false)
    })

    it('stops waiting for an answer that does not come', async () => {
      // arrange
      vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
      installSpeech(onDevice(() => new Promise<string>(() => {})))
      const { dictation } = await listening()

      // act
      await vi.advanceTimersByTimeAsync(2000)

      // assert
      expect(local()).toBe(false)
      expect(dictation.listening).toBe(true)
    })

    function slowAnswer() {
      let answer!: (status: string) => void
      installSpeech(onDevice(() => new Promise<string>((resolve) => (answer = resolve))))
      return () => answer('available')
    }

    it('starts once when you click again while the browser is asked', async () => {
      // arrange
      const answer = slowAnswer()
      const { dictation } = await listening()

      // act
      dictation.toggle()
      answer()
      await flushPromises()

      // assert
      expect(FakeRecognition.sessions).toHaveLength(1)
    })

    it('starts nothing when the message box went away while the browser was asked', async () => {
      // arrange
      const answer = slowAnswer()
      const { dictation, scope } = await listening()

      // act
      scope.stop()
      answer()
      await flushPromises()

      // assert
      expect(FakeRecognition.sessions).toHaveLength(0)
      expect(dictation.listening).toBe(false)
    })
  })

  describe('the words', () => {
    it.each([
      ['into an empty box', '', 0, 'said', 'said', 4],
      ['behind what you wrote', 'one two', 7, 'said', 'one two said', 12],
      ['after a space that is there', 'one ', 4, 'said', 'one said', 8],
      ['between two words', 'one two', 3, 'said', 'one said two', 8],
      ['before the next word', 'one two', 4, 'said', 'one said two', 8],
      ['before a full stop', 'one.', 3, 'said', 'one said.', 8],
      ['as punctuation', 'one', 3, ', two', 'one, two', 8],
      ['inside brackets', '()', 1, 'said', '(said)', 5],
    ])('go to the cursor, %s', async (_, text, cursor, said, expected, after) => {
      installSpeech()
      const { draft, textarea } = await listening(text, cursor)

      FakeRecognition.session.say(` ${said} `)

      expect(draft.value).toBe(expected)
      expect(textarea.value).toBe(expected)
      expect([textarea.selectionStart, textarea.selectionEnd]).toEqual([after, after])
    })

    it('replace what you selected', async () => {
      installSpeech()
      const { draft, textarea } = await listening('one two three')
      textarea.setSelectionRange(4, 7)

      FakeRecognition.session.say('2')

      expect(draft.value).toBe('one 2 three')
    })

    it('follow each other', async () => {
      installSpeech()
      const { draft } = await listening('one four', 3)

      FakeRecognition.session.say('two')
      FakeRecognition.session.say('three')

      expect(draft.value).toBe('one two three four')
    })

    it("don't include what the browser is still guessing", async () => {
      installSpeech()
      const { draft } = await listening()

      FakeRecognition.session.say('hello', false)

      expect(draft.value).toBe('')
    })
  })

  describe('stopping', () => {
    it('takes the last words when you stop it yourself', async () => {
      // arrange
      installSpeech()
      const { draft, dictation } = await listening()

      // act
      dictation.toggle()
      FakeRecognition.session.say('the last words')

      // assert
      expect(dictation.listening).toBe(false)
      expect(FakeRecognition.session.stops).toBe(1)
      expect(draft.value).toBe('the last words')
    })

    it.each([
      ['the message box goes away', (made: ReturnType<typeof dictating>) => made.scope.stop()],
      ['something else stops it', () => stopDictation()],
      ['it is told to drop them', (made: ReturnType<typeof dictating>) => made.dictation.discard()],
    ])('drops later words when %s', async (_, stop) => {
      // arrange
      installSpeech()
      const made = await listening()

      // act
      stop(made)
      FakeRecognition.session.say('too late')

      // assert
      expect(made.dictation.listening).toBe(false)
      expect(FakeRecognition.session.aborts).toBe(1)
      expect(made.draft.value).toBe('')
    })

    it('drops later words also after you stopped it yourself', async () => {
      // arrange
      installSpeech()
      const { draft, dictation } = await listening()
      dictation.toggle()

      // act
      dictation.discard()
      FakeRecognition.session.say('too late')

      // assert
      expect(draft.value).toBe('')
    })

    it('listens for one message box at a time', async () => {
      // arrange
      installSpeech()
      const first = await listening()
      const second = dictating()

      // act
      second.dictation.toggle()
      await flushPromises()

      // assert
      expect(first.dictation.listening).toBe(false)
      expect(second.dictation.listening).toBe(true)
    })

    it('ends by itself after a pause, and can start again', async () => {
      // arrange
      installSpeech()
      const { dictation } = await listening()

      // act
      FakeRecognition.session.end()

      // assert
      expect(dictation.listening).toBe(false)
      dictation.toggle()
      await flushPromises()
      expect(FakeRecognition.sessions).toHaveLength(2)
    })

    it("doesn't let an ended session change a newer one", async () => {
      // arrange
      installSpeech()
      const { dictation } = await listening()
      const first = FakeRecognition.session
      dictation.toggle()
      dictation.toggle()
      await flushPromises()

      // act
      first.end()
      first.fail('network')

      // assert
      expect(dictation.listening).toBe(true)
      expect(dictation.problem).toBeUndefined()
    })
  })

  describe('problems', () => {
    it.each([
      ['not-allowed', "doesn't let ailink use the microphone"],
      ['service-not-allowed', "doesn't allow speech recognition"],
      ['audio-capture', "can't use a microphone"],
      ['network', "can't reach the server"],
      ['language-not-supported', "can't turn speech in your language"],
      ['something-new', 'Dictation stopped'],
    ])('says what to do about %s', async (error, expected) => {
      installSpeech()
      const { dictation } = await listening()

      FakeRecognition.session.fail(error)

      expect(dictation.problem).toContain(expected)
      expect(dictation.listening).toBe(false)
    })

    it('takes the message away when you send', async () => {
      // arrange
      installSpeech()
      const { dictation } = await listening()
      FakeRecognition.session.fail('network')

      // act
      dictation.discard()

      // assert
      expect(dictation.problem).toBeUndefined()
    })

    it.each(['no-speech', 'aborted'])('says nothing about %s', async (error) => {
      installSpeech()
      const { dictation } = await listening()

      FakeRecognition.session.fail(error)

      expect(dictation.problem).toBeUndefined()
      expect(dictation.listening).toBe(false)
    })

    it('says so when it cannot start', async () => {
      installSpeech(class extends FakeRecognition {
        override start() {
          throw new Error('InvalidStateError')
        }
      })

      const { dictation } = await listening()

      expect(dictation.problem).toBe("Dictation couldn't start. Try again.")
      expect(dictation.listening).toBe(false)
    })
  })
})
