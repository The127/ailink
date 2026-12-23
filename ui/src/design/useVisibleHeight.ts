import { onScopeDispose, readonly, ref } from 'vue'

// Says how many pixels of the window's height you can see. A phone's keyboard
// covers the window without making it smaller, so the CSS units don't tell.
export function useVisibleHeight() {
  const viewport = window.visualViewport
  // Zooming in shows less of the window too, but it doesn't cover anything.
  const measure = () => (viewport ? viewport.height * viewport.scale : window.innerHeight)
  const visibleHeight = ref(measure())
  const update = () => (visibleHeight.value = measure())
  viewport?.addEventListener('resize', update)
  onScopeDispose(() => viewport?.removeEventListener('resize', update))
  return readonly(visibleHeight)
}
