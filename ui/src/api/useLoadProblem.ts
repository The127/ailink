import type { UseQueryReturnType } from '@tanstack/vue-query'
import { ref, watch } from 'vue'

// useLoadProblem says why a list that is read again and again can't be loaded.
// The query itself forgets its error whenever it tries again without having any data.
export function useLoadProblem({ error, dataUpdatedAt }: Pick<UseQueryReturnType<unknown, Error>, 'error' | 'dataUpdatedAt'>) {
  const problem = ref('')
  watch([error, dataUpdatedAt], ([failure, updatedAt], [, updatedBefore]) => {
    if (failure) problem.value = failure.message
    else if (updatedAt !== updatedBefore) problem.value = ''
  })
  return problem
}
