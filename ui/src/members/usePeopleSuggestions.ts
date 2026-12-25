import { useQuery } from '@tanstack/vue-query'
import { computed, nextTick, ref, useId, watch, type Ref } from 'vue'
import { useApi } from '../api'

// usePeopleSuggestions is the list of usernames below the field, after the WAI-ARIA
// combobox pattern: the focus stays in the field, and the field says which name is
// chosen. Nothing is chosen until you choose it, because Enter must invite the name
// that you typed and not one that only looks like it.
export function usePeopleSuggestions(roomId: string, username: Ref<string>) {
  const api = useApi()
  // Who may be suggested changes, so an old list must not show when the dialog opens again.
  const { data: people } = useQuery({ queryKey: ['suggested-people', roomId], queryFn: () => api.suggestPeople(roomId), gcTime: 0 })

  const listId = useId()
  const wanted = ref(false)
  const chosen = ref(-1)

  const found = computed(() => {
    const part = username.value.toLowerCase()
    const names = (people.value ?? []).map((person) => person.username).filter((name) => name.toLowerCase().includes(part))
    // A name that is typed in full leaves nothing to suggest.
    return names.length === 1 && names[0] === username.value ? [] : names
  })
  const suggestions = computed(() => (wanted.value ? found.value : []))
  const open = computed(() => suggestions.value.length > 0)
  const optionId = (index: number) => `${listId}-${index}`

  watch(suggestions, () => (chosen.value = -1))

  function follow() {
    wanted.value = username.value !== ''
  }

  function hide() {
    wanted.value = false
  }

  function choose(index: number) {
    chosen.value = index
    void nextTick(() => document.getElementById(optionId(index))?.scrollIntoView?.({ block: 'nearest' }))
  }

  function pick(index: number) {
    username.value = suggestions.value[index]!
    hide()
  }

  async function move(step: 1 | -1) {
    wanted.value = true
    // Opening the list drops what was chosen, so that has to happen first.
    await nextTick()
    const count = suggestions.value.length
    if (count === 0) return
    const before = chosen.value === -1 && step === -1 ? count : chosen.value
    choose((before + step + count) % count)
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.isComposing || event.shiftKey || event.altKey || event.ctrlKey || event.metaKey) return
    if (event.key === 'ArrowDown') void move(1)
    else if (event.key === 'ArrowUp') void move(-1)
    else if (event.key === 'Enter' && open.value && chosen.value >= 0) pick(chosen.value)
    else if (event.key === 'Escape' && open.value) hide()
    else return
    // Enter would submit the form, and Escape would close the dialog.
    event.preventDefault()
  }

  return { listId, optionId, suggestions, open, chosen, follow, hide, pick, onKeydown }
}
