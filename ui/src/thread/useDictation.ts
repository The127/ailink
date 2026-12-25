import { onScopeDispose, ref, type Ref } from 'vue'

// The Web Speech API is not in TypeScript's default library and browsers spell
// it differently. Only the parts the microphone button uses are typed here.
interface Alternative {
  transcript: string
}

interface Result {
  isFinal: boolean
  0: Alternative
}

interface ResultList {
  length: number
  [index: number]: Result
}

interface RecognitionEvent extends Event {
  resultIndex: number
  results: ResultList
}

interface RecognitionErrorEvent extends Event {
  error: string
}

interface Recognition extends EventTarget {
  continuous: boolean
  interimResults: boolean
  // Newer browsers can keep the speech on this device. See processLocally.
  processLocally?: boolean
  onresult: ((event: RecognitionEvent) => void) | null
  onerror: ((event: RecognitionErrorEvent) => void) | null
  onend: (() => void) | null
  start(): void
  stop(): void
  abort(): void
}

type RecognitionConstructor = new () => Recognition

function findRecognition(): RecognitionConstructor | undefined {
  if (typeof window === 'undefined') return undefined
  const browser = window as Window & { SpeechRecognition?: RecognitionConstructor, webkitSpeechRecognition?: RecognitionConstructor }
  return browser.SpeechRecognition ?? browser.webkitSpeechRecognition
}

// Turns speech into text with the browser's own recognition and puts it in the
// draft. It never sends anything: the person reads the text and decides. The
// browser may keep the speech on this device or send it to its own server, and
// the docs say so.
export function useDictation(draft: Ref<string>) {
  const recognition = findRecognition()
  const supported = recognition !== undefined
  const listening = ref(false)
  const problem = ref<string>()
  let running: Recognition | undefined

  function append(said: string) {
    const words = said.trim()
    if (!words) return
    const before = draft.value
    draft.value = !before ? words : /\s$/.test(before) ? before + words : `${before} ${words}`
  }

  function start() {
    if (!supported || listening.value) return
    problem.value = undefined
    const instance = new recognition!()
    running = instance
    instance.continuous = true
    instance.interimResults = false
    // Ask newer browsers to keep the speech on this device. Browsers without
    // the option ignore it and decide for themselves.
    if ('processLocally' in instance) instance.processLocally = true
    instance.onresult = (event) => {
      let said = ''
      for (let index = event.resultIndex; index < event.results.length; index++) {
        const result = event.results[index]
        if (result && result.isFinal) said += result[0].transcript
      }
      append(said)
    }
    // A session that already ended must not change the state of a newer one.
    instance.onerror = (event) => {
      if (running !== instance) return
      running = undefined
      listening.value = false
      // 'not-allowed' is the person or the browser refusing the microphone.
      if (event.error === 'not-allowed' || event.error === 'service-not-allowed') problem.value = 'Your browser does not let ailink use the microphone.'
    }
    // Recognition ends by itself after a pause. Then the button is back to
    // "Dictate" and the person can start it again.
    instance.onend = () => {
      if (running !== instance) return
      running = undefined
      listening.value = false
    }
    try {
      instance.start()
      listening.value = true
    } catch {
      // start() throws when it already runs.
      running = undefined
      listening.value = false
    }
  }

  function stop() {
    const instance = running
    running = undefined
    listening.value = false
    if (instance) {
      try {
        // stop() lets the last words arrive before it ends, unlike abort().
        instance.stop()
      } catch {
        // It already stopped.
      }
    }
  }

  function toggle() {
    if (listening.value) stop()
    else start()
  }

  // The microphone must not stay on when the message box goes away.
  onScopeDispose(stop)

  return { supported, listening, problem, toggle }
}