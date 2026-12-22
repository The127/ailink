import { computed, nextTick, ref, useId, watch, type Ref } from 'vue'
import type { Agent } from '../api'
import { insertName, mentionAt, suggestionsFor } from './suggestions'

// useSuggestions is the list of names under an @, after the WAI-ARIA combobox
// pattern: the focus stays in the box, and the box says which name is chosen.
export function useSuggestions(draft: Ref<string>, box: Ref<HTMLTextAreaElement | null>, agents: () => Agent[]) {
  const listId = useId()
  // Where the caret is, or -1 while you are not typing in the box.
  const caret = ref(-1)
  const dismissedAt = ref<number>()
  const chosenName = ref('')

  const mention = computed(() => (caret.value < 0 ? undefined : mentionAt(draft.value, caret.value)))
  const suggestions = computed(() =>
    mention.value && mention.value.start !== dismissedAt.value ? suggestionsFor(agents(), mention.value.typed) : [],
  )
  const open = computed(() => suggestions.value.length > 0)
  // The name is kept, not its place, because the list is read again every few seconds.
  const chosen = computed(() => Math.max(0, suggestions.value.findIndex((s) => s.name === chosenName.value)))
  const optionId = (index: number) => `${listId}-${index}`

  watch(
    () => mention.value?.typed,
    () => (chosenName.value = ''),
  )

  // Escape holds for as long as its @ is there.
  watch(draft, (text) => {
    if (dismissedAt.value !== undefined && text[dismissedAt.value] !== '@') dismissedAt.value = undefined
  })

  function follow() {
    const { selectionStart, selectionEnd } = box.value!
    caret.value = selectionStart === selectionEnd ? selectionStart : -1
  }

  function leave() {
    caret.value = -1
  }

  function choose(index: number) {
    chosenName.value = suggestions.value[index].name
    void nextTick(() => document.getElementById(optionId(index))?.scrollIntoView?.({ block: 'nearest' }))
  }

  async function pick(index: number) {
    const { start } = mention.value!
    const inserted = insertName(draft.value, start, suggestions.value[index].name)
    draft.value = inserted.text
    caret.value = inserted.caret
    await nextTick()
    box.value!.setSelectionRange(inserted.caret, inserted.caret)
  }

  // Says whether the list took the key.
  function onKeydown(event: KeyboardEvent): boolean {
    if (!open.value || event.isComposing || event.shiftKey || event.altKey || event.ctrlKey || event.metaKey) return false
    const count = suggestions.value.length
    if (event.key === 'ArrowDown') choose((chosen.value + 1) % count)
    else if (event.key === 'ArrowUp') choose((chosen.value + count - 1) % count)
    else if (event.key === 'Enter') void pick(chosen.value)
    else if (event.key === 'Escape') dismissedAt.value = mention.value!.start
    else return false
    event.preventDefault()
    return true
  }

  return { listId, optionId, suggestions, open, chosen, follow, leave, choose, pick, onKeydown }
}
