import { computed, onScopeDispose, ref, watch } from 'vue'
import { beats } from './exampleThread'

// useBeats plays the example over and over. Someone who asked their system for
// less motion gets the whole thread at once, until they press play.
export function useBeats() {
  const lessMotion = matchMedia('(prefers-reduced-motion: reduce)').matches
  const position = ref(lessMotion ? beats.length - 1 : 0)
  const playing = ref(!lessMotion)
  const beat = computed(() => beats[position.value])

  let timer: ReturnType<typeof setTimeout> | undefined
  watch(
    [position, playing],
    () => {
      clearTimeout(timer)
      if (!playing.value) return
      timer = setTimeout(() => (position.value = (position.value + 1) % beats.length), beat.value.milliseconds)
    },
    { immediate: true },
  )
  onScopeDispose(() => clearTimeout(timer))

  return { beat, playing }
}
