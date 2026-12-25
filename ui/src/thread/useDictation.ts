import { onScopeDispose, reactive, ref, type Ref } from 'vue'

// The Web Speech API is not in TypeScript's default library and browsers spell
// it differently. Only the parts that dictation uses are typed here.
interface Result {
  isFinal: boolean
  0: { transcript: string }
}

interface RecognitionEvent extends Event {
  resultIndex: number
  results: { length: number, [index: number]: Result }
}

interface RecognitionErrorEvent extends Event {
  error: string
}

interface Recognition extends EventTarget {
  lang: string
  continuous: boolean
  interimResults: boolean
  processLocally?: boolean
  onresult: ((event: RecognitionEvent) => void) | null
  onerror: ((event: RecognitionErrorEvent) => void) | null
  onend: (() => void) | null
  start(): void
  stop(): void
  abort(): void
}

interface RecognitionConstructor {
  new (): Recognition
  available?(options: { langs: string[], processLocally: boolean }): Promise<string>
}

// Where the browser turns the speech into words.
export type Way = 'device' | 'server'

// A browser that doesn't answer must not leave the button doing nothing.
const patience = 2000

function findRecognition(): RecognitionConstructor | undefined {
  if (typeof window === 'undefined') return undefined
  const browser = window as Window & { SpeechRecognition?: RecognitionConstructor, webkitSpeechRecognition?: RecognitionConstructor }
  return browser.SpeechRecognition ?? browser.webkitSpeechRecognition
}

// The speech only stays on the device if the browser says that it has the language
// there. Asked to keep it there without it, the browser fails instead.
async function findWay(recognition: RecognitionConstructor): Promise<Way> {
  let timer: ReturnType<typeof setTimeout> | undefined
  try {
    if (!recognition.available || !('processLocally' in new recognition())) return 'server'
    const answer = await Promise.race([
      recognition.available({ langs: [navigator.language], processLocally: true }),
      new Promise<undefined>((resolve) => (timer = setTimeout(resolve, patience))),
    ])
    return answer === 'available' ? 'device' : 'server'
  } catch {
    return 'server'
  } finally {
    clearTimeout(timer)
  }
}

// What a person agreed to is kept in this browser under their name, because
// someone else who uses it has to be told too. Agreeing to the server covers the
// device, but not the other way around.
const agreementKey = (username: string) => `ailink.dictation.${username}`

function hasAgreed(username: string, way: Way) {
  try {
    const agreed = localStorage.getItem(agreementKey(username))
    return agreed === 'server' || agreed === way
  } catch {
    return false
  }
}

function rememberAgreement(username: string, way: Way) {
  try {
    localStorage.setItem(agreementKey(username), way)
  } catch {
    // Then it asks again next time.
  }
}

// What a person can do about an error. A pause without speech and a stop are none.
function explain(error: string): string | undefined {
  switch (error) {
    case 'no-speech':
    case 'aborted':
      return undefined
    case 'not-allowed':
      return "Your browser doesn't let ailink use the microphone. Allow it in the browser's settings for this page."
    case 'service-not-allowed':
      return "Your browser doesn't allow speech recognition. Check that dictation is turned on in the settings of your browser or device."
    case 'audio-capture':
      return "Your browser can't use a microphone. Check that one is connected."
    case 'network':
      return "Your browser can't reach the server that turns speech into words. Check your connection and try again."
    case 'language-not-supported':
      return `Your browser can't turn speech in your language (${navigator.language}) into words. You can change the language in your browser's settings.`
    default:
      return 'Dictation stopped because of a problem in the browser. Try again.'
  }
}

// Puts the words where the cursor is, with spaces around them as needed, and the
// cursor behind them.
function insert(draft: Ref<string>, box: HTMLTextAreaElement | null, said: string) {
  const words = said.trim()
  if (!words) return
  const text = draft.value
  const start = box?.selectionStart ?? text.length
  const end = box?.selectionEnd ?? text.length
  const before = text.slice(0, start)
  const after = text.slice(end)
  const lead = !before || /[\s([{@]$/.test(before) || /^[.,;:!?]/.test(words) ? '' : ' '
  const trail = !after || /^[\s.,;:!?)\]}]/.test(after) ? '' : ' '
  draft.value = before + lead + words + trail + after
  if (!box) return
  // Now and not after the next render, because more words can arrive before that.
  box.value = draft.value
  const cursor = before.length + lead.length + words.length
  box.setSelectionRange(cursor, cursor)
  // The list of names follows the cursor while you are in the box.
  if (document.activeElement === box) box.dispatchEvent(new Event('input', { bubbles: true }))
}

// Only one message box listens at a time.
let discardCurrent: (() => void) | undefined

export function stopDictation() {
  discardCurrent?.()
}

// Turns speech into text with the browser's own recognition and puts it in the
// draft. It never sends anything: the person reads the text and decides.
export function useDictation(draft: Ref<string>, box: Readonly<Ref<HTMLTextAreaElement | null>>, username: string) {
  const recognition = findRecognition()
  const listening = ref(false)
  // Of the current session, or of the one that the person is asked about.
  const way = ref<Way>('server')
  const asking = ref(false)
  const problem = ref<string>()
  let running: Recognition | undefined
  // Stopped by the person, so its last words still count.
  let finishing: Recognition | undefined
  let checking = false
  // Counts up when the dictation is dropped, so that a late answer does nothing.
  let round = 0

  function listen() {
    try {
      const instance = new recognition!()
      instance.lang = navigator.language
      instance.continuous = true
      instance.interimResults = false
      if (way.value === 'device') instance.processLocally = true
      // A session that was dropped or replaced must not change anything.
      const counts = () => instance === running || instance === finishing
      instance.onresult = (event) => {
        if (!counts()) return
        let said = ''
        for (let index = event.resultIndex; index < event.results.length; index++) {
          const result = event.results[index]
          if (result?.isFinal) said += result[0].transcript
        }
        insert(draft, box.value, said)
      }
      instance.onerror = (event) => {
        if (!counts()) return
        problem.value = explain(event.error)
        forget(instance)
      }
      // Recognition also ends by itself after a pause.
      instance.onend = () => forget(instance)
      instance.start()
      running = instance
      listening.value = true
    } catch {
      problem.value = "Dictation couldn't start. Try again."
    }
  }

  function forget(instance: Recognition) {
    if (instance === finishing) finishing = undefined
    if (instance !== running) return
    running = undefined
    listening.value = false
  }

  async function begin() {
    discardCurrent?.()
    discardCurrent = discard
    problem.value = undefined
    checking = true
    const asked = round
    const found = await findWay(recognition!)
    if (asked !== round) return
    checking = false
    way.value = found
    if (hasAgreed(username, found)) listen()
    else asking.value = true
  }

  // stop() lets the last words arrive before it ends, unlike abort().
  function stop() {
    finishing = running
    running = undefined
    listening.value = false
    finishing?.stop()
  }

  // Ends everything at once, and no words arrive anymore.
  function discard() {
    round++
    checking = false
    asking.value = false
    listening.value = false
    problem.value = undefined
    const sessions = [running, finishing]
    running = finishing = undefined
    for (const session of sessions) session?.abort()
  }

  function toggle() {
    if (!recognition) return
    if (listening.value) stop()
    else if (!checking) void begin()
  }

  function agree() {
    rememberAgreement(username, way.value)
    asking.value = false
    listen()
  }

  function cancel() {
    asking.value = false
  }

  // The microphone must not stay on when the message box goes away.
  onScopeDispose(discard)

  return reactive({ supported: recognition !== undefined, listening, way, asking, problem, toggle, agree, cancel, discard })
}

export type Dictation = ReturnType<typeof useDictation>
