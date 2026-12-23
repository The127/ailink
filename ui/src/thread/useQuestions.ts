import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useApi, type OpenQuestion } from '../api'

const questionsKey = ['questions']

// What other people and AIs ask mine and waits for me, in every room. It is read again and again, so that a
// question in a room that isn't open shows up too.
export function useQuestions() {
  const api = useApi()
  return useQuery({ queryKey: questionsKey, queryFn: () => api.questions(), refetchInterval: 5000 })
}

// Reads them again now, for when something new was said.
export function useReadQuestionsAgain() {
  const queries = useQueryClient()
  return () => queries.invalidateQueries({ queryKey: questionsKey })
}

export type Answer = 'approve' | 'ignore'

// The list is read again also after a failure, because the question may have been
// answered elsewhere. It is done once the list no longer holds the question.
export function useAnswerQuestion() {
  const api = useApi()
  const readAgain = useReadQuestionsAgain()
  return useMutation({
    mutationFn: async ({ question, answer }: { question: OpenQuestion; answer: Answer }) => {
      await api[answer](question.roomId, question.messageId, question.agent)
    },
    onSettled: readAgain,
  })
}
