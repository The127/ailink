import { onScopeDispose, readonly, ref } from 'vue'

// Says whether the side columns have no place beside the conversation.
export function useNarrowScreen() {
  const query = matchMedia('(max-width: 800px)')
  const narrow = ref(query.matches)
  const update = () => (narrow.value = query.matches)
  query.addEventListener('change', update)
  onScopeDispose(() => query.removeEventListener('change', update))
  return readonly(narrow)
}
