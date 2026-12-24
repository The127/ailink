import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// useAddress keeps what is open in the address, like ?dialog=invite, so the back
// button closes it and a reload shows it again. A dialog that can open on top of
// another one has a kind of its own, like the one that asks before deleting a
// private message.
export function useAddress(kind: 'dialog' | 'drawer' | 'delete-private') {
  const route = useRoute()
  const router = useRouter()
  const shown = computed(() => {
    const value = route.query[kind]
    return typeof value === 'string' ? value : undefined
  })
  // Going back takes a moment, and a second click must not go back twice.
  let closing = false
  watch(() => route.fullPath, () => (closing = false))

  function open(value: string) {
    void router.push({ query: { ...route.query, [kind]: value } })
  }

  function close() {
    if (closing || !shown.value) return
    closing = true
    const query = { ...route.query }
    delete query[kind]
    const without = router.resolve({ query }).fullPath
    // Someone who came by a link has nothing of ours to go back to.
    if (router.options.history.state.back === without) router.back()
    else void router.replace(without)
  }

  return { shown, open, close }
}
